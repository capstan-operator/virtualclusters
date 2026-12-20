package virtualcluster_test

import (
	"testing"

	"k8s.io/apimachinery/pkg/api/resource"

	"github.com/capstan-operator/capstan"

	v1 "github.com/capstan-operator/virtualclusters/api/v1"
	"github.com/capstan-operator/virtualclusters/controllers/virtualcluster"
	"github.com/capstan-operator/virtualclusters/tests/factory"
)

func applied(subject *v1.VirtualCluster, profile ...*v1.VirtualClusterProfile) *v1.VirtualCluster {
	request := operator.NewRequest(subject)
	for _, d := range profile {
		request = request.Reading(d)
	}
	virtualcluster.ApplyProfile(request, subject)

	return subject
}

func TestAProfileFillEveryEmptyFieldOfAnAnnotatedVirtualCluster(t *testing.T) {
	subject := factory.VirtualCluster(factory.Empty(), factory.Serving("alice.k8s.acme.com"), factory.Annotated(v1.ProfileAnnotation, "platform"))

	got := applied(subject, factory.Profile()).Spec

	if got.Hostname != "alice.k8s.acme.com" || got.Version != "v1.31.4-k3s1" || got.Mode != v1.Virtual || got.Nodes != 3 {
		t.Errorf("spec = %+v, want the profile for version, mode and nodes and the hostname kept", got)
	}
	if got.Storage.Class != "fast" || got.Storage.Size.Cmp(resource.MustParse("10Gi")) != 0 {
		t.Errorf("storage = %+v, want fast and 10Gi", got.Storage)
	}
	if got.Expose.Ingress == nil || got.Expose.Ingress.ClassName != "haproxy" || got.Expose.Gateway != nil {
		t.Errorf("expose = %+v, want the haproxy ingress", got.Expose)
	}
}

func TestAProfileNeverOverwriteAFieldTheTenantSet(t *testing.T) {
	subject := factory.VirtualCluster(
		factory.Annotated(v1.ProfileAnnotation, "platform"),
		factory.WithMode(v1.Shared),
		factory.WithNodes(1),
		factory.WithStorage("", "2Gi"),
	)

	got := applied(subject, factory.Profile()).Spec

	if got.Version != "v1.32.1-k3s1" || got.Mode != v1.Shared || got.Nodes != 1 {
		t.Errorf("spec = %+v, want the tenant values kept", got)
	}
	if got.Storage.Size.Cmp(resource.MustParse("2Gi")) != 0 {
		t.Errorf("storage.size = %s, want 2Gi", got.Storage.Size.String())
	}
	if got.Storage.Class != "fast" {
		t.Errorf("storage.class = %q, want the empty class filled with fast", got.Storage.Class)
	}
	if got.Expose.Ingress.ClassName != "nginx" {
		t.Errorf("expose.ingress.className = %q, want nginx kept", got.Expose.Ingress.ClassName)
	}
}

func TestAProfileIngressNeverJoinsAGatewayTheTenantChose(t *testing.T) {
	subject := factory.VirtualCluster(factory.Annotated(v1.ProfileAnnotation, "platform"), factory.ExposedThroughGateway(v1.GatewayExpose{Name: "traefik"}))
	profile := factory.Profile(func(d *v1.VirtualClusterProfile) {
		d.Spec.Expose.Gateway = &v1.GatewayExpose{Name: "other", Namespace: "gateway-system", SectionName: "passthrough"}
	})

	got := applied(subject, profile).Spec.Expose

	if got.Ingress != nil {
		t.Errorf("expose.ingress = %+v, want none", got.Ingress)
	}
	if got.Gateway.Name != "traefik" || got.Gateway.Namespace != "gateway-system" || got.Gateway.SectionName != "passthrough" {
		t.Errorf("expose.gateway = %+v, want name traefik and the empty fields filled", got.Gateway)
	}
}

func TestWithoutTheAnnotationNothingIsApplied(t *testing.T) {
	subject := factory.VirtualCluster(factory.Empty())

	got := applied(subject, factory.Profile()).Spec

	if got.Version != "" || got.Nodes != 0 || got.Mode != "" {
		t.Errorf("spec = %+v, want it left empty", got)
	}
}

func TestAnAnnotationNamingNoObjectChangesNothing(t *testing.T) {
	subject := factory.VirtualCluster(factory.Empty(), factory.Annotated(v1.ProfileAnnotation, "missing"))

	got := applied(subject, factory.Profile()).Spec

	if got.Version != "" {
		t.Errorf("version = %q, want it left empty", got.Version)
	}
}
