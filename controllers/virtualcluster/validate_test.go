package virtualcluster_test

import (
	"strings"
	"testing"

	corev1 "k8s.io/api/core/v1"
	storagev1 "k8s.io/api/storage/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/capstan-operator/capstan"

	v1 "github.com/capstan-operator/virtualclusters/api/v1"
	"github.com/capstan-operator/virtualclusters/controllers/virtualcluster"
	"github.com/capstan-operator/virtualclusters/tests/factory"
)

func storageClass(name string, expandable bool, isDefault bool) *storagev1.StorageClass {
	class := &storagev1.StorageClass{Name: name, AllowVolumeExpansion: new(expandable)}
	if isDefault {
		class.Annotations = map[string]string{"storageclass.kubernetes.io/is-default-class": "true"}
	}

	return class
}

func assertRefused(t *testing.T, err error, want ...string) {
	t.Helper()

	if err == nil {
		t.Fatalf("accepted, want a refusal with %v", want)
	}
	for _, text := range want {
		if !strings.Contains(err.Error(), text) {
			t.Errorf("error = %q, want it to contain %q", err, text)
		}
	}
}

func TestAProfileAnnotationNamingAMissingObjectIsRefused(t *testing.T) {
	subject := factory.VirtualCluster(factory.Annotated(v1.ProfileAnnotation, "gone"))

	err := virtualcluster.RequireProfile(operator.NewRequest(subject), subject, nil)

	assertRefused(t, err, "VirtualClusterProfile gone not found")
}

func TestAProfileAnnotationNamingAnExistingObjectIsAccepted(t *testing.T) {
	subject := factory.VirtualCluster(factory.Annotated(v1.ProfileAnnotation, "platform"))

	err := virtualcluster.RequireProfile(operator.NewRequest(subject).Reading(factory.Profile()), subject, nil)

	if err != nil {
		t.Errorf("RequireProfile = %v, want nil", err)
	}
}

func TestAVirtualClusterWithoutAnnotationNeedsNoProfileObject(t *testing.T) {
	subject := factory.VirtualCluster()

	if err := virtualcluster.RequireProfile(operator.NewRequest(subject), subject, nil); err != nil {
		t.Errorf("RequireProfile = %v, want nil", err)
	}
}

func TestAnEmptySpecIsRefusedWithEveryMissingFieldNamedButNotTheStorageClass(t *testing.T) {
	subject := factory.VirtualCluster(factory.Empty())

	err := virtualcluster.RequireFields(operator.NewRequest(subject), subject, nil)

	assertRefused(t, err, "hostname", "version", "mode", "nodes", "storage.size", "expose")
	if strings.Contains(err.Error(), "storage.class") {
		t.Errorf("error = %q, want storage.class left out", err)
	}
}

func TestAGatewayWithOnlyANameIsRefusedWithTheNamespaceNamed(t *testing.T) {
	subject := factory.VirtualCluster(factory.ExposedThroughGateway(v1.GatewayExpose{Name: "traefik"}))

	err := virtualcluster.RequireFields(operator.NewRequest(subject), subject, nil)

	assertRefused(t, err, "expose.gateway.namespace")
	if strings.Contains(err.Error(), "sectionName") {
		t.Errorf("error = %q, want sectionName left out", err)
	}
}

func TestAGatewayWithoutASectionNameIsAccepted(t *testing.T) {
	subject := factory.VirtualCluster(factory.ExposedThroughGateway(v1.GatewayExpose{Name: "traefik", Namespace: "traefik"}))

	if err := virtualcluster.RequireFields(operator.NewRequest(subject), subject, nil); err != nil {
		t.Errorf("RequireFields = %v, want nil", err)
	}
}

func TestAnIngressWithoutAnnotationsIsAcceptedButNotWithoutAClass(t *testing.T) {
	withClass := factory.VirtualCluster(factory.ExposedThroughIngress("cilium", nil))
	withoutClass := factory.VirtualCluster(factory.ExposedThroughIngress("", map[string]string{"a": "b"}))

	if err := virtualcluster.RequireFields(operator.NewRequest(withClass), withClass, nil); err != nil {
		t.Errorf("RequireFields = %v, want nil", err)
	}
	assertRefused(t, virtualcluster.RequireFields(operator.NewRequest(withoutClass), withoutClass, nil), "expose.ingress.className")
}

func TestAFullSpecWithoutAStorageClassIsAccepted(t *testing.T) {
	subject := factory.VirtualCluster()

	if err := virtualcluster.RequireFields(operator.NewRequest(subject), subject, nil); err != nil {
		t.Errorf("RequireFields = %v, want nil", err)
	}
}

func limit(t *testing.T, old, subject *v1.VirtualCluster, classes ...*storagev1.StorageClass) error {
	t.Helper()

	request := operator.NewRequest(subject)
	var objects []client.Object
	for _, class := range classes {
		objects = append(objects, class)
	}
	request = request.Reading(objects...)

	return virtualcluster.LimitStorageGrowth(request, subject, old)
}

func TestASmallerStorageSizeIsRefused(t *testing.T) {
	old := factory.VirtualCluster(factory.WithStorage("fast", "10Gi"))
	subject := factory.VirtualCluster(factory.WithStorage("fast", "5Gi"))

	err := limit(t, old, subject, storageClass("fast", true, false))

	assertRefused(t, err, "cannot shrink from 10Gi to 5Gi")
}

func TestALargerSizeIsRefusedWhenTheNamedClassDoesNotAllowExpansion(t *testing.T) {
	old := factory.VirtualCluster(factory.WithStorage("fast", "5Gi"))
	subject := factory.VirtualCluster(factory.WithStorage("fast", "10Gi"))

	err := limit(t, old, subject, storageClass("fast", false, false))

	assertRefused(t, err, "StorageClass fast does not allow volume expansion")
}

func TestALargerSizeIsAcceptedWhenTheNamedClassAllowsExpansion(t *testing.T) {
	old := factory.VirtualCluster(factory.WithStorage("fast", "5Gi"))
	subject := factory.VirtualCluster(factory.WithStorage("fast", "10Gi"))

	if err := limit(t, old, subject, storageClass("fast", true, false)); err != nil {
		t.Errorf("LimitStorageGrowth = %v, want nil", err)
	}
}

func TestAnEmptyClassUsesTheDefaultStorageClassToDecideGrowth(t *testing.T) {
	old := factory.VirtualCluster(factory.WithStorage("", "5Gi"))
	subject := factory.VirtualCluster(factory.WithStorage("", "10Gi"))

	refused := limit(t, old, subject, storageClass("standard", false, true), storageClass("fast", true, false))
	allowed := limit(t, old, subject, storageClass("standard", true, true), storageClass("fast", false, false))

	assertRefused(t, refused, "StorageClass standard does not allow volume expansion")
	if allowed != nil {
		t.Errorf("LimitStorageGrowth = %v, want nil", allowed)
	}
}

func TestAGrowthWithoutAnyDefaultStorageClassIsRefused(t *testing.T) {
	old := factory.VirtualCluster(factory.WithStorage("", "5Gi"))
	subject := factory.VirtualCluster(factory.WithStorage("", "10Gi"))

	err := limit(t, old, subject, storageClass("fast", true, false))

	assertRefused(t, err, "no default StorageClass")
}

func TestAnUnchangedSizeNeedsNoStorageClass(t *testing.T) {
	old := factory.VirtualCluster()
	subject := factory.VirtualCluster()

	if err := limit(t, old, subject); err != nil {
		t.Errorf("LimitStorageGrowth = %v, want nil", err)
	}
}

func TestGrowthUsesTheClassOfTheBoundClaimWhenTheDefaultMovedToANonExpandableClass(t *testing.T) {
	old := factory.VirtualCluster(factory.WithStorage("", "5Gi"))
	subject := factory.VirtualCluster(factory.WithStorage("", "10Gi"))
	claim := boundClaim("standard")

	request := operator.NewRequest(subject).Reading(claim, storageClass("standard", true, false), storageClass("new", false, true))

	if err := virtualcluster.LimitStorageGrowth(request, subject, old); err != nil {
		t.Errorf("LimitStorageGrowth = %v, want nil because the claim was bound to the expandable class", err)
	}
}

func TestGrowthUsesTheClassOfTheBoundClaimWhenTheDefaultMovedToAnExpandableClass(t *testing.T) {
	old := factory.VirtualCluster(factory.WithStorage("", "5Gi"))
	subject := factory.VirtualCluster(factory.WithStorage("", "10Gi"))
	claim := boundClaim("standard")

	request := operator.NewRequest(subject).Reading(claim, storageClass("standard", false, false), storageClass("new", true, true))

	assertRefused(t, virtualcluster.LimitStorageGrowth(request, subject, old), "StorageClass standard does not allow volume expansion")
}

func boundClaim(class string) *corev1.PersistentVolumeClaim {
	return &corev1.PersistentVolumeClaim{
		Name: "varlibrancherk3s-k3k-alice-server-0", Namespace: "tenants",
		Spec: corev1.PersistentVolumeClaimSpec{StorageClassName: &class},
	}
}
