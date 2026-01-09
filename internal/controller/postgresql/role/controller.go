// Package role contains the Role controller.
package role

import (
	"context"

	xpv1 "github.com/crossplane/crossplane-runtime/apis/common/v1"
	"github.com/crossplane/crossplane-runtime/pkg/controller"
	"github.com/crossplane/crossplane-runtime/pkg/event"
	"github.com/crossplane/crossplane-runtime/pkg/meta"
	"github.com/crossplane/crossplane-runtime/pkg/reconciler/managed"
	"github.com/crossplane/crossplane-runtime/pkg/resource"
	"github.com/pkg/errors"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/crossplane-contrib/provider-postgresql/apis/postgresql/v1alpha1"
	providerv1alpha1 "github.com/crossplane-contrib/provider-postgresql/apis/v1alpha1"
	"github.com/crossplane-contrib/provider-postgresql/internal/clients/postgresql"
	pgcontroller "github.com/crossplane-contrib/provider-postgresql/internal/controller/postgresql"
)

const (
	errNotRole      = "managed resource is not a Role custom resource"
	errTrackPCUsage = "cannot track ProviderConfig usage"
	errConnect      = "cannot connect to PostgreSQL"
	errObserve      = "cannot observe role"
	errCreate       = "cannot create role"
	errUpdate       = "cannot update role"
	errDelete       = "cannot delete role"
	errGetPassword  = "cannot get password secret"
)

// Setup adds a controller that reconciles Role resources.
func Setup(mgr ctrl.Manager, o controller.Options) error {
	name := managed.ControllerName(v1alpha1.RoleGroupKind)

	r := managed.NewReconciler(mgr,
		resource.ManagedKind(v1alpha1.RoleGroupVersionKind),
		managed.WithExternalConnecter(&connector{kube: mgr.GetClient()}),
		managed.WithLogger(o.Logger.WithValues("controller", name)),
		managed.WithPollInterval(o.PollInterval),
		managed.WithRecorder(event.NewAPIRecorder(mgr.GetEventRecorderFor(name))),
	)

	return ctrl.NewControllerManagedBy(mgr).
		Named(name).
		WithOptions(o.ForControllerRuntime()).
		For(&v1alpha1.Role{}).
		Complete(r)
}

type connector struct {
	kube client.Client
}

func (c *connector) Connect(ctx context.Context, mg resource.Managed) (managed.ExternalClient, error) {
	cr, ok := mg.(*v1alpha1.Role)
	if !ok {
		return nil, errors.New(errNotRole)
	}

	if err := resource.NewProviderConfigUsageTracker(c.kube, &providerv1alpha1.ProviderConfigUsage{}).Track(ctx, mg); err != nil {
		return nil, errors.Wrap(err, errTrackPCUsage)
	}

	conn := pgcontroller.NewConnector(c.kube)
	client, err := conn.Connect(ctx, cr)
	if err != nil {
		return nil, errors.Wrap(err, errConnect)
	}

	return &external{client: client, kube: c.kube}, nil
}

type external struct {
	client *postgresql.Client
	kube   client.Client
}

func (e *external) Observe(ctx context.Context, mg resource.Managed) (managed.ExternalObservation, error) {
	cr, ok := mg.(*v1alpha1.Role)
	if !ok {
		return managed.ExternalObservation{}, errors.New(errNotRole)
	}

	name := cr.GetRoleName()
	if meta.GetExternalName(cr) != "" {
		name = meta.GetExternalName(cr)
	}

	obs, err := e.client.ObserveRole(ctx, name)
	if err != nil {
		return managed.ExternalObservation{}, errors.Wrap(err, errObserve)
	}

	if !obs.Exists {
		return managed.ExternalObservation{
			ResourceExists: false,
		}, nil
	}

	// Update status
	cr.Status.AtProvider = v1alpha1.RoleObservation{
		OID:             obs.OID,
		Login:           obs.Login,
		Superuser:       obs.Superuser,
		CreateDb:        obs.CreateDb,
		CreateRole:      obs.CreateRole,
		Inherit:         obs.Inherit,
		Replication:     obs.Replication,
		BypassRls:       obs.BypassRls,
		ConnectionLimit: obs.ConnectionLimit,
		ValidUntil:      obs.ValidUntil,
		MemberOf:        obs.MemberOf,
	}

	upToDate := isUpToDate(cr, obs)

	cr.SetConditions(xpv1.Available())

	return managed.ExternalObservation{
		ResourceExists:   true,
		ResourceUpToDate: upToDate,
	}, nil
}

func (e *external) Create(ctx context.Context, mg resource.Managed) (managed.ExternalCreation, error) {
	cr, ok := mg.(*v1alpha1.Role)
	if !ok {
		return managed.ExternalCreation{}, errors.New(errNotRole)
	}

	name := cr.GetRoleName()
	if meta.GetExternalName(cr) != "" {
		name = meta.GetExternalName(cr)
	}

	// Get password from secret if specified
	password := ""
	if cr.Spec.ForProvider.PasswordSecretRef != nil {
		secret := &corev1.Secret{}
		if err := e.kube.Get(ctx, types.NamespacedName{
			Namespace: cr.Spec.ForProvider.PasswordSecretRef.Namespace,
			Name:      cr.Spec.ForProvider.PasswordSecretRef.Name,
		}, secret); err != nil {
			return managed.ExternalCreation{}, errors.Wrap(err, errGetPassword)
		}
		password = string(secret.Data[cr.Spec.ForProvider.PasswordSecretRef.Key])
	}

	params := &postgresql.RoleParams{
		Name:                    name,
		Password:                password,
		Login:                   cr.Spec.ForProvider.Login,
		Superuser:               cr.Spec.ForProvider.Superuser,
		CreateDb:                cr.Spec.ForProvider.CreateDb,
		CreateRole:              cr.Spec.ForProvider.CreateRole,
		Inherit:                 cr.Spec.ForProvider.Inherit,
		Replication:             cr.Spec.ForProvider.Replication,
		BypassRls:               cr.Spec.ForProvider.BypassRls,
		ConnectionLimit:         cr.Spec.ForProvider.ConnectionLimit,
		ValidUntil:              cr.Spec.ForProvider.ValidUntil,
		Roles:                   cr.Spec.ForProvider.Roles,
		InRoles:                 cr.Spec.ForProvider.InRoles,
		ConfigurationParameters: cr.Spec.ForProvider.ConfigurationParameters,
	}

	if err := e.client.CreateRole(ctx, params); err != nil {
		return managed.ExternalCreation{}, errors.Wrap(err, errCreate)
	}

	meta.SetExternalName(cr, name)

	return managed.ExternalCreation{}, nil
}

func (e *external) Update(ctx context.Context, mg resource.Managed) (managed.ExternalUpdate, error) {
	cr, ok := mg.(*v1alpha1.Role)
	if !ok {
		return managed.ExternalUpdate{}, errors.New(errNotRole)
	}

	name := meta.GetExternalName(cr)
	if name == "" {
		name = cr.GetRoleName()
	}

	// Get password from secret if specified
	password := ""
	if cr.Spec.ForProvider.PasswordSecretRef != nil {
		secret := &corev1.Secret{}
		if err := e.kube.Get(ctx, types.NamespacedName{
			Namespace: cr.Spec.ForProvider.PasswordSecretRef.Namespace,
			Name:      cr.Spec.ForProvider.PasswordSecretRef.Name,
		}, secret); err != nil {
			return managed.ExternalUpdate{}, errors.Wrap(err, errGetPassword)
		}
		password = string(secret.Data[cr.Spec.ForProvider.PasswordSecretRef.Key])
	}

	params := &postgresql.RoleParams{
		Name:                    name,
		Password:                password,
		Login:                   cr.Spec.ForProvider.Login,
		Superuser:               cr.Spec.ForProvider.Superuser,
		CreateDb:                cr.Spec.ForProvider.CreateDb,
		CreateRole:              cr.Spec.ForProvider.CreateRole,
		Inherit:                 cr.Spec.ForProvider.Inherit,
		Replication:             cr.Spec.ForProvider.Replication,
		BypassRls:               cr.Spec.ForProvider.BypassRls,
		ConnectionLimit:         cr.Spec.ForProvider.ConnectionLimit,
		ValidUntil:              cr.Spec.ForProvider.ValidUntil,
		InRoles:                 cr.Spec.ForProvider.InRoles,
		ConfigurationParameters: cr.Spec.ForProvider.ConfigurationParameters,
	}

	if err := e.client.UpdateRole(ctx, params); err != nil {
		return managed.ExternalUpdate{}, errors.Wrap(err, errUpdate)
	}

	return managed.ExternalUpdate{}, nil
}

func (e *external) Delete(ctx context.Context, mg resource.Managed) error {
	cr, ok := mg.(*v1alpha1.Role)
	if !ok {
		return errors.New(errNotRole)
	}

	name := meta.GetExternalName(cr)
	if name == "" {
		name = cr.GetRoleName()
	}

	if err := e.client.DeleteRole(ctx, name); err != nil {
		return errors.Wrap(err, errDelete)
	}

	return nil
}

func isUpToDate(cr *v1alpha1.Role, obs *postgresql.RoleObservation) bool {
	p := cr.Spec.ForProvider

	if p.Login != nil && *p.Login != obs.Login {
		return false
	}
	if p.Superuser != nil && *p.Superuser != obs.Superuser {
		return false
	}
	if p.CreateDb != nil && *p.CreateDb != obs.CreateDb {
		return false
	}
	if p.CreateRole != nil && *p.CreateRole != obs.CreateRole {
		return false
	}
	if p.Inherit != nil && *p.Inherit != obs.Inherit {
		return false
	}
	if p.Replication != nil && *p.Replication != obs.Replication {
		return false
	}
	if p.BypassRls != nil && *p.BypassRls != obs.BypassRls {
		return false
	}
	if p.ConnectionLimit != nil && *p.ConnectionLimit != obs.ConnectionLimit {
		return false
	}

	return true
}
