package informer

import (
	"context"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/cache"

	"github.com/thegostev/go-kubernetes-controllers/internal/types"
)

func TestWatchDefaultsAndDeletedObjects(t *testing.T) {
	inf, err := NewInformer(&kubernetes.Clientset{}, &types.InformerConfig{Namespace: "demo"})
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := inf.Stop(context.Background()); err != nil {
			t.Error(err)
		}
	}()
	dep := &appsv1.Deployment{}
	dep.Name = "web"
	inf.handleDelete(cache.DeletedFinalStateUnknown{Obj: dep})
	select {
	case event := <-inf.eventQueue:
		if event.Name != dep.Name || event.Type != "delete" {
			t.Fatalf("unexpected event %+v", event)
		}
	default:
		t.Fatal("missing delete event")
	}
}
