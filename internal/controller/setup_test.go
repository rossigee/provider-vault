package controller

import (
	"context"
	"sync"
	"testing"
	"time"

	xpcontroller "github.com/crossplane/crossplane-runtime/v2/pkg/controller"
	"github.com/crossplane/crossplane-runtime/v2/pkg/feature"
	"github.com/crossplane/crossplane-runtime/v2/pkg/logging"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/rest"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/manager"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	"github.com/rossigee/provider-vault/apis"
)

// capturingManager records the controllers registered with it.
type capturingManager struct {
	manager.Manager

	controllers []reconcile.Reconciler
}

func (m *capturingManager) Add(r manager.Runnable) error {
	if c, ok := r.(reconcile.Reconciler); ok {
		m.controllers = append(m.controllers, c)
	}
	return m.Manager.Add(r)
}

// delayLimiter delays every item it is asked about.
type delayLimiter struct {
	delay time.Duration

	mu    sync.Mutex
	items map[string]struct{}
}

func (l *delayLimiter) When(item string) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.items[item] = struct{}{}
	return l.delay
}

func (l *delayLimiter) Forget(string) {}

func (l *delayLimiter) NumRequeues(string) int { return 0 }

// TestSetupAppliesGlobalRateLimiter guards against a controller being
// registered without the limiter built from --max-reconcile-rate. An unlimited
// controller polls as fast as its workers allow and can exceed the request
// limit of a proxy in front of Vault.
func TestSetupAppliesGlobalRateLimiter(t *testing.T) {
	scheme := runtime.NewScheme()
	if err := apis.AddToScheme(scheme); err != nil {
		t.Fatalf("add APIs to scheme: %v", err)
	}

	skipNameValidation := true
	opts := ctrl.Options{
		Scheme:  scheme,
		Metrics: metricsserver.Options{BindAddress: "0"},
	}
	opts.Controller.SkipNameValidation = &skipNameValidation

	// Nothing listens here. Setup only needs a manager to register with.
	mgr, err := ctrl.NewManager(&rest.Config{Host: "http://127.0.0.1:1"}, opts)
	if err != nil {
		t.Fatalf("create manager: %v", err)
	}

	limiter := &delayLimiter{delay: 42 * time.Second, items: map[string]struct{}{}}
	capture := &capturingManager{Manager: mgr}
	if err := Setup(capture, xpcontroller.Options{
		Logger:                  logging.NewNopLogger(),
		MaxConcurrentReconciles: 1,
		PollInterval:            time.Minute,
		GlobalRateLimiter:       limiter,
		Features:                &feature.Flags{},
	}); err != nil {
		t.Fatalf("Setup: %v", err)
	}
	if len(capture.controllers) == 0 {
		t.Fatal("Setup registered no controllers")
	}

	req := reconcile.Request{NamespacedName: types.NamespacedName{Namespace: "test", Name: "example"}}
	for i, c := range capture.controllers {
		res, err := c.Reconcile(context.Background(), req)
		if err != nil {
			t.Errorf("controller %d reached its reconciler without waiting for the global rate limiter: %v", i, err)
			continue
		}
		if res.RequeueAfter != limiter.delay {
			t.Errorf("controller %d: RequeueAfter = %s, want %s from the global rate limiter", i, res.RequeueAfter, limiter.delay)
		}
	}

	// Controllers share one limiter, so each needs its own name in it.
	if got, want := len(limiter.items), len(capture.controllers); got != want {
		t.Errorf("global rate limiter saw %d distinct items, want %d (one per controller)", got, want)
	}
}
