// Package extension contains the Extension controller.
package extension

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
	errNotExtension = "managed resource is not an Extension custom resource"
	errTrackPCUsage = "cannot track ProviderConfig usage"
	errConnect      = "cannot connect to PostgreSQL"
	errObserve      = "cannot observe extension"
	errCreate       = "cannot create extension"
	errUpdate       = "cannot update extension"
	errDelete       = "cannot delete extension"
)

// Setup adds a controller that reconciles Extension resources.
func Setup(mgr ctrl.Manager, o controller.Options) error {
	name := managed.ControllerName(v1alpha1.ExtensionGroupKind)

	r := managed.NewReconciler(mgr,
		resource.ManagedKind(v1alpha1.ExtensionGroupVersionKind),
		managed.WithExternalConnecter(&connector{kube: mgr.GetClient()}),
		managed.WithLogger(o.Logger.WithValues("controller", name)),
		managed.WithPollInterval(o.PollInterval),
		managed.WithRecorder(event.NewAPIRecorder(mgr.GetEventRecorderFor(name))),
	)

	return ctrl.NewControllerManagedBy(mgr).
		Named(name).
		WithOptions(o.ForControllerRuntime()).
		For(&v1alpha1.Extension{}).
		Complete(r)
}

type connector struct {
	kube client.Client
}

func (c *connector) Connect(ctx context.Context, mg resource.Managed) (managed.ExternalClient, error) {
	cr, ok := mg.(*v1alpha1.Extension)
	if !ok {
		return nil, errors.New(errNotExtension)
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
	cr, ok := mg.(*v1alpha1.Extension)
	if !ok {
		return managed.ExternalObservation{}, errors.New(errNotExtension)
	}

	name := cr.GetExtensionName()
	if meta.GetExternalName(cr) != "" {
		name = meta.GetExternalName(cr)
	}

	obs, err := e.client.ObserveExtension(ctx, name)
	if err != nil {
		return managed.ExternalObservation{}, errors.Wrap(err, errObserve)
	}

	if !obs.Exists {
		return managed.ExternalObservation{
			ResourceExists: false,
		}, nil
	}

	// Update status
	cr.Status.AtProvider = v1alpha1.ExtensionObservation{
		InstalledVersion: obs.InstalledVersion,
		DefaultVersion:   obs.DefaultVersion,
		Schema:           obs.Schema,
		Relocatable:      obs.Relocatable,
	}

	upToDate := isUpToDate(cr, obs)

	cr.SetConditions(xpv1.Available())

	return managed.ExternalObservation{
		ResourceExists:   true,
		ResourceUpToDate: upToDate,
	}, nil
}

func (e *external) Create(ctx context.Context, mg resource.Managed) (managed.ExternalCreation, error) {
	cr, ok := mg.(*v1alpha1.Extension)
	if !ok {
		return managed.ExternalCreation{}, errors.New(errNotExtension)
	}

	name := cr.GetExtensionName()
	if meta.GetExternalName(cr) != "" {
		name = meta.GetExternalName(cr)
	}

	cascade := false
	if cr.Spec.ForProvider.Cascade != nil {
		cascade = *cr.Spec.ForProvider.Cascade
	}

	params := &postgresql.ExtensionParams{
		Name:    name,
		Schema:  cr.Spec.ForProvider.Schema,
		Version: cr.Spec.ForProvider.Version,
		Cascade: cascade,
	}

	if err := e.client.CreateExtension(ctx, params); err != nil {
		return managed.ExternalCreation{}, errors.Wrap(err, errCreate)
	}

	meta.SetExternalName(cr, name)

	return managed.ExternalCreation{}, nil
}

func (e *external) Update(ctx context.Context, mg resource.Managed) (managed.ExternalUpdate, error) {
	cr, ok := mg.(*v1alpha1.Extension)
	if !ok {
		return managed.ExternalUpdate{}, errors.New(errNotExtension)
	}

	name := meta.GetExternalName(cr)
	if name == "" {
		name = cr.GetExtensionName()
	}

	params := &postgresql.ExtensionParams{
		Name:    name,
		Schema:  cr.Spec.ForProvider.Schema,
		Version: cr.Spec.ForProvider.Version,
	}

	if err := e.client.UpdateExtension(ctx, params); err != nil {
		return managed.ExternalUpdate{}, errors.Wrap(err, errUpdate)
	}

	return managed.ExternalUpdate{}, nil
}

func (e *external) Delete(ctx context.Context, mg resource.Managed) error {
	cr, ok := mg.(*v1alpha1.Extension)
	if !ok {
		return errors.New(errNotExtension)
	}

	name := meta.GetExternalName(cr)
	if name == "" {
		name = cr.GetExtensionName()
	}

	cascade := false
	if cr.Spec.ForProvider.DropCascade != nil {
		cascade = *cr.Spec.ForProvider.DropCascade
	}

	if err := e.client.DeleteExtension(ctx, name, cascade); err != nil {
		return errors.Wrap(err, errDelete)
	}

	return nil
}

func isUpToDate(cr *v1alpha1.Extension, obs *postgresql.ExtensionObservation) bool {
	p := cr.Spec.ForProvider

	// Check version
	if p.Version != "" && p.Version != obs.InstalledVersion {
		return false
	}

	// Check schema (only if relocatable)
	if obs.Relocatable && p.Schema != "" && p.Schema != obs.Schema {
		return false
	}

	return true
}
