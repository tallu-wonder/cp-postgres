// Package defaultprivileges contains the DefaultPrivileges controller.
package defaultprivileges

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
	errNotDefaultPrivileges = "managed resource is not a DefaultPrivileges custom resource"
	errTrackPCUsage         = "cannot track ProviderConfig usage"
	errConnect              = "cannot connect to PostgreSQL"
	errObserve              = "cannot observe default privileges"
	errCreate               = "cannot create default privileges"
	errDelete               = "cannot revoke default privileges"
)

// Setup adds a controller that reconciles DefaultPrivileges resources.
func Setup(mgr ctrl.Manager, o controller.Options) error {
	name := managed.ControllerName(v1alpha1.DefaultPrivilegesGroupKind)

	r := managed.NewReconciler(mgr,
		resource.ManagedKind(v1alpha1.DefaultPrivilegesGroupVersionKind),
		managed.WithExternalConnecter(&connector{kube: mgr.GetClient()}),
		managed.WithLogger(o.Logger.WithValues("controller", name)),
		managed.WithPollInterval(o.PollInterval),
		managed.WithRecorder(event.NewAPIRecorder(mgr.GetEventRecorderFor(name))),
	)

	return ctrl.NewControllerManagedBy(mgr).
		Named(name).
		WithOptions(o.ForControllerRuntime()).
		For(&v1alpha1.DefaultPrivileges{}).
		Complete(r)
}

type connector struct {
	kube client.Client
}

func (c *connector) Connect(ctx context.Context, mg resource.Managed) (managed.ExternalClient, error) {
	cr, ok := mg.(*v1alpha1.DefaultPrivileges)
	if !ok {
		return nil, errors.New(errNotDefaultPrivileges)
	}

	if err := resource.NewProviderConfigUsageTracker(c.kube, &providerv1alpha1.ProviderConfigUsage{}).Track(ctx, mg); err != nil {
		return nil, errors.Wrap(err, errTrackPCUsage)
	}

	conn := pgcontroller.NewConnector(c.kube)
	pgClient, err := conn.ConnectToDatabase(ctx, cr, cr.Spec.ForProvider.Database)
	if err != nil {
		return nil, errors.Wrap(err, errConnect)
	}

	return &external{client: pgClient}, nil
}

type external struct {
	client *postgresql.Client
}

func (e *external) Observe(ctx context.Context, mg resource.Managed) (managed.ExternalObservation, error) {
	cr, ok := mg.(*v1alpha1.DefaultPrivileges)
	if !ok {
		return managed.ExternalObservation{}, errors.New(errNotDefaultPrivileges)
	}

	p := cr.Spec.ForProvider

	params := &postgresql.DefaultPrivilegesParams{
		Owner:      p.Owner,
		Schema:     p.Schema,
		Roles:      cr.GetRoles(),
		ObjectType: postgresql.DefaultPrivilegesObjectType(p.ObjectType),
		Privileges: p.Privileges,
	}

	exists, err := e.client.ObserveDefaultPrivileges(ctx, params)
	if err != nil {
		return managed.ExternalObservation{}, errors.Wrap(err, errObserve)
	}

	if !exists {
		return managed.ExternalObservation{
			ResourceExists: false,
		}, nil
	}

	// Update status
	cr.Status.AtProvider = v1alpha1.DefaultPrivilegesObservation{
		Applied: true,
	}

	cr.SetConditions(xpv1.Available())

	return managed.ExternalObservation{
		ResourceExists:   true,
		ResourceUpToDate: true, // Default privileges are idempotent
	}, nil
}

func (e *external) Create(ctx context.Context, mg resource.Managed) (managed.ExternalCreation, error) {
	cr, ok := mg.(*v1alpha1.DefaultPrivileges)
	if !ok {
		return managed.ExternalCreation{}, errors.New(errNotDefaultPrivileges)
	}

	p := cr.Spec.ForProvider
	withGrantOption := false
	if p.WithGrantOption != nil {
		withGrantOption = *p.WithGrantOption
	}

	params := &postgresql.DefaultPrivilegesParams{
		Owner:           p.Owner,
		Schema:          p.Schema,
		Roles:           cr.GetRoles(),
		ObjectType:      postgresql.DefaultPrivilegesObjectType(p.ObjectType),
		Privileges:      p.Privileges,
		WithGrantOption: withGrantOption,
	}

	if err := e.client.GrantDefaultPrivileges(ctx, params); err != nil {
		return managed.ExternalCreation{}, errors.Wrap(err, errCreate)
	}

	return managed.ExternalCreation{}, nil
}

func (e *external) Update(ctx context.Context, mg resource.Managed) (managed.ExternalUpdate, error) {
	// Default privileges are idempotent, so just re-apply
	_, err := e.Create(ctx, mg)
	return managed.ExternalUpdate{}, err
}

func (e *external) Delete(ctx context.Context, mg resource.Managed) error {
	cr, ok := mg.(*v1alpha1.DefaultPrivileges)
	if !ok {
		return errors.New(errNotDefaultPrivileges)
	}

	p := cr.Spec.ForProvider

	params := &postgresql.DefaultPrivilegesParams{
		Owner:      p.Owner,
		Schema:     p.Schema,
		Roles:      cr.GetRoles(),
		ObjectType: postgresql.DefaultPrivilegesObjectType(p.ObjectType),
		Privileges: p.Privileges,
	}

	if err := e.client.RevokeDefaultPrivileges(ctx, params); err != nil {
		return errors.Wrap(err, errDelete)
	}

	return nil
}
