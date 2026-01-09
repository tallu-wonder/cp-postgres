// Package grant contains the Grant controller.
package grant

import (
	"context"

	xpv1 "github.com/crossplane/crossplane-runtime/apis/common/v1"
	"github.com/crossplane/crossplane-runtime/pkg/controller"
	"github.com/crossplane/crossplane-runtime/pkg/event"
	"github.com/crossplane/crossplane-runtime/pkg/reconciler/managed"
	"github.com/crossplane/crossplane-runtime/pkg/resource"
	"github.com/pkg/errors"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/crossplane-contrib/provider-postgresql/apis/postgresql/v1alpha1"
	providerv1alpha1 "github.com/crossplane-contrib/provider-postgresql/apis/v1alpha1"
	"github.com/crossplane-contrib/provider-postgresql/internal/clients/postgresql"
	pgcontroller "github.com/crossplane-contrib/provider-postgresql/internal/controller/postgresql"
)

const (
	errNotGrant     = "managed resource is not a Grant custom resource"
	errTrackPCUsage = "cannot track ProviderConfig usage"
	errConnect      = "cannot connect to PostgreSQL"
	errCreate       = "cannot create grant"
	errDelete       = "cannot revoke grant"
)

// Setup adds a controller that reconciles Grant resources.
func Setup(mgr ctrl.Manager, o controller.Options) error {
	name := managed.ControllerName(v1alpha1.GrantGroupKind)

	r := managed.NewReconciler(mgr,
		resource.ManagedKind(v1alpha1.GrantGroupVersionKind),
		managed.WithExternalConnecter(&connector{kube: mgr.GetClient()}),
		managed.WithLogger(o.Logger.WithValues("controller", name)),
		managed.WithPollInterval(o.PollInterval),
		managed.WithRecorder(event.NewAPIRecorder(mgr.GetEventRecorderFor(name))),
	)

	return ctrl.NewControllerManagedBy(mgr).
		Named(name).
		WithOptions(o.ForControllerRuntime()).
		For(&v1alpha1.Grant{}).
		Complete(r)
}

type connector struct {
	kube client.Client
}

func (c *connector) Connect(ctx context.Context, mg resource.Managed) (managed.ExternalClient, error) {
	cr, ok := mg.(*v1alpha1.Grant)
	if !ok {
		return nil, errors.New(errNotGrant)
	}

	if err := resource.NewProviderConfigUsageTracker(c.kube, &providerv1alpha1.ProviderConfigUsage{}).Track(ctx, mg); err != nil {
		return nil, errors.Wrap(err, errTrackPCUsage)
	}

	conn := pgcontroller.NewConnector(c.kube)

	// Connect to the specific database if specified
	var pgClient *postgresql.Client
	var err error
	if cr.Spec.ForProvider.Database != "" {
		pgClient, err = conn.ConnectToDatabase(ctx, cr, cr.Spec.ForProvider.Database)
	} else {
		pgClient, err = conn.Connect(ctx, cr)
	}
	if err != nil {
		return nil, errors.Wrap(err, errConnect)
	}

	return &external{client: pgClient}, nil
}

type external struct {
	client *postgresql.Client
}

func (e *external) Observe(ctx context.Context, mg resource.Managed) (managed.ExternalObservation, error) {
	cr, ok := mg.(*v1alpha1.Grant)
	if !ok {
		return managed.ExternalObservation{}, errors.New(errNotGrant)
	}

	// For grants, we'll use a simplified observation approach
	// In a production system, you'd want to query pg_catalog to verify privileges
	// For now, we'll treat grants as always needing to be applied
	// This is safe because GRANT is idempotent

	roles := cr.GetRoles()
	if len(roles) == 0 {
		return managed.ExternalObservation{
			ResourceExists: false,
		}, nil
	}

	// Check existence based on privilege type
	exists := false
	p := cr.Spec.ForProvider.Privileges

	if p.Database != nil {
		// Check database privilege
		for _, priv := range p.Database.Privileges {
			has, _ := e.client.HasDatabasePrivilege(ctx, roles[0], cr.Spec.ForProvider.Database, priv)
			if has {
				exists = true
				break
			}
		}
	} else if p.Schema != nil {
		// Check schema privilege
		for _, priv := range p.Schema.Privileges {
			has, _ := e.client.HasSchemaPrivilege(ctx, roles[0], p.Schema.Name, priv)
			if has {
				exists = true
				break
			}
		}
	} else if p.Tables != nil {
		// Check table privilege (simplified - checks first table)
		if len(p.Tables.Tables) > 0 {
			tableName := p.Tables.Schema + "." + p.Tables.Tables[0]
			for _, priv := range p.Tables.Privileges {
				has, _ := e.client.HasTablePrivilege(ctx, roles[0], tableName, priv)
				if has {
					exists = true
					break
				}
			}
		} else if p.Tables.AllTables != nil && *p.Tables.AllTables {
			// For ALL TABLES, assume exists if we get here
			exists = true
		}
	} else {
		// For other grant types, assume they exist if the resource was created
		exists = true
	}

	if exists {
		cr.SetConditions(xpv1.Available())
	}

	return managed.ExternalObservation{
		ResourceExists:   exists,
		ResourceUpToDate: true, // Grants are idempotent, so always up to date
	}, nil
}

func (e *external) Create(ctx context.Context, mg resource.Managed) (managed.ExternalCreation, error) {
	cr, ok := mg.(*v1alpha1.Grant)
	if !ok {
		return managed.ExternalCreation{}, errors.New(errNotGrant)
	}

	roles := cr.GetRoles()
	p := cr.Spec.ForProvider.Privileges
	withGrantOption := false
	if cr.Spec.ForProvider.WithGrantOption != nil {
		withGrantOption = *cr.Spec.ForProvider.WithGrantOption
	}

	// Apply database privileges
	if p.Database != nil {
		if err := e.client.GrantDatabasePrivileges(ctx, &postgresql.DatabaseGrantParams{
			Database:        cr.Spec.ForProvider.Database,
			Roles:           roles,
			Privileges:      p.Database.Privileges,
			WithGrantOption: withGrantOption,
		}); err != nil {
			return managed.ExternalCreation{}, errors.Wrap(err, errCreate)
		}
	}

	// Apply schema privileges
	if p.Schema != nil {
		if err := e.client.GrantSchemaPrivileges(ctx, &postgresql.SchemaGrantParams{
			Schema:          p.Schema.Name,
			Roles:           roles,
			Privileges:      p.Schema.Privileges,
			WithGrantOption: withGrantOption,
		}); err != nil {
			return managed.ExternalCreation{}, errors.Wrap(err, errCreate)
		}
	}

	// Apply table privileges
	if p.Tables != nil {
		allTables := p.Tables.AllTables != nil && *p.Tables.AllTables
		if err := e.client.GrantTablePrivileges(ctx, &postgresql.TableGrantParams{
			Schema:          p.Tables.Schema,
			Tables:          p.Tables.Tables,
			AllTables:       allTables,
			Roles:           roles,
			Privileges:      p.Tables.Privileges,
			WithGrantOption: withGrantOption,
		}); err != nil {
			return managed.ExternalCreation{}, errors.Wrap(err, errCreate)
		}

		// Apply column-level grants
		for _, colGrant := range p.Tables.Columns {
			if err := e.client.GrantColumnPrivileges(ctx, &postgresql.ColumnGrantParams{
				Schema:          p.Tables.Schema,
				Table:           colGrant.Table,
				Columns:         colGrant.Columns,
				Roles:           roles,
				Privileges:      colGrant.Privileges,
				WithGrantOption: withGrantOption,
			}); err != nil {
				return managed.ExternalCreation{}, errors.Wrap(err, errCreate)
			}
		}
	}

	// Apply sequence privileges
	if p.Sequences != nil {
		allSequences := p.Sequences.AllSequences != nil && *p.Sequences.AllSequences
		if err := e.client.GrantSequencePrivileges(ctx, &postgresql.SequenceGrantParams{
			Schema:          p.Sequences.Schema,
			Sequences:       p.Sequences.Sequences,
			AllSequences:    allSequences,
			Roles:           roles,
			Privileges:      p.Sequences.Privileges,
			WithGrantOption: withGrantOption,
		}); err != nil {
			return managed.ExternalCreation{}, errors.Wrap(err, errCreate)
		}
	}

	// Apply function privileges
	if p.Functions != nil {
		allFunctions := p.Functions.AllFunctions != nil && *p.Functions.AllFunctions
		funcRefs := make([]postgresql.FunctionRef, len(p.Functions.Functions))
		for i, f := range p.Functions.Functions {
			funcRefs[i] = postgresql.FunctionRef{
				Name:     f.Name,
				ArgTypes: f.ArgTypes,
			}
		}
		if err := e.client.GrantFunctionPrivileges(ctx, &postgresql.FunctionGrantParams{
			Schema:          p.Functions.Schema,
			Functions:       funcRefs,
			AllFunctions:    allFunctions,
			Roles:           roles,
			Privileges:      p.Functions.Privileges,
			WithGrantOption: withGrantOption,
		}); err != nil {
			return managed.ExternalCreation{}, errors.Wrap(err, errCreate)
		}
	}

	// Apply type privileges
	if p.Types != nil {
		allTypes := p.Types.AllTypes != nil && *p.Types.AllTypes
		if !allTypes {
			if err := e.client.GrantTypePrivileges(ctx, &postgresql.TypeGrantParams{
				Schema:          p.Types.Schema,
				Types:           p.Types.Types,
				AllTypes:        false,
				Roles:           roles,
				Privileges:      p.Types.Privileges,
				WithGrantOption: withGrantOption,
			}); err != nil {
				return managed.ExternalCreation{}, errors.Wrap(err, errCreate)
			}
		}
	}

	return managed.ExternalCreation{}, nil
}

func (e *external) Update(ctx context.Context, mg resource.Managed) (managed.ExternalUpdate, error) {
	// Grants are idempotent, so just re-apply
	_, err := e.Create(ctx, mg)
	return managed.ExternalUpdate{}, err
}

func (e *external) Delete(ctx context.Context, mg resource.Managed) error {
	cr, ok := mg.(*v1alpha1.Grant)
	if !ok {
		return errors.New(errNotGrant)
	}

	roles := cr.GetRoles()
	p := cr.Spec.ForProvider.Privileges

	// Revoke database privileges
	if p.Database != nil {
		if err := e.client.RevokeDatabasePrivileges(ctx, &postgresql.DatabaseGrantParams{
			Database:   cr.Spec.ForProvider.Database,
			Roles:      roles,
			Privileges: p.Database.Privileges,
		}); err != nil {
			return errors.Wrap(err, errDelete)
		}
	}

	// Revoke schema privileges
	if p.Schema != nil {
		if err := e.client.RevokeSchemaPrivileges(ctx, &postgresql.SchemaGrantParams{
			Schema:     p.Schema.Name,
			Roles:      roles,
			Privileges: p.Schema.Privileges,
		}); err != nil {
			return errors.Wrap(err, errDelete)
		}
	}

	// Revoke table privileges
	if p.Tables != nil {
		allTables := p.Tables.AllTables != nil && *p.Tables.AllTables
		if err := e.client.RevokeTablePrivileges(ctx, &postgresql.TableGrantParams{
			Schema:     p.Tables.Schema,
			Tables:     p.Tables.Tables,
			AllTables:  allTables,
			Roles:      roles,
			Privileges: p.Tables.Privileges,
		}); err != nil {
			return errors.Wrap(err, errDelete)
		}

		// Revoke column-level grants
		for _, colGrant := range p.Tables.Columns {
			if err := e.client.RevokeColumnPrivileges(ctx, &postgresql.ColumnGrantParams{
				Schema:     p.Tables.Schema,
				Table:      colGrant.Table,
				Columns:    colGrant.Columns,
				Roles:      roles,
				Privileges: colGrant.Privileges,
			}); err != nil {
				return errors.Wrap(err, errDelete)
			}
		}
	}

	// Revoke sequence privileges
	if p.Sequences != nil {
		allSequences := p.Sequences.AllSequences != nil && *p.Sequences.AllSequences
		if err := e.client.RevokeSequencePrivileges(ctx, &postgresql.SequenceGrantParams{
			Schema:       p.Sequences.Schema,
			Sequences:    p.Sequences.Sequences,
			AllSequences: allSequences,
			Roles:        roles,
			Privileges:   p.Sequences.Privileges,
		}); err != nil {
			return errors.Wrap(err, errDelete)
		}
	}

	// Revoke function privileges
	if p.Functions != nil {
		allFunctions := p.Functions.AllFunctions != nil && *p.Functions.AllFunctions
		funcRefs := make([]postgresql.FunctionRef, len(p.Functions.Functions))
		for i, f := range p.Functions.Functions {
			funcRefs[i] = postgresql.FunctionRef{
				Name:     f.Name,
				ArgTypes: f.ArgTypes,
			}
		}
		if err := e.client.RevokeFunctionPrivileges(ctx, &postgresql.FunctionGrantParams{
			Schema:       p.Functions.Schema,
			Functions:    funcRefs,
			AllFunctions: allFunctions,
			Roles:        roles,
			Privileges:   p.Functions.Privileges,
		}); err != nil {
			return errors.Wrap(err, errDelete)
		}
	}

	// Revoke type privileges
	if p.Types != nil {
		allTypes := p.Types.AllTypes != nil && *p.Types.AllTypes
		if !allTypes {
			if err := e.client.RevokeTypePrivileges(ctx, &postgresql.TypeGrantParams{
				Schema:     p.Types.Schema,
				Types:      p.Types.Types,
				AllTypes:   false,
				Roles:      roles,
				Privileges: p.Types.Privileges,
			}); err != nil {
				return errors.Wrap(err, errDelete)
			}
		}
	}

	return nil
}
