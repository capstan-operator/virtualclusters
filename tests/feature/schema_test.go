package feature_test

import (
	"testing"

	v1 "github.com/capstan-operator/virtualclusters/api/v1"
	"github.com/capstan-operator/virtualclusters/tests"
	"github.com/capstan-operator/virtualclusters/tests/factory"
)

func aVirtualCluster(modify ...func(*v1.VirtualCluster)) *v1.VirtualCluster {
	return factory.VirtualCluster(append([]func(*v1.VirtualCluster){factory.InTheTestNamespace()}, modify...)...)
}

func TestTheSchemaRejectsAHostnameThatIsNotAnRFC1123Name(t *testing.T) {
	cluster := tests.New(t)

	for _, hostname := range []string{"Alice.k8s.acme.com", "alice_one.k8s.acme.com", "-alice.k8s.acme.com", "alice..acme.com", "alice.k8s.acme.com."} {
		cluster.AssertCreateRejected(aVirtualCluster(factory.Serving(hostname)), "hostname")
	}
}

func TestTheSchemaAcceptsAHostnameWithAnyNumberOfLabels(t *testing.T) {
	cluster := tests.New(t)

	cluster.Create(aVirtualCluster(factory.Serving("alice.k8s.acme.com")))
	cluster.Create(aVirtualCluster(func(o *v1.VirtualCluster) { o.Name = "bob"; o.Spec.Hostname = "bob.example.org" }))
}

func TestTheSchemaRejectsAVersionThatIsNotAK3sSemver(t *testing.T) {
	cluster := tests.New(t)

	for _, version := range []string{"v1.30", "1.30.2-k3s1", "v1.30.2+build", "v1.30.2", "v1.30.2-rc1"} {
		cluster.AssertCreateRejected(aVirtualCluster(factory.Versioned(version)), "version")
	}
}

func TestTheSchemaAcceptsAK3sVersion(t *testing.T) {
	cluster := tests.New(t)

	cluster.Create(aVirtualCluster(factory.Versioned("v1.30.2-k3s1")))
}

func TestTheSchemaRejectsAChangeOfHostname(t *testing.T) {
	cluster := tests.New(t)
	cluster.Create(aVirtualCluster())

	cluster.AssertUpdateRejected[v1.VirtualCluster]("alice", "immutable", func(o *v1.VirtualCluster) { o.Spec.Hostname = "bob.k8s.acme.com" })
}

func TestTheSchemaRejectsAChangeOfMode(t *testing.T) {
	cluster := tests.New(t)
	cluster.Create(aVirtualCluster())

	cluster.AssertUpdateRejected[v1.VirtualCluster]("alice", "immutable", func(o *v1.VirtualCluster) { o.Spec.Mode = v1.Virtual })
}

func TestTheSchemaRejectsAChangeOfStorageClass(t *testing.T) {
	cluster := tests.New(t)
	cluster.Create(aVirtualCluster(factory.WithStorage("fast", "5Gi")))

	cluster.AssertUpdateRejected[v1.VirtualCluster]("alice", "storage.class is immutable", func(o *v1.VirtualCluster) { o.Spec.Storage.Class = "slow" })
}

func TestTheSchemaRejectsAStorageClassAddedAfterCreation(t *testing.T) {
	cluster := tests.New(t)
	cluster.Create(aVirtualCluster())

	cluster.AssertUpdateRejected[v1.VirtualCluster]("alice", "storage.class is immutable", func(o *v1.VirtualCluster) { o.Spec.Storage.Class = "slow" })
}

func TestTheSchemaTakesOnlyOneTwoThreeOrFiveNodes(t *testing.T) {
	cluster := tests.New(t)

	cluster.AssertCreateRejected(aVirtualCluster(factory.WithMode(v1.Virtual), factory.WithNodes(4)), "nodes")
	cluster.AssertCreateRejected(aVirtualCluster(factory.WithMode(v1.Virtual), factory.WithNodes(7)), "nodes")
}

func TestTheSchemaRejectsTwoNodesInSharedMode(t *testing.T) {
	cluster := tests.New(t)

	cluster.AssertCreateRejected(aVirtualCluster(factory.WithMode(v1.Shared), factory.WithNodes(2)), "shared mode takes 1 or 3 nodes")
	cluster.AssertCreateRejected(aVirtualCluster(factory.WithMode(v1.Shared), factory.WithNodes(5)), "shared mode takes 1 or 3 nodes")
}

func TestTheSchemaAcceptsThreeNodesInSharedModeAndTwoInVirtualMode(t *testing.T) {
	cluster := tests.New(t)

	cluster.Create(aVirtualCluster(factory.WithMode(v1.Shared), factory.WithNodes(3)))
	cluster.Create(aVirtualCluster(func(o *v1.VirtualCluster) { o.Name = "bob"; o.Spec.Mode = v1.Virtual; o.Spec.Nodes = 2 }))
}

func TestTheSchemaRejectsAnExposeWithBothIngressAndGateway(t *testing.T) {
	cluster := tests.New(t)
	both := func(o *v1.VirtualCluster) {
		o.Spec.Expose.Gateway = &v1.GatewayExpose{Name: "traefik", Namespace: "traefik", SectionName: "passthrough"}
	}

	cluster.AssertCreateRejected(aVirtualCluster(both), "set exactly one of ingress and gateway")
}

func TestTheSchemaRejectsTwoNodesInSharedModeInAProfile(t *testing.T) {
	cluster := tests.New(t)

	cluster.AssertCreateRejected(factory.Profile(func(p *v1.VirtualClusterProfile) { p.Spec.Mode = v1.Shared; p.Spec.Nodes = 2 }), "shared mode takes 1 or 3 nodes")
}

func TestTheSchemaAcceptsTwoNodesInVirtualModeInAProfile(t *testing.T) {
	cluster := tests.New(t)

	cluster.Create(factory.Profile(func(p *v1.VirtualClusterProfile) { p.Spec.Mode = v1.Virtual; p.Spec.Nodes = 2 }))
}
