// Package subscription contains the Subscription controller.
package subscription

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
	errNotSubscription = "managed resource is not a Subscription custom resource"
	errTrackPCUsage    = "cannot track ProviderConfig usage"
	errConnect         = "cannot connect to PostgreSQL"
	errObserve         = "cannot observe subscription"
	errCreate          = "cannot create subscription"
	errUpdate          = "cannot update subscription"
	errDelete          = "cannot delete subscription"
	errGetConnSecret   = "cannot get connection secret"
)

// Setup adds a controller that reconciles Subscription resources.
func Setup(mgr ctrl.Manager, o controller.Options) error {
	name := managed.ControllerName(v1alpha1.SubscriptionGroupKind)

	r := managed.NewReconciler(mgr,
		resource.ManagedKind(v1alpha1.SubscriptionGroupVersionKind),
		managed.WithExternalConnecter(&connector{kube: mgr.GetClient()}),
		managed.WithLogger(o.Logger.WithValues("controller", name)),
		managed.WithPollInterval(o.PollInterval),
		managed.WithRecorder(event.NewAPIRecorder(mgr.GetEventRecorderFor(name))),
	)

	return ctrl.NewControllerManagedBy(mgr).
		Named(name).
		WithOptions(o.ForControllerRuntime()).
		For(&v1alpha1.Subscription{}).
		Complete(r)
}

type connector struct {
	kube client.Client
}

func (c *connector) Connect(ctx context.Context, mg resource.Managed) (managed.ExternalClient, error) {
	cr, ok := mg.(*v1alpha1.Subscription)
	if !ok {
		return nil, errors.New(errNotSubscription)
	}

	if err := resource.NewProviderConfigUsageTracker(c.kube, &providerv1alpha1.ProviderConfigUsage{}).Track(ctx, mg); err != nil {
		return nil, errors.Wrap(err, errTrackPCUsage)
	}

	conn := pgcontroller.NewConnector(c.kube)
	pgClient, err := conn.ConnectToDatabase(ctx, cr, cr.Spec.ForProvider.Database)
	if err != nil {
		return nil, errors.Wrap(err, errConnect)
	}

	return &external{client: pgClient, kube: c.kube}, nil
}

type external struct {
	client *postgresql.Client
	kube   client.Client
}

func (e *external) Observe(ctx context.Context, mg resource.Managed) (managed.ExternalObservation, error) {
	cr, ok := mg.(*v1alpha1.Subscription)
	if !ok {
		return managed.ExternalObservation{}, errors.New(errNotSubscription)
	}

	name := cr.GetSubscriptionName()
	if meta.GetExternalName(cr) != "" {
		name = meta.GetExternalName(cr)
	}

	obs, err := e.client.ObserveSubscription(ctx, name)
	if err != nil {
		return managed.ExternalObservation{}, errors.Wrap(err, errObserve)
	}

	if !obs.Exists {
		return managed.ExternalObservation{
			ResourceExists: false,
		}, nil
	}

	// Update status
	cr.Status.AtProvider = v1alpha1.SubscriptionObservation{
		OID:          obs.OID,
		Owner:        obs.Owner,
		Enabled:      obs.Enabled,
		SlotName:     obs.SlotName,
		ReceivedLSN:  obs.ReceivedLSN,
		LatestEndLSN: obs.LatestEndLSN,
		State:        obs.State,
	}

	upToDate := isUpToDate(cr, obs)

	cr.SetConditions(xpv1.Available())

	return managed.ExternalObservation{
		ResourceExists:   true,
		ResourceUpToDate: upToDate,
	}, nil
}

func (e *external) Create(ctx context.Context, mg resource.Managed) (managed.ExternalCreation, error) {
	cr, ok := mg.(*v1alpha1.Subscription)
	if !ok {
		return managed.ExternalCreation{}, errors.New(errNotSubscription)
	}

	name := cr.GetSubscriptionName()
	if meta.GetExternalName(cr) != "" {
		name = meta.GetExternalName(cr)
	}

	// Get connection string from secret
	connSecret := &corev1.Secret{}
	if err := e.kube.Get(ctx, types.NamespacedName{
		Namespace: cr.Spec.ForProvider.ConnectionSecretRef.Namespace,
		Name:      cr.Spec.ForProvider.ConnectionSecretRef.Name,
	}, connSecret); err != nil {
		return managed.ExternalCreation{}, errors.Wrap(err, errGetConnSecret)
	}

	connKey := cr.Spec.ForProvider.ConnectionSecretRef.Key
	if connKey == "" {
		connKey = "connectionString"
	}
	connString := string(connSecret.Data[connKey])

	p := cr.Spec.ForProvider

	enabled := true
	if p.Enabled != nil {
		enabled = *p.Enabled
	}
	createSlot := true
	if p.CreateSlot != nil {
		createSlot = *p.CreateSlot
	}
	copyData := true
	if p.CopyData != nil {
		copyData = *p.CopyData
	}
	connect := true
	if p.Connect != nil {
		connect = *p.Connect
	}
	binary := false
	if p.Binary != nil {
		binary = *p.Binary
	}
	twoPhase := false
	if p.TwoPhase != nil {
		twoPhase = *p.TwoPhase
	}
	disableOnError := false
	if p.DisableOnError != nil {
		disableOnError = *p.DisableOnError
	}

	synchronousCommit := "off"
	if p.SynchronousCommit != "" {
		synchronousCommit = p.SynchronousCommit
	}

	streaming := "off"
	if p.Streaming != "" {
		streaming = p.Streaming
	}

	params := &postgresql.SubscriptionParams{
		Name:              name,
		Owner:             p.Owner,
		ConnectionString:  connString,
		Publications:      p.Publications,
		Enabled:           enabled,
		CreateSlot:        createSlot,
		SlotName:          p.SlotName,
		CopyData:          copyData,
		SynchronousCommit: synchronousCommit,
		Connect:           connect,
		Binary:            binary,
		Streaming:         streaming,
		TwoPhase:          twoPhase,
		DisableOnError:    disableOnError,
	}

	if err := e.client.CreateSubscription(ctx, params); err != nil {
		return managed.ExternalCreation{}, errors.Wrap(err, errCreate)
	}

	meta.SetExternalName(cr, name)

	return managed.ExternalCreation{}, nil
}

func (e *external) Update(ctx context.Context, mg resource.Managed) (managed.ExternalUpdate, error) {
	cr, ok := mg.(*v1alpha1.Subscription)
	if !ok {
		return managed.ExternalUpdate{}, errors.New(errNotSubscription)
	}

	name := meta.GetExternalName(cr)
	if name == "" {
		name = cr.GetSubscriptionName()
	}

	// Get connection string from secret if we need to update it
	var connString string
	connSecret := &corev1.Secret{}
	if err := e.kube.Get(ctx, types.NamespacedName{
		Namespace: cr.Spec.ForProvider.ConnectionSecretRef.Namespace,
		Name:      cr.Spec.ForProvider.ConnectionSecretRef.Name,
	}, connSecret); err == nil {
		connKey := cr.Spec.ForProvider.ConnectionSecretRef.Key
		if connKey == "" {
			connKey = "connectionString"
		}
		connString = string(connSecret.Data[connKey])
	}

	p := cr.Spec.ForProvider

	enabled := true
	if p.Enabled != nil {
		enabled = *p.Enabled
	}

	params := &postgresql.SubscriptionParams{
		Name:             name,
		Owner:            p.Owner,
		ConnectionString: connString,
		Publications:     p.Publications,
		Enabled:          enabled,
	}

	if err := e.client.UpdateSubscription(ctx, params); err != nil {
		return managed.ExternalUpdate{}, errors.Wrap(err, errUpdate)
	}

	return managed.ExternalUpdate{}, nil
}

func (e *external) Delete(ctx context.Context, mg resource.Managed) error {
	cr, ok := mg.(*v1alpha1.Subscription)
	if !ok {
		return errors.New(errNotSubscription)
	}

	name := meta.GetExternalName(cr)
	if name == "" {
		name = cr.GetSubscriptionName()
	}

	cascade := false
	if cr.Spec.ForProvider.DropCascade != nil {
		cascade = *cr.Spec.ForProvider.DropCascade
	}

	if err := e.client.DeleteSubscription(ctx, name, cascade); err != nil {
		return errors.Wrap(err, errDelete)
	}

	return nil
}

func isUpToDate(cr *v1alpha1.Subscription, obs *postgresql.SubscriptionObservation) bool {
	p := cr.Spec.ForProvider

	// Check enabled state
	enabled := true
	if p.Enabled != nil {
		enabled = *p.Enabled
	}
	if enabled != obs.Enabled {
		return false
	}

	// Check owner
	if p.Owner != "" && p.Owner != obs.Owner {
		return false
	}

	return true
}
