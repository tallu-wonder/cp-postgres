// Package schema contains the Schema controller.
package schema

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
	errNotSchema    = "managed resource is not a Schema custom resource"
	errTrackPCUsage = "cannot track ProviderConfig usage"
	errConnect      = "cannot connect to PostgreSQL"
	errObserve      = "cannot observe schema"
	errCreate       = "cannot create schema"
	errUpdate       = "cannot update schema"
	errDelete       = "cannot delete schema"
)

// Setup adds a controller that reconciles Schema resources.
func Setup(mgr ctrl.Manager, o controller.Options) error {
	name := managed.ControllerName(v1alpha1.SchemaGroupKind)

	r := managed.NewReconciler(mgr,
		resource.ManagedKind(v1alpha1.SchemaGroupVersionKind),
		managed.WithExternalConnecter(&connector{kube: mgr.GetClient()}),
		managed.WithLogger(o.Logger.WithValues("controller", name)),
		managed.WithPollInterval(o.PollInterval),
		managed.WithRecorder(event.NewAPIRecorder(mgr.GetEventRecorderFor(name))),
	)

	return ctrl.NewControllerManagedBy(mgr).
		Named(name).
		WithOptions(o.ForControllerRuntime()).
		For(&v1alpha1.Schema{}).
		Complete(r)
}

type connector struct {
	kube client.Client
}

func (c *connector) Connect(ctx context.Context, mg resource.Managed) (managed.ExternalClient, error) {
	cr, ok := mg.(*v1alpha1.Schema)
	if !ok {
		return nil, errors.New(errNotSchema)
	}

	if err := resource.NewProviderConfigUsageTracker(c.kube, &providerv1alpha1.ProviderConfigUsage{}).Track(ctx, mg); err != nil {
		return nil, errors.Wrap(err, errTrackPCUsage)
	}

	// Connect to the specific database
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
	cr, ok := mg.(*v1alpha1.Schema)
	if !ok {
		return managed.ExternalObservation{}, errors.New(errNotSchema)
	}

	name := cr.GetSchemaName()
	if meta.GetExternalName(cr) != "" {
		name = meta.GetExternalName(cr)
	}

	obs, err := e.client.ObserveSchema(ctx, name)
	if err != nil {
		return managed.ExternalObservation{}, errors.Wrap(err, errObserve)
	}

	if !obs.Exists {
		return managed.ExternalObservation{
			ResourceExists: false,
		}, nil
	}

	// Update status
	cr.Status.AtProvider = v1alpha1.SchemaObservation{
		OID:   obs.OID,
		Owner: obs.Owner,
	}

	upToDate := isUpToDate(cr, obs)

	cr.SetConditions(xpv1.Available())

	return managed.ExternalObservation{
		ResourceExists:   true,
		ResourceUpToDate: upToDate,
	}, nil
}

func (e *external) Create(ctx context.Context, mg resource.Managed) (managed.ExternalCreation, error) {
	cr, ok := mg.(*v1alpha1.Schema)
	if !ok {
		return managed.ExternalCreation{}, errors.New(errNotSchema)
	}

	name := cr.GetSchemaName()
	if meta.GetExternalName(cr) != "" {
		name = meta.GetExternalName(cr)
	}

	ifNotExists := true
	if cr.Spec.ForProvider.IfNotExists != nil {
		ifNotExists = *cr.Spec.ForProvider.IfNotExists
	}

	params := &postgresql.SchemaParams{
		Name:        name,
		Owner:       cr.Spec.ForProvider.Owner,
		IfNotExists: ifNotExists,
	}

	if err := e.client.CreateSchema(ctx, params); err != nil {
		return managed.ExternalCreation{}, errors.Wrap(err, errCreate)
	}

	meta.SetExternalName(cr, name)

	return managed.ExternalCreation{}, nil
}

func (e *external) Update(ctx context.Context, mg resource.Managed) (managed.ExternalUpdate, error) {
	cr, ok := mg.(*v1alpha1.Schema)
	if !ok {
		return managed.ExternalUpdate{}, errors.New(errNotSchema)
	}

	name := meta.GetExternalName(cr)
	if name == "" {
		name = cr.GetSchemaName()
	}

	params := &postgresql.SchemaParams{
		Name:  name,
		Owner: cr.Spec.ForProvider.Owner,
	}

	if err := e.client.UpdateSchema(ctx, params); err != nil {
		return managed.ExternalUpdate{}, errors.Wrap(err, errUpdate)
	}

	return managed.ExternalUpdate{}, nil
}

func (e *external) Delete(ctx context.Context, mg resource.Managed) error {
	cr, ok := mg.(*v1alpha1.Schema)
	if !ok {
		return errors.New(errNotSchema)
	}

	name := meta.GetExternalName(cr)
	if name == "" {
		name = cr.GetSchemaName()
	}

	cascade := false
	if cr.Spec.ForProvider.DropCascade != nil {
		cascade = *cr.Spec.ForProvider.DropCascade
	}

	if err := e.client.DeleteSchema(ctx, name, cascade); err != nil {
		return errors.Wrap(err, errDelete)
	}

	return nil
}

func isUpToDate(cr *v1alpha1.Schema, obs *postgresql.SchemaObservation) bool {
	p := cr.Spec.ForProvider

	if p.Owner != "" && p.Owner != obs.Owner {
		return false
	}

	return true
}
