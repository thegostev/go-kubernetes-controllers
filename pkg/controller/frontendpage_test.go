package controller

import (
	"testing"

	"github.com/thegostev/go-kubernetes-controllers/api/v1alpha1"
)

func TestStatusOnlyChangesWhenNeeded(t *testing.T) {
	page := &v1alpha1.FrontendPage{}
	page.Generation = 1
	page.Spec.Components = []v1alpha1.Component{{Name: "chart"}}
	if !updateStatus(page) || page.Status.ComponentCount != 1 || page.Status.ObservedGeneration != 1 || page.Status.LastUpdated == nil {
		t.Fatalf("missing status %+v", page.Status)
	}
	before := page.Status
	if updateStatus(page) || before != page.Status {
		t.Fatal("an unchanged page would cause another status write")
	}
	page.Generation++
	page.Spec.Title = "A new title"
	if !updateStatus(page) || page.Status.ObservedGeneration != 2 {
		t.Fatal("missed a spec change with the same component count")
	}
}
