package factory

import (
	"k8s.io/apimachinery/pkg/api/resource"
	"k8s.io/apimachinery/pkg/types"

	v1 "github.com/capstan-operator/virtualclusters/api/v1"
)

const PassthroughAnnotation = "nginx.ingress.kubernetes.io/ssl-passthrough"

// VirtualCluster returns a valid VirtualCluster after applying the modifiers.
func VirtualCluster(modify ...func(*v1.VirtualCluster)) *v1.VirtualCluster {
	virtualCluster := &v1.VirtualCluster{
		Kind:       "VirtualCluster",
		APIVersion: v1.GroupVersion.String(),
		Name:       "alice",
		Namespace:  "tenants",
		UID:        types.UID("alice-uid"),
		Spec: v1.VirtualClusterSpec{
			Hostname: "alice.k8s.acme.com",
			Version:  "v1.32.1-k3s1",
			Mode:     v1.Shared,
			Nodes:    1,
			Storage:  v1.Storage{Size: resource.MustParse("5Gi")},
			Expose:   v1.Expose{Ingress: &v1.IngressExpose{ClassName: "nginx", Annotations: map[string]string{PassthroughAnnotation: "true"}}},
		},
	}

	for _, m := range modify {
		m(virtualCluster)
	}

	return virtualCluster
}

func WithNodes(nodes int32) func(*v1.VirtualCluster) {
	return func(o *v1.VirtualCluster) { o.Spec.Nodes = nodes }
}

func WithMode(mode v1.Mode) func(*v1.VirtualCluster) {
	return func(o *v1.VirtualCluster) { o.Spec.Mode = mode }
}

func Versioned(version string) func(*v1.VirtualCluster) {
	return func(o *v1.VirtualCluster) { o.Spec.Version = version }
}

func Serving(hostname string) func(*v1.VirtualCluster) {
	return func(o *v1.VirtualCluster) { o.Spec.Hostname = hostname }
}

func WithStorage(class, size string) func(*v1.VirtualCluster) {
	return func(o *v1.VirtualCluster) {
		o.Spec.Storage = v1.Storage{Class: class}
		if size != "" {
			o.Spec.Storage.Size = resource.MustParse(size)
		}
	}
}

func ExposedThroughIngress(className string, annotations map[string]string) func(*v1.VirtualCluster) {
	return func(o *v1.VirtualCluster) {
		o.Spec.Expose = v1.Expose{Ingress: &v1.IngressExpose{ClassName: className, Annotations: annotations}}
	}
}

func ExposedThroughGateway(gateway v1.GatewayExpose) func(*v1.VirtualCluster) {
	return func(o *v1.VirtualCluster) { o.Spec.Expose = v1.Expose{Gateway: &gateway} }
}

func Empty() func(*v1.VirtualCluster) {
	return func(o *v1.VirtualCluster) { o.Spec = v1.VirtualClusterSpec{} }
}

func Annotated(key, value string) func(*v1.VirtualCluster) {
	return func(o *v1.VirtualCluster) {
		if o.Annotations == nil {
			o.Annotations = map[string]string{}
		}
		o.Annotations[key] = value
	}
}

func Published(endpoint string) func(*v1.VirtualCluster) {
	return func(o *v1.VirtualCluster) { o.Status.Endpoint = endpoint }
}

func InTheTestNamespace() func(*v1.VirtualCluster) {
	return func(o *v1.VirtualCluster) { o.Namespace = "" }
}
