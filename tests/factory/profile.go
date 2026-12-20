package factory

import (
	"k8s.io/apimachinery/pkg/api/resource"

	v1 "github.com/capstan-operator/virtualclusters/api/v1"
)

// Profile returns a VirtualClusterProfile that sets every field, after applying the modifiers.
func Profile(modify ...func(*v1.VirtualClusterProfile)) *v1.VirtualClusterProfile {
	profile := &v1.VirtualClusterProfile{
		Kind:       "VirtualClusterProfile",
		APIVersion: v1.GroupVersion.String(),
		Name:       "platform",
		Spec: v1.VirtualClusterProfileSpec{
			Version: "v1.31.4-k3s1",
			Mode:    v1.Virtual,
			Nodes:   3,
			Storage: v1.Storage{Class: "fast", Size: resource.MustParse("10Gi")},
			Expose:  v1.Expose{Ingress: &v1.IngressExpose{ClassName: "haproxy", Annotations: map[string]string{"haproxy.org/ssl-passthrough": "true"}}},
		},
	}

	for _, m := range modify {
		m(profile)
	}

	return profile
}

func ProfileNamed(name string) func(*v1.VirtualClusterProfile) {
	return func(d *v1.VirtualClusterProfile) { d.Name = name }
}

func ProfileExposedThroughGateway(gateway v1.GatewayExpose) func(*v1.VirtualClusterProfile) {
	return func(d *v1.VirtualClusterProfile) { d.Spec.Expose = v1.Expose{Gateway: &gateway} }
}
