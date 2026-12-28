package cmd

import (
	"bytes"
	"strings"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestDisplayDeployments(t *testing.T) {
	zero := int32(0)
	list := &appsv1.DeploymentList{Items: []appsv1.Deployment{
		{ObjectMeta: metav1.ObjectMeta{Name: "web", Namespace: "demo"}, Status: appsv1.DeploymentStatus{ReadyReplicas: 1}},
		{ObjectMeta: metav1.ObjectMeta{Name: "worker", Namespace: "demo"}, Spec: appsv1.DeploymentSpec{Replicas: &zero}},
	}}
	var out bytes.Buffer
	if err := displayDeployments(&out, list); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(strings.Fields(out.String()), " "); got != "NAMESPACE NAME READY demo web 1/1 demo worker 0/0" {
		t.Fatalf("unexpected output %q", got)
	}
	out.Reset()
	if err := displayDeployments(&out, &appsv1.DeploymentList{}); err != nil || !strings.Contains(out.String(), "No deployments") {
		t.Fatalf("empty list %q, err %v", out.String(), err)
	}
}
