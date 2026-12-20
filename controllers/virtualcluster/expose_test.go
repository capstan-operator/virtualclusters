package virtualcluster_test

import (
	"testing"

	"github.com/capstan-operator/capstan/operatortest"

	"github.com/capstan-operator/virtualclusters/api/gateway"
	"github.com/capstan-operator/virtualclusters/api/k3k"
	v1 "github.com/capstan-operator/virtualclusters/api/v1"
	"github.com/capstan-operator/virtualclusters/controllers/virtualcluster"
	"github.com/capstan-operator/virtualclusters/tests/factory"
)

var traefik = v1.GatewaySettings{Name: "traefik", Namespace: "traefik", SectionName: "passthrough"}

func reconcileWith(t *testing.T, settings *v1.VirtualClusterSettings, opts ...operatortest.Option) *operatortest.Outcome {
	t.Helper()

	return operatortest.Reconcile(t, virtualcluster.Reconcile, factory.VirtualCluster(), append([]operatortest.Option{operatortest.WithObjects(settings)}, opts...)...)
}

func TestIngressModeSetsTheClassAndAnnotationsFromSettingsAndAppliesNoTLSRoute(t *testing.T) {
	settings := factory.Settings(factory.ExposedThroughIngress("haproxy", map[string]string{"haproxy.org/ssl-passthrough": "true"}))

	outcome := reconcileWith(t, settings)

	sent := payload(t, outcome.Applied[k3k.Cluster]("alice"))
	if got := at(t, sent, "spec", "expose", "ingress", "ingressClassName"); got != "haproxy" {
		t.Errorf("spec.expose.ingress.ingressClassName = %v, want haproxy", got)
	}
	if got := at(t, sent, "spec", "expose", "ingress", "annotations", "haproxy.org/ssl-passthrough"); got != "true" {
		t.Errorf("the ssl-passthrough annotation = %v, want true", got)
	}
	if got := len(outcome.Result.Applied()); got != 1 {
		t.Errorf("applied %d objects, want only the k3k Cluster", got)
	}
}

func TestGatewayModeLeavesExposeUnsetAndAppliesATLSRouteToTheServerService(t *testing.T) {
	outcome := reconcileWith(t, factory.Settings(factory.ExposedThroughGateway(traefik)))

	sent := payload(t, outcome.Applied[k3k.Cluster]("alice"))
	if _, ok := at(t, sent, "spec").(map[string]any)["expose"]; ok {
		t.Errorf("spec.expose is set, want it unset: %v", sent["spec"])
	}
	route := payload(t, outcome.Applied[gateway.TLSRoute]("alice"))
	want := map[string]any{
		"spec.parentRefs.0.name":          "traefik",
		"spec.parentRefs.0.namespace":     "traefik",
		"spec.parentRefs.0.sectionName":   "passthrough",
		"spec.hostnames.0":                "alice." + v1.Domain,
		"spec.rules.0.backendRefs.0.name": "k3k-alice-service",
		"spec.rules.0.backendRefs.0.port": float64(443),
	}
	for path, value := range want {
		if got := lookup(t, route, path); got != value {
			t.Errorf("%s = %v, want %v", path, got, value)
		}
	}
}

func TestGatewayModeLabelsTheTLSRouteLikeTheK3kCluster(t *testing.T) {
	outcome := reconcileWith(t, factory.Settings(factory.ExposedThroughGateway(traefik)))

	route := payload(t, outcome.Applied[gateway.TLSRoute]("alice"))
	if got := at(t, route, "metadata", "labels", "virtualclusters.capstan-operator.github.io/virtual-cluster"); got != "alice" {
		t.Errorf("the virtual-cluster label = %v, want alice", got)
	}
}

func TestSwitchingFromGatewayToIngressPrunesTheTLSRoute(t *testing.T) {
	existing := reconcileWith(t, factory.Settings(factory.ExposedThroughGateway(traefik))).Applied[gateway.TLSRoute]("alice")
	serving := factory.K3kCluster(factory.Named("tenants", "alice"), factory.InPhase("Ready"))

	outcome := reconcileWith(t, factory.Settings(), operatortest.WithOwned(existing, serving))

	if pruned := outcome.Pruned[gateway.TLSRoute](); len(pruned) != 1 || pruned[0] != "tenants/alice" {
		t.Errorf("pruned TLSRoutes %v, want [tenants/alice]", pruned)
	}
	sent := payload(t, outcome.Applied[k3k.Cluster]("alice"))
	if got := at(t, sent, "spec", "expose", "ingress", "ingressClassName"); got != "nginx" {
		t.Errorf("spec.expose.ingress.ingressClassName = %v, want nginx", got)
	}
}

func TestSwitchingFromIngressToGatewayAppliesTheTLSRouteAndDropsTheIngressExpose(t *testing.T) {
	serving := factory.K3kCluster(factory.Named("tenants", "alice"), factory.InPhase("Ready"))

	outcome := reconcileWith(t, factory.Settings(factory.ExposedThroughGateway(traefik)), operatortest.WithOwned(serving))

	outcome.Applied[gateway.TLSRoute]("alice")
	if pruned := outcome.Pruned[k3k.Cluster](); len(pruned) != 0 {
		t.Errorf("pruned %v, want nothing", pruned)
	}
	sent := payload(t, outcome.Applied[k3k.Cluster]("alice"))
	if _, ok := at(t, sent, "spec").(map[string]any)["expose"]; ok {
		t.Errorf("spec.expose is set, want it unset: %v", sent["spec"])
	}
}

func TestWithoutSettingsTheVirtualClusterIsNotReady(t *testing.T) {
	outcome := operatortest.Reconcile(t, virtualcluster.Reconcile, factory.VirtualCluster())

	outcome.AssertNotReady("VirtualClusterSettingsMissing")
	if len(outcome.Result.Applied()) != 0 {
		t.Errorf("applied %d objects, want none", len(outcome.Result.Applied()))
	}
}
