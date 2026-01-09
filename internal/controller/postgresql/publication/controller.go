// Package publication contains the Publication controller.
package publication

import (
	"context"

	xpv1 "github.com/crossplane/crossplane-runtime/apis/common/v1"
	"github.com/crossplane/crossplane-runtime/pkg/controller"
	"github.com/crossplane/crossplane-runtime/pkg/event"
	"github.com/crossplane/crossplane-runtime/pkg/meta"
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
	errNotPublication = "managed resource is not a Publication custom resource"
	errTrackPCUsage   = "cannot track ProviderConfig usage"
	errConnect        = "cannot connect to PostgreSQL"
	errObserve        = "cannot observe publication"
	errCreate         = "cannot create publication"
	errUpdate         = "cannot update publication"
	errDelete         = "cannot delete publication"
)

// Setup adds a controller that reconciles Publication resources.
func Setup(mgr ctrl.Manager, o controller.Options) error {
	name := managed.ControllerName(v1alpha1.PublicationGroupKind)

	r := managed.NewReconciler(mgr,
		resource.ManagedKind(v1alpha1.PublicationGroupVersionKind),
		managed.WithExternalConnecter(&connector{kube: mgr.GetClient()}),
		managed.WithLogger(o.Logger.WithValues("controller", name)),
		managed.WithPollInterval(o.PollInterval),
		managed.WithRecorder(event.NewAPIRecorder(mgr.GetEventRecorderFor(name))),
	)

	return ctrl.NewControllerManagedBy(mgr).
		Named(name).
		WithOptions(o.ForControllerRuntime()).
		For(&v1alpha1.Publication{}).
		Complete(r)
}

type connector struct {
	kube client.Client
}

func (c *connector) Connect(ctx context.Context, mg resource.Managed) (managed.ExternalClient, error) {
	cr, ok := mg.(*v1alpha1.Publication)
	if !ok {
		return nil, errors.New(errNotPublication)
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
	cr, ok := mg.(*v1alpha1.Publication)
	if !ok {
		return managed.ExternalObservation{}, errors.New(errNotPublication)
	}

	name := cr.GetPublicationName()
	if meta.GetExternalName(cr) != "" {
		name = meta.GetExternalName(cr)
	}

	obs, err := e.client.ObservePublication(ctx, name)
	if err != nil {
		return managed.ExternalObservation{}, errors.Wrap(err, errObserve)
	}

	if !obs.Exists {
		return managed.ExternalObservation{
			ResourceExists: false,
		}, nil
	}

	// Update status
	cr.Status.AtProvider = v1alpha1.PublicationObservation{
		OID:        obs.OID,
		Owner:      obs.Owner,
		AllTables:  obs.AllTables,
		TableCount: obs.TableCount,
	}

	upToDate := isUpToDate(cr, obs)

	cr.SetConditions(xpv1.Available())

	return managed.ExternalObservation{
		ResourceExists:   true,
		ResourceUpToDate: upToDate,
	}, nil
}

func (e *external) Create(ctx context.Context, mg resource.Managed) (managed.ExternalCreation, error) {
	cr, ok := mg.(*v1alpha1.Publication)
	if !ok {
		return managed.ExternalCreation{}, errors.New(errNotPublication)
	}

	name := cr.GetPublicationName()
	if meta.GetExternalName(cr) != "" {
		name = meta.GetExternalName(cr)
	}

	p := cr.Spec.ForProvider
	allTables := p.AllTables != nil && *p.AllTables
	publishViaPartitionRoot := p.PublishViaPartitionRoot != nil && *p.PublishViaPartitionRoot

	// Build tables list
	tables := make([]postgresql.PublicationTable, len(p.Tables))
	for i, t := range p.Tables {
		schema := t.Schema
		if schema == "" {
			schema = "public"
		}
		tables[i] = postgresql.PublicationTable{
			Schema:  schema,
			Name:    t.Name,
			Columns: t.Columns,
			Where:   t.Where,
		}
	}

	// Build publish operations
	publishInsert := true
	publishUpdate := true
	publishDelete := true
	publishTruncate := false
	if p.PublishOperations != nil {
		if p.PublishOperations.Insert != nil {
			publishInsert = *p.PublishOperations.Insert
		}
		if p.PublishOperations.Update != nil {
			publishUpdate = *p.PublishOperations.Update
		}
		if p.PublishOperations.Delete != nil {
			publishDelete = *p.PublishOperations.Delete
		}
		if p.PublishOperations.Truncate != nil {
			publishTruncate = *p.PublishOperations.Truncate
		}
	}

	params := &postgresql.PublicationParams{
		Name:                    name,
		Owner:                   p.Owner,
		AllTables:               allTables,
		Tables:                  tables,
		PublishInsert:           publishInsert,
		PublishUpdate:           publishUpdate,
		PublishDelete:           publishDelete,
		PublishTruncate:         publishTruncate,
		PublishViaPartitionRoot: publishViaPartitionRoot,
	}

	if err := e.client.CreatePublication(ctx, params); err != nil {
		return managed.ExternalCreation{}, errors.Wrap(err, errCreate)
	}

	meta.SetExternalName(cr, name)

	return managed.ExternalCreation{}, nil
}

func (e *external) Update(ctx context.Context, mg resource.Managed) (managed.ExternalUpdate, error) {
	cr, ok := mg.(*v1alpha1.Publication)
	if !ok {
		return managed.ExternalUpdate{}, errors.New(errNotPublication)
	}

	name := meta.GetExternalName(cr)
	if name == "" {
		name = cr.GetPublicationName()
	}

	p := cr.Spec.ForProvider
	allTables := p.AllTables != nil && *p.AllTables

	// Build tables list
	tables := make([]postgresql.PublicationTable, len(p.Tables))
	for i, t := range p.Tables {
		schema := t.Schema
		if schema == "" {
			schema = "public"
		}
		tables[i] = postgresql.PublicationTable{
			Schema:  schema,
			Name:    t.Name,
			Columns: t.Columns,
			Where:   t.Where,
		}
	}

	// Build publish operations
	publishInsert := true
	publishUpdate := true
	publishDelete := true
	publishTruncate := false
	if p.PublishOperations != nil {
		if p.PublishOperations.Insert != nil {
			publishInsert = *p.PublishOperations.Insert
		}
		if p.PublishOperations.Update != nil {
			publishUpdate = *p.PublishOperations.Update
		}
		if p.PublishOperations.Delete != nil {
			publishDelete = *p.PublishOperations.Delete
		}
		if p.PublishOperations.Truncate != nil {
			publishTruncate = *p.PublishOperations.Truncate
		}
	}

	params := &postgresql.PublicationParams{
		Name:            name,
		Owner:           p.Owner,
		AllTables:       allTables,
		Tables:          tables,
		PublishInsert:   publishInsert,
		PublishUpdate:   publishUpdate,
		PublishDelete:   publishDelete,
		PublishTruncate: publishTruncate,
	}

	if err := e.client.UpdatePublication(ctx, params); err != nil {
		return managed.ExternalUpdate{}, errors.Wrap(err, errUpdate)
	}

	return managed.ExternalUpdate{}, nil
}

func (e *external) Delete(ctx context.Context, mg resource.Managed) error {
	cr, ok := mg.(*v1alpha1.Publication)
	if !ok {
		return errors.New(errNotPublication)
	}

	name := meta.GetExternalName(cr)
	if name == "" {
		name = cr.GetPublicationName()
	}

	cascade := false
	if cr.Spec.ForProvider.DropCascade != nil {
		cascade = *cr.Spec.ForProvider.DropCascade
	}

	if err := e.client.DeletePublication(ctx, name, cascade); err != nil {
		return errors.Wrap(err, errDelete)
	}

	return nil
}

func isUpToDate(cr *v1alpha1.Publication, obs *postgresql.PublicationObservation) bool {
	p := cr.Spec.ForProvider

	// Check all tables setting
	allTables := p.AllTables != nil && *p.AllTables
	if allTables != obs.AllTables {
		return false
	}

	// Check owner
	if p.Owner != "" && p.Owner != obs.Owner {
		return false
	}

	// Check publish operations
	if p.PublishOperations != nil {
		if p.PublishOperations.Insert != nil && *p.PublishOperations.Insert != obs.Insert {
			return false
		}
		if p.PublishOperations.Update != nil && *p.PublishOperations.Update != obs.Update {
			return false
		}
		if p.PublishOperations.Delete != nil && *p.PublishOperations.Delete != obs.Delete {
			return false
		}
		if p.PublishOperations.Truncate != nil && *p.PublishOperations.Truncate != obs.Truncate {
			return false
		}
	}

	return true
}
