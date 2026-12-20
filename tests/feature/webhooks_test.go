package feature_test

import (
	"testing"

	storagev1 "k8s.io/api/storage/v1"
	"k8s.io/apimachinery/pkg/api/resource"

	v1 "github.com/capstan-operator/virtualclusters/api/v1"
	"github.com/capstan-operator/virtualclusters/tests"
	"github.com/capstan-operator/virtualclusters/tests/factory"
)

func expandableDefaultClass() *storagev1.StorageClass {
	return &storagev1.StorageClass{
		Name: "standard", Annotations: map[string]string{"storageclass.kubernetes.io/is-default-class": "true"},
		Provisioner:          "example.com/provisioner",
		AllowVolumeExpansion: new(true),
	}
}

func TestATenantThatNamesTheProfileOnlyWritesItsHostname(t *testing.T) {
	cluster := tests.New(t)
	cluster.Create(factory.Profile())

	cluster.Create(aVirtualCluster(factory.Empty(), factory.Serving("alice.k8s.acme.com"), factory.Annotated(v1.ProfileAnnotation, "platform")))

	cluster.AssertThat[v1.VirtualCluster]("alice", "the values of the profile", func(o *v1.VirtualCluster) bool {
		return o.Spec.Mode == v1.Virtual && o.Spec.Nodes == 3 && o.Spec.Version == "v1.31.4-k3s1" &&
			o.Spec.Storage.Class == "fast" && o.Spec.Storage.Size.Cmp(resource.MustParse("10Gi")) == 0 &&
			o.Spec.Expose.Ingress != nil && o.Spec.Expose.Ingress.ClassName == "haproxy"
	})
}

func TestAProfileObjectThatDoesNotExistRefusesTheVirtualCluster(t *testing.T) {
	cluster := tests.New(t)

	cluster.AssertCreateRejected(aVirtualCluster(factory.Annotated(v1.ProfileAnnotation, "gone")), "VirtualClusterProfile gone not found")
}

func TestAVirtualClusterWithoutAProfileMustSetEveryFieldButTheStorageClass(t *testing.T) {
	cluster := tests.New(t)

	cluster.AssertCreateRejected(aVirtualCluster(factory.Empty(), factory.Serving("alice.k8s.acme.com")), "version")
	cluster.Create(aVirtualCluster())
}

func TestAnExposeWithoutIngressAnnotationsOrGatewaySectionNameIsAccepted(t *testing.T) {
	cluster := tests.New(t)

	cluster.Create(aVirtualCluster(factory.ExposedThroughIngress("cilium", nil)))
	cluster.Create(aVirtualCluster(func(o *v1.VirtualCluster) { o.Name = "bob" }, factory.ExposedThroughGateway(v1.GatewayExpose{Name: "traefik", Namespace: "traefik"})))
}

func TestARemovedRequiredFieldIsRefusedOnUpdate(t *testing.T) {
	cluster := tests.New(t)
	cluster.Create(aVirtualCluster())

	cluster.AssertUpdateRejected[v1.VirtualCluster]("alice", "version", func(o *v1.VirtualCluster) { o.Spec.Version = "" })
}

func TestAChangeOfTheProfileNeverReachesAnExistingVirtualCluster(t *testing.T) {
	cluster := tests.New(t)
	cluster.Create(factory.Profile())
	cluster.Create(aVirtualCluster(factory.Empty(), factory.Serving("alice.k8s.acme.com"), factory.Annotated(v1.ProfileAnnotation, "platform")))

	cluster.Update[v1.VirtualClusterProfile]("platform", func(d *v1.VirtualClusterProfile) { d.Spec.Version = "v1.33.0-k3s1" })

	cluster.AssertThat[v1.VirtualCluster]("alice", "the version it was created with", func(o *v1.VirtualCluster) bool {
		return o.Spec.Version == "v1.31.4-k3s1"
	})
}

func TestAStorageSizeThatShrinksIsRefused(t *testing.T) {
	cluster := tests.New(t)
	cluster.Create(expandableDefaultClass())
	cluster.Create(aVirtualCluster(factory.WithStorage("", "10Gi")))

	cluster.AssertUpdateRejected[v1.VirtualCluster]("alice", "cannot shrink from 10Gi to 5Gi", func(o *v1.VirtualCluster) {
		o.Spec.Storage.Size = resource.MustParse("5Gi")
	})
}

func TestAStorageSizeThatGrowsIsRefusedWhenTheDefaultClassCannotExpand(t *testing.T) {
	cluster := tests.New(t)
	class := expandableDefaultClass()
	class.AllowVolumeExpansion = new(false)
	cluster.Create(class)
	cluster.Create(aVirtualCluster(factory.WithStorage("", "5Gi")))

	cluster.AssertUpdateRejected[v1.VirtualCluster]("alice", "StorageClass standard does not allow volume expansion", func(o *v1.VirtualCluster) {
		o.Spec.Storage.Size = resource.MustParse("10Gi")
	})
}

func TestAStorageSizeThatGrowsIsAcceptedWhenTheDefaultClassCanExpand(t *testing.T) {
	cluster := tests.New(t)
	cluster.Create(expandableDefaultClass())
	cluster.Create(aVirtualCluster(factory.WithStorage("", "5Gi")))

	cluster.Update[v1.VirtualCluster]("alice", func(o *v1.VirtualCluster) { o.Spec.Storage.Size = resource.MustParse("10Gi") })
}

func TestOfTwoVirtualClustersWithTheSameHostnameTheNewerIsBlocked(t *testing.T) {
	cluster := tests.New(t)
	cluster.Create(aVirtualCluster())

	cluster.AssertThat[v1.VirtualCluster]("alice", "a phase from k3k, not Blocked", func(o *v1.VirtualCluster) bool { return o.Status.Phase != "" && o.Status.Phase != v1.Blocked })
	cluster.Create(aVirtualCluster(func(o *v1.VirtualCluster) { o.Name = "bob" }))

	cluster.AssertThat[v1.VirtualCluster]("bob", "the Blocked phase", func(o *v1.VirtualCluster) bool { return o.Status.Phase == v1.Blocked })
	cluster.AssertThat[v1.VirtualCluster]("alice", "no Blocked phase", func(o *v1.VirtualCluster) bool { return o.Status.Phase != v1.Blocked })
}
