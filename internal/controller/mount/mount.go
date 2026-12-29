package mount

import (
	"context"

	"github.com/crossplane/crossplane-runtime/v2/pkg/event"

	"github.com/pkg/errors"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/crossplane/crossplane-runtime/v2/pkg/controller"
	"github.com/crossplane/crossplane-runtime/v2/pkg/ratelimiter"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	"github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	xpv1 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"github.com/rossigee/provider-vault/internal/features"

	v1beta1 "github.com/rossigee/provider-vault/apis/mount/v1beta1"
	"github.com/rossigee/provider-vault/internal/clients"
)

const (
	errNotMount     = "managed resource is not a Mount custom resource"
	errTrackPCUsage = "cannot track ProviderConfig usage"
	errGetPC        = "cannot get ProviderConfig"
	errGetCreds     = "cannot get credentials"
	errCreateMount  = "cannot create Vault mount"
	errTuneMount    = "cannot tune Vault mount"
	errDeleteMount  = "cannot delete Vault mount"
)

func Setup(mgr ctrl.Manager, o controller.Options) error {
	name := managed.ControllerName(v1beta1.MountKind)

	opts := []managed.ReconcilerOption{
		managed.WithExternalConnector(&connector{
			kube: mgr.GetClient(),
		}),
		managed.WithLogger(o.Logger.WithValues("controller", name)),
		managed.WithPollInterval(o.PollInterval),
		managed.WithRecorder(event.NewAPIRecorder(mgr.GetEventRecorder(name))),
		managed.WithDeterministicExternalName(true),
	}
	if o.Features.Enabled(features.EnableAlphaManagementPolicies) {
		opts = append(opts, managed.WithManagementPolicies())
	}

	r := managed.NewReconciler(mgr,
		resource.ManagedKind(v1beta1.MountGroupVersionKind),
		opts...)

	return ctrl.NewControllerManagedBy(mgr).
		Named(name).
		WithOptions(o.ForControllerRuntime()).
		For(&v1beta1.Mount{}).
		Complete(ratelimiter.NewReconciler(name, r, o.GlobalRateLimiter))
}

type connector struct {
	kube client.Client
}

func (c *connector) Connect(ctx context.Context, mg resource.Managed) (managed.ExternalClient, error) {
	cr, ok := mg.(*v1beta1.Mount)
	if !ok {
		return nil, errors.New(errNotMount)
	}

	if err := clients.TrackUsage(ctx, c.kube, cr); err != nil {
		return nil, errors.Wrap(err, errTrackPCUsage)
	}

	svc, err := clients.Connect(ctx, c.kube, cr)
	if err != nil {
		return nil, err
	}

	return &external{service: svc}, nil
}

type external struct {
	service *clients.VaultClient
}

func (c *external) Disconnect(ctx context.Context) error {
	return nil
}

func (e *external) Observe(ctx context.Context, mg resource.Managed) (managed.ExternalObservation, error) {
	cr, ok := mg.(*v1beta1.Mount)
	if !ok {
		return managed.ExternalObservation{}, errors.New(errNotMount)
	}

	// The tune view reports the lease TTLs Vault applies. The sys/mounts view
	// reports 0 for them on mounts that have TTLs set, so it cannot be used here.
	data, err := e.service.GetMountTune(ctx, cr.Spec.ForProvider.Path)
	if err != nil {
		if clients.IsNotFound(err) {
			return managed.ExternalObservation{ResourceExists: false}, nil
		}
		return managed.ExternalObservation{}, err
	}

	cr.Status.AtProvider.Path = cr.Spec.ForProvider.Path

	upToDate := true
	if d, ok := data["description"].(string); ok && cr.Spec.ForProvider.Description != "" && d != cr.Spec.ForProvider.Description {
		upToDate = false
	}
	if d, ok := data["default_lease_ttl"].(float64); ok && cr.Spec.ForProvider.DefaultLeaseTTL > 0 && int64(d) != int64(cr.Spec.ForProvider.DefaultLeaseTTL) {
		upToDate = false
	}
	if d, ok := data["max_lease_ttl"].(float64); ok && cr.Spec.ForProvider.MaxLeaseTTL > 0 && int64(d) != int64(cr.Spec.ForProvider.MaxLeaseTTL) {
		upToDate = false
	}

	cr.Status.SetConditions(xpv1.Available())

	return managed.ExternalObservation{
		ResourceExists:   true,
		ResourceUpToDate: upToDate,
	}, nil
}

func (e *external) Create(ctx context.Context, mg resource.Managed) (managed.ExternalCreation, error) {
	cr, ok := mg.(*v1beta1.Mount)
	if !ok {
		return managed.ExternalCreation{}, errors.New(errNotMount)
	}

	if err := e.service.EnableMount(ctx,
		cr.Spec.ForProvider.Path,
		cr.Spec.ForProvider.Type,
		cr.Spec.ForProvider.Description,
		cr.Spec.ForProvider.DefaultLeaseTTL,
		cr.Spec.ForProvider.MaxLeaseTTL,
		cr.Spec.ForProvider.Options,
		cr.Spec.ForProvider.Config,
	); err != nil {
		return managed.ExternalCreation{}, errors.Wrap(err, errCreateMount)
	}

	return managed.ExternalCreation{}, nil
}

func (e *external) Update(ctx context.Context, mg resource.Managed) (managed.ExternalUpdate, error) {
	cr, ok := mg.(*v1beta1.Mount)
	if !ok {
		return managed.ExternalUpdate{}, errors.New(errNotMount)
	}

	// The mount exists, so it is tuned in place. EnableMount would fail with
	// "path is already in use".
	if err := e.service.TuneMount(ctx,
		cr.Spec.ForProvider.Path,
		cr.Spec.ForProvider.Description,
		cr.Spec.ForProvider.DefaultLeaseTTL,
		cr.Spec.ForProvider.MaxLeaseTTL,
	); err != nil {
		return managed.ExternalUpdate{}, errors.Wrap(err, errTuneMount)
	}

	return managed.ExternalUpdate{}, nil
}

func (e *external) Delete(ctx context.Context, mg resource.Managed) (managed.ExternalDelete, error) {
	cr, ok := mg.(*v1beta1.Mount)
	if !ok {
		return managed.ExternalDelete{}, errors.New(errNotMount)
	}

	if err := e.service.DisableMount(ctx, cr.Spec.ForProvider.Path); err != nil {
		return managed.ExternalDelete{}, errors.Wrap(err, errDeleteMount)
	}

	return managed.ExternalDelete{}, nil
}
