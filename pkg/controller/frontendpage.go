package controller

import (
	"context"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/thegostev/go-kubernetes-controllers/api/v1alpha1"
)

// FrontendPageReconciler records the spec it observed. It does not serve pages.
type FrontendPageReconciler struct {
	client.Client
}

func (r *FrontendPageReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	var page v1alpha1.FrontendPage
	if err := r.Get(ctx, req.NamespacedName, &page); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}
	if !page.DeletionTimestamp.IsZero() || !updateStatus(&page) {
		return ctrl.Result{}, nil
	}
	return ctrl.Result{}, r.Status().Update(ctx, &page)
}

func updateStatus(page *v1alpha1.FrontendPage) bool {
	status := v1alpha1.FrontendPageStatus{
		Phase:              "Observed",
		ObservedGeneration: page.Generation,
		ComponentCount:     len(page.Spec.Components),
		LastUpdated:        page.Status.LastUpdated,
	}
	if page.Status == status {
		return false
	}
	now := metav1.Now()
	status.LastUpdated = &now
	page.Status = status
	return true
}

func SetupFrontendPageController(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&v1alpha1.FrontendPage{}).
		Complete(&FrontendPageReconciler{Client: mgr.GetClient()})
}
