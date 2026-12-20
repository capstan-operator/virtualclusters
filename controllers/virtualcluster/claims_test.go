package virtualcluster_test

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"

	"github.com/capstan-operator/capstan/operatortest"

	"github.com/capstan-operator/virtualclusters/api/k3k"
	v1 "github.com/capstan-operator/virtualclusters/api/v1"
	"github.com/capstan-operator/virtualclusters/controllers/virtualcluster"
	"github.com/capstan-operator/virtualclusters/tests/factory"
)

func serverClaim(ordinal string, requested, capacity string) *corev1.PersistentVolumeClaim {
	claim := &corev1.PersistentVolumeClaim{
		Name:      "varlibrancherk3s-k3k-alice-server-" + ordinal,
		Namespace: "tenants",
		Spec: corev1.PersistentVolumeClaimSpec{
			Resources: corev1.VolumeResourceRequirements{Requests: corev1.ResourceList{corev1.ResourceStorage: resource.MustParse(requested)}},
		},
	}
	if capacity != "" {
		claim.Status.Capacity = corev1.ResourceList{corev1.ResourceStorage: resource.MustParse(capacity)}
	}

	return claim
}

func readyCluster() *k3k.Cluster {
	return factory.K3kCluster(factory.Named("tenants", "alice"), factory.InPhase("Ready"))
}

func TestAServerClaimBelowTheStorageSizeIsPatchedToTheSize(t *testing.T) {
	subject := factory.VirtualCluster(factory.WithStorage("", "10Gi"))

	outcome := reconcile(t, subject, operatortest.WithOwned(readyCluster()), operatortest.WithObjects(serverClaim("0", "5Gi", "5Gi")))

	got := payload(t, outcome.Patched[corev1.PersistentVolumeClaim]("varlibrancherk3s-k3k-alice-server-0"))
	if size := lookup(t, got, "spec.resources.requests.storage"); size != "10Gi" {
		t.Errorf("spec.resources.requests.storage = %v, want 10Gi", size)
	}
}

func TestAServerClaimAtTheStorageSizeIsNotPatched(t *testing.T) {
	subject := factory.VirtualCluster(factory.WithStorage("", "5Gi"))

	outcome := reconcile(t, subject, operatortest.WithOwned(readyCluster()), operatortest.WithObjects(serverClaim("0", "5Gi", "5Gi")))

	if got := len(outcome.Result.Patched()); got != 0 {
		t.Errorf("patched %d objects, want none", got)
	}
	outcome.AssertReady(virtualcluster.ReasonClusterReady)
}

func TestOnlyTheServerClaimsBelowTheSizeArePatchedWhenAServerIsAdded(t *testing.T) {
	subject := factory.VirtualCluster(factory.WithMode(v1.Virtual), factory.WithNodes(3), factory.WithStorage("", "10Gi"))
	claims := []*corev1.PersistentVolumeClaim{serverClaim("0", "10Gi", "10Gi"), serverClaim("1", "10Gi", "10Gi"), serverClaim("2", "5Gi", "5Gi")}

	outcome := reconcile(t, subject, operatortest.WithOwned(readyCluster()), operatortest.WithObjects(claims[0], claims[1], claims[2]))

	if got := len(outcome.Result.Patched()); got != 1 {
		t.Fatalf("patched %d objects, want 1", got)
	}
	outcome.Patched[corev1.PersistentVolumeClaim]("varlibrancherk3s-k3k-alice-server-2")
}

func TestAClaimNotYetCreatedIsLeftAlone(t *testing.T) {
	outcome := reconcile(t, factory.VirtualCluster(factory.WithMode(v1.Virtual), factory.WithNodes(3)), operatortest.WithOwned(readyCluster()))

	if got := len(outcome.Result.Patched()); got != 0 {
		t.Errorf("patched %d objects, want none", got)
	}
}

func TestAClaimWhoseCapacityIsBelowTheSizeMakesTheClusterResizing(t *testing.T) {
	subject := factory.VirtualCluster(factory.WithStorage("", "10Gi"))

	outcome := reconcile(t, subject, operatortest.WithOwned(readyCluster()), operatortest.WithObjects(serverClaim("0", "10Gi", "5Gi")))

	outcome.AssertNotReady("Resizing")
	if subject.Status.Phase != v1.Resizing {
		t.Errorf("phase = %q, want Resizing", subject.Status.Phase)
	}
}

func TestOnceTheCapacityReachesTheSizeTheClusterIsReadyAgain(t *testing.T) {
	subject := factory.VirtualCluster(factory.WithStorage("", "10Gi"))

	outcome := reconcile(t, subject, operatortest.WithOwned(readyCluster()), operatortest.WithObjects(serverClaim("0", "10Gi", "10Gi")))

	outcome.AssertReady(virtualcluster.ReasonClusterReady)
	if subject.Status.Phase != v1.Ready {
		t.Errorf("phase = %q, want Ready", subject.Status.Phase)
	}
}
