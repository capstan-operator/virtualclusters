package feature_test

import (
	"testing"

	v1 "github.com/capstan-operator/virtualclusters/api/v1"
	"github.com/capstan-operator/virtualclusters/tests"
	"github.com/capstan-operator/virtualclusters/tests/factory"
)

func TestTheSchemaRejectsAHostnameOutsideTheDomain(t *testing.T) {
	cluster := tests.New(t)

	cluster.AssertCreateRejected(factory.VirtualCluster(factory.InTheTestNamespace(), factory.Serving("alice.example.com")), "hostname")
}

func TestTheSchemaRejectsAHostnameWithTwoLabels(t *testing.T) {
	cluster := tests.New(t)

	cluster.AssertCreateRejected(factory.VirtualCluster(factory.InTheTestNamespace(), factory.Serving("kubernetes.default."+v1.Domain)), "hostname")
}

func TestTheSchemaRejectsAChangeOfHostname(t *testing.T) {
	cluster := tests.New(t)
	cluster.Create(factory.VirtualCluster(factory.InTheTestNamespace()))

	cluster.AssertUpdateRejected[v1.VirtualCluster]("alice", "immutable", func(o *v1.VirtualCluster) {
		o.Spec.Hostname = "bob." + v1.Domain
	})
}

func TestTheSchemaRejectsGatewayExposureWithoutAGatewayName(t *testing.T) {
	cluster := tests.New(t)

	cluster.AssertCreateRejected(factory.Settings(factory.ExposedThroughGateway(v1.GatewaySettings{Namespace: "traefik"})), "gateway.name is required")
}

func TestTheSchemaAcceptsGatewayExposureWithAGatewayName(t *testing.T) {
	cluster := tests.New(t)

	cluster.Create(factory.Settings(factory.ExposedThroughGateway(v1.GatewaySettings{Name: "traefik", Namespace: "traefik"})))
}

func TestTheSchemaDefaultsTheIngressAnnotationsToNginxPassthrough(t *testing.T) {
	cluster := tests.New(t)
	cluster.Create(factory.Settings(factory.ExposedThroughIngress("nginx", nil)))

	got := cluster.Get[v1.VirtualClusterSettings]("cluster").Spec.Ingress.Annotations

	if got["nginx.ingress.kubernetes.io/ssl-passthrough"] != "true" {
		t.Errorf("annotations = %v, want the nginx ssl-passthrough annotation", got)
	}
}
