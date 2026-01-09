// Package rowlevelsecurity contains the RowLevelSecurity controller.
package rowlevelsecurity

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
	errNotRLS       = "managed resource is not a RowLevelSecurity custom resource"
	errTrackPCUsage = "cannot track ProviderConfig usage"
	errConnect      = "cannot connect to PostgreSQL"
	errObserve      = "cannot observe RLS"
	errCreate       = "cannot configure RLS"
	errUpdate       = "cannot update RLS"
	errDelete       = "cannot disable RLS"
)

// Setup adds a controller that reconciles RowLevelSecurity resources.
func Setup(mgr ctrl.Manager, o controller.Options) error {
	name := managed.ControllerName(v1alpha1.RowLevelSecurityGroupKind)

	r := managed.NewReconciler(mgr,
		resource.ManagedKind(v1alpha1.RowLevelSecurityGroupVersionKind),
		managed.WithExternalConnecter(&connector{kube: mgr.GetClient()}),
		managed.WithLogger(o.Logger.WithValues("controller", name)),
		managed.WithPollInterval(o.PollInterval),
		managed.WithRecorder(event.NewAPIRecorder(mgr.GetEventRecorderFor(name))),
	)

	return ctrl.NewControllerManagedBy(mgr).
		Named(name).
		WithOptions(o.ForControllerRuntime()).
		For(&v1alpha1.RowLevelSecurity{}).
		Complete(r)
}

type connector struct {
	kube client.Client
}

func (c *connector) Connect(ctx context.Context, mg resource.Managed) (managed.ExternalClient, error) {
	cr, ok := mg.(*v1alpha1.RowLevelSecurity)
	if !ok {
		return nil, errors.New(errNotRLS)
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
	cr, ok := mg.(*v1alpha1.RowLevelSecurity)
	if !ok {
		return managed.ExternalObservation{}, errors.New(errNotRLS)
	}

	p := cr.Spec.ForProvider
	schema := p.Schema
	if schema == "" {
		schema = "public"
	}

	obs, err := e.client.ObserveRLS(ctx, schema, p.Table)
	if err != nil {
		return managed.ExternalObservation{}, errors.Wrap(err, errObserve)
	}

	if !obs.Exists {
		return managed.ExternalObservation{
			ResourceExists: false,
		}, nil
	}

	// Update status
	policies := make([]v1alpha1.RLSPolicyObservation, len(obs.Policies))
	for i, pol := range obs.Policies {
		policies[i] = v1alpha1.RLSPolicyObservation{
			Name:       pol.Name,
			Command:    pol.Command,
			Permissive: pol.Permissive,
			Roles:      pol.Roles,
		}
	}

	cr.Status.AtProvider = v1alpha1.RowLevelSecurityObservation{
		Enabled:               obs.Enabled,
		ForceRowLevelSecurity: obs.ForceRowLevelSecurity,
		Policies:              policies,
	}

	upToDate := isUpToDate(cr, obs)

	cr.SetConditions(xpv1.Available())

	return managed.ExternalObservation{
		ResourceExists:   true,
		ResourceUpToDate: upToDate,
	}, nil
}

func (e *external) Create(ctx context.Context, mg resource.Managed) (managed.ExternalCreation, error) {
	cr, ok := mg.(*v1alpha1.RowLevelSecurity)
	if !ok {
		return managed.ExternalCreation{}, errors.New(errNotRLS)
	}

	if err := e.applyRLS(ctx, cr); err != nil {
		return managed.ExternalCreation{}, errors.Wrap(err, errCreate)
	}

	return managed.ExternalCreation{}, nil
}

func (e *external) Update(ctx context.Context, mg resource.Managed) (managed.ExternalUpdate, error) {
	cr, ok := mg.(*v1alpha1.RowLevelSecurity)
	if !ok {
		return managed.ExternalUpdate{}, errors.New(errNotRLS)
	}

	if err := e.applyRLS(ctx, cr); err != nil {
		return managed.ExternalUpdate{}, errors.Wrap(err, errUpdate)
	}

	return managed.ExternalUpdate{}, nil
}

func (e *external) Delete(ctx context.Context, mg resource.Managed) error {
	cr, ok := mg.(*v1alpha1.RowLevelSecurity)
	if !ok {
		return errors.New(errNotRLS)
	}

	p := cr.Spec.ForProvider
	schema := p.Schema
	if schema == "" {
		schema = "public"
	}

	// Delete all policies first
	obs, err := e.client.ObserveRLS(ctx, schema, p.Table)
	if err != nil {
		return errors.Wrap(err, errObserve)
	}

	for _, pol := range obs.Policies {
		if err := e.client.DeleteRLSPolicy(ctx, schema, p.Table, pol.Name); err != nil {
			return errors.Wrap(err, errDelete)
		}
	}

	// Disable RLS
	if err := e.client.DisableRLS(ctx, schema, p.Table); err != nil {
		return errors.Wrap(err, errDelete)
	}

	return nil
}

func (e *external) applyRLS(ctx context.Context, cr *v1alpha1.RowLevelSecurity) error {
	p := cr.Spec.ForProvider
	schema := p.Schema
	if schema == "" {
		schema = "public"
	}

	enabled := true
	if p.Enabled != nil {
		enabled = *p.Enabled
	}

	forceRLS := false
	if p.ForceRowLevelSecurity != nil {
		forceRLS = *p.ForceRowLevelSecurity
	}

	// Convert policies
	policies := make([]postgresql.RLSPolicy, len(p.Policies))
	for i, pol := range p.Policies {
		permissive := true
		if pol.Permissive != nil {
			permissive = *pol.Permissive
		}

		command := postgresql.RLSPolicyCommandAll
		if pol.Command != "" {
			command = postgresql.RLSPolicyCommand(pol.Command)
		}

		policies[i] = postgresql.RLSPolicy{
			Name:       pol.Name,
			Command:    command,
			Roles:      pol.Roles,
			Using:      pol.Using,
			WithCheck:  pol.WithCheck,
			Permissive: permissive,
		}
	}

	params := &postgresql.RLSParams{
		Schema:                schema,
		Table:                 p.Table,
		Enabled:               enabled,
		ForceRowLevelSecurity: forceRLS,
		Policies:              policies,
	}

	return e.client.ApplyRLS(ctx, params)
}

func isUpToDate(cr *v1alpha1.RowLevelSecurity, obs *postgresql.RLSObservation) bool {
	p := cr.Spec.ForProvider

	// Check enabled state
	enabled := true
	if p.Enabled != nil {
		enabled = *p.Enabled
	}
	if enabled != obs.Enabled {
		return false
	}

	// Check force RLS
	forceRLS := false
	if p.ForceRowLevelSecurity != nil {
		forceRLS = *p.ForceRowLevelSecurity
	}
	if forceRLS != obs.ForceRowLevelSecurity {
		return false
	}

	// Check policy count
	if len(p.Policies) != len(obs.Policies) {
		return false
	}

	// Check if all desired policies exist
	existingPolicies := make(map[string]bool)
	for _, pol := range obs.Policies {
		existingPolicies[pol.Name] = true
	}
	for _, pol := range p.Policies {
		if !existingPolicies[pol.Name] {
			return false
		}
	}

	return true
}
