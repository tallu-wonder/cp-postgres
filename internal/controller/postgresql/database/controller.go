// Package database contains the Database controller.
package database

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
	errNotDatabase  = "managed resource is not a Database custom resource"
	errTrackPCUsage = "cannot track ProviderConfig usage"
	errConnect      = "cannot connect to PostgreSQL"
	errObserve      = "cannot observe database"
	errCreate       = "cannot create database"
	errUpdate       = "cannot update database"
	errDelete       = "cannot delete database"
)

// Setup adds a controller that reconciles Database resources.
func Setup(mgr ctrl.Manager, o controller.Options) error {
	name := managed.ControllerName(v1alpha1.DatabaseGroupKind)

	r := managed.NewReconciler(mgr,
		resource.ManagedKind(v1alpha1.DatabaseGroupVersionKind),
		managed.WithExternalConnecter(&connector{kube: mgr.GetClient()}),
		managed.WithLogger(o.Logger.WithValues("controller", name)),
		managed.WithPollInterval(o.PollInterval),
		managed.WithRecorder(event.NewAPIRecorder(mgr.GetEventRecorderFor(name))),
	)

	return ctrl.NewControllerManagedBy(mgr).
		Named(name).
		WithOptions(o.ForControllerRuntime()).
		For(&v1alpha1.Database{}).
		Complete(r)
}

type connector struct {
	kube client.Client
}

func (c *connector) Connect(ctx context.Context, mg resource.Managed) (managed.ExternalClient, error) {
	cr, ok := mg.(*v1alpha1.Database)
	if !ok {
		return nil, errors.New(errNotDatabase)
	}

	// Track ProviderConfig usage
	if err := resource.NewProviderConfigUsageTracker(c.kube, &providerv1alpha1.ProviderConfigUsage{}).Track(ctx, mg); err != nil {
		return nil, errors.Wrap(err, errTrackPCUsage)
	}

	conn := pgcontroller.NewConnector(c.kube)
	pgClient, err := conn.Connect(ctx, cr)
	if err != nil {
		return nil, errors.Wrap(err, errConnect)
	}

	return &external{client: pgClient}, nil
}

type external struct {
	client *postgresql.Client
}

func (e *external) Observe(ctx context.Context, mg resource.Managed) (managed.ExternalObservation, error) {
	cr, ok := mg.(*v1alpha1.Database)
	if !ok {
		return managed.ExternalObservation{}, errors.New(errNotDatabase)
	}

	name := cr.GetName()
	if meta.GetExternalName(cr) != "" {
		name = meta.GetExternalName(cr)
	}

	obs, err := e.client.ObserveDatabase(ctx, name)
	if err != nil {
		return managed.ExternalObservation{}, errors.Wrap(err, errObserve)
	}

	if !obs.Exists {
		return managed.ExternalObservation{
			ResourceExists: false,
		}, nil
	}

	// Update status
	cr.Status.AtProvider = v1alpha1.DatabaseObservation{
		OID:              obs.OID,
		Size:             obs.Size,
		Owner:            obs.Owner,
		Encoding:         obs.Encoding,
		LcCollate:        obs.LcCollate,
		LcCtype:          obs.LcCtype,
		Tablespace:       obs.Tablespace,
		ConnectionLimit:  obs.ConnectionLimit,
		IsTemplate:       obs.IsTemplate,
		AllowConnections: obs.AllowConnections,
	}

	// Check if up to date
	upToDate := isUpToDate(cr, obs)

	cr.SetConditions(xpv1.Available())

	return managed.ExternalObservation{
		ResourceExists:   true,
		ResourceUpToDate: upToDate,
	}, nil
}

func (e *external) Create(ctx context.Context, mg resource.Managed) (managed.ExternalCreation, error) {
	cr, ok := mg.(*v1alpha1.Database)
	if !ok {
		return managed.ExternalCreation{}, errors.New(errNotDatabase)
	}

	name := cr.GetName()
	if meta.GetExternalName(cr) != "" {
		name = meta.GetExternalName(cr)
	}

	params := &postgresql.DatabaseParams{
		Name:             name,
		Owner:            cr.Spec.ForProvider.Owner,
		Encoding:         cr.Spec.ForProvider.Encoding,
		LcCollate:        cr.Spec.ForProvider.LcCollate,
		LcCtype:          cr.Spec.ForProvider.LcCtype,
		Tablespace:       cr.Spec.ForProvider.Tablespace,
		Template:         cr.Spec.ForProvider.Template,
		ConnectionLimit:  cr.Spec.ForProvider.ConnectionLimit,
		IsTemplate:       cr.Spec.ForProvider.IsTemplate,
		AllowConnections: cr.Spec.ForProvider.AllowConnections,
	}

	if err := e.client.CreateDatabase(ctx, params); err != nil {
		return managed.ExternalCreation{}, errors.Wrap(err, errCreate)
	}

	meta.SetExternalName(cr, name)

	return managed.ExternalCreation{}, nil
}

func (e *external) Update(ctx context.Context, mg resource.Managed) (managed.ExternalUpdate, error) {
	cr, ok := mg.(*v1alpha1.Database)
	if !ok {
		return managed.ExternalUpdate{}, errors.New(errNotDatabase)
	}

	name := meta.GetExternalName(cr)
	if name == "" {
		name = cr.GetName()
	}

	params := &postgresql.DatabaseParams{
		Name:             name,
		Owner:            cr.Spec.ForProvider.Owner,
		Tablespace:       cr.Spec.ForProvider.Tablespace,
		ConnectionLimit:  cr.Spec.ForProvider.ConnectionLimit,
		IsTemplate:       cr.Spec.ForProvider.IsTemplate,
		AllowConnections: cr.Spec.ForProvider.AllowConnections,
	}

	if err := e.client.UpdateDatabase(ctx, params); err != nil {
		return managed.ExternalUpdate{}, errors.Wrap(err, errUpdate)
	}

	return managed.ExternalUpdate{}, nil
}

func (e *external) Delete(ctx context.Context, mg resource.Managed) error {
	cr, ok := mg.(*v1alpha1.Database)
	if !ok {
		return errors.New(errNotDatabase)
	}

	name := meta.GetExternalName(cr)
	if name == "" {
		name = cr.GetName()
	}

	if err := e.client.DeleteDatabase(ctx, name); err != nil {
		return errors.Wrap(err, errDelete)
	}

	return nil
}

func isUpToDate(cr *v1alpha1.Database, obs *postgresql.DatabaseObservation) bool {
	p := cr.Spec.ForProvider

	if p.Owner != "" && p.Owner != obs.Owner {
		return false
	}
	if p.ConnectionLimit != nil && *p.ConnectionLimit != obs.ConnectionLimit {
		return false
	}
	if p.IsTemplate != nil && *p.IsTemplate != obs.IsTemplate {
		return false
	}
	if p.AllowConnections != nil && *p.AllowConnections != obs.AllowConnections {
		return false
	}
	if p.Tablespace != "" && p.Tablespace != obs.Tablespace {
		return false
	}

	return true
}
