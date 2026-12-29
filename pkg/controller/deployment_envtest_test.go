//go:build integration

package controller

import (
	"context"
	"testing"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/envtest"
	metrics "sigs.k8s.io/controller-runtime/pkg/metrics/server"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

func TestDeploymentReconciliation(t *testing.T) {
	env := &envtest.Environment{}
	cfg, err := env.Start()
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := env.Stop(); err != nil {
			t.Error(err)
		}
	}()

	mgr, err := ctrl.NewManager(cfg, ctrl.Options{Metrics: metrics.Options{BindAddress: "0"}})
	if err != nil {
		t.Fatal(err)
	}

	labels := map[string]string{"app": "test"}
	deploy := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Name: "test-deploy", Namespace: "default"},
		Spec: appsv1.DeploymentSpec{
			Replicas: new(int32(1)),
			Selector: &metav1.LabelSelector{MatchLabels: labels},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{Labels: labels},
				Spec:       corev1.PodSpec{Containers: []corev1.Container{{Name: "web", Image: "nginx"}}},
			},
		},
	}
	key := client.ObjectKeyFromObject(deploy)
	k8s := mgr.GetClient()
	// A watch can coalesce events. Check the state the reconciler actually reads.
	observed := make(chan int32, 4)
	const deleted int32 = -1
	observe := reconcile.Func(func(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
		if req.NamespacedName != key {
			return ctrl.Result{}, nil
		}
		var current appsv1.Deployment
		replicas := deleted
		if err := k8s.Get(ctx, key, &current); err == nil {
			replicas = *current.Spec.Replicas
		} else if !apierrors.IsNotFound(err) {
			return ctrl.Result{}, err
		}
		select {
		case observed <- replicas:
		case <-ctx.Done():
		}
		return ctrl.Result{}, nil
	})
	if err := ctrl.NewControllerManagedBy(mgr).For(&appsv1.Deployment{}).Complete(observe); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	done := make(chan struct{})
	go func() {
		defer close(done)
		if err := mgr.Start(ctx); err != nil {
			t.Errorf("manager: %v", err)
		}
	}()
	defer func() {
		cancel()
		<-done
	}()

	waitFor := func(want int32) {
		t.Helper()
		for {
			select {
			case got := <-observed:
				if got == want {
					return
				}
			case <-done:
				t.Fatalf("manager stopped before observing %d", want)
			case <-ctx.Done():
				t.Fatalf("waiting for %d: %v", want, ctx.Err())
			}
		}
	}

	if err := k8s.Create(ctx, deploy); err != nil {
		t.Fatal(err)
	}
	waitFor(1)
	deploy.Spec.Replicas = new(int32(2))
	if err := k8s.Update(ctx, deploy); err != nil {
		t.Fatal(err)
	}
	waitFor(2)
	if err := k8s.Delete(ctx, deploy); err != nil {
		t.Fatal(err)
	}
	waitFor(deleted)
}
