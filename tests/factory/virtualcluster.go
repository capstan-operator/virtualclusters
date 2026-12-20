package factory

import (
	"k8s.io/apimachinery/pkg/types"

	v1 "github.com/capstan-operator/virtualclusters/api/v1"
)

// VirtualCluster returns a valid VirtualCluster after applying the modifiers.
func VirtualCluster(modify ...func(*v1.VirtualCluster)) *v1.VirtualCluster {
	virtualCluster := &v1.VirtualCluster{
		Kind:       "VirtualCluster",
		APIVersion: v1.GroupVersion.String(),
		Name:       "alice",
		Namespace:  "tenants",
		UID:        types.UID("alice-uid"),
		Spec: v1.VirtualClusterSpec{
			Hostname: "alice." + v1.Domain,
			Size:     v1.Medium,
			Version:  "v1.32.1-k3s1",
		},
	}

	for _, m := range modify {
		m(virtualCluster)
	}

	return virtualCluster
}

func Sized(size v1.Size) func(*v1.VirtualCluster) {
	return func(o *v1.VirtualCluster) { o.Spec.Size = size }
}

func Versioned(version string) func(*v1.VirtualCluster) {
	return func(o *v1.VirtualCluster) { o.Spec.Version = version }
}

func Serving(hostname string) func(*v1.VirtualCluster) {
	return func(o *v1.VirtualCluster) { o.Spec.Hostname = hostname }
}

func Published(endpoint string) func(*v1.VirtualCluster) {
	return func(o *v1.VirtualCluster) { o.Status.Endpoint = endpoint }
}

func InTheTestNamespace() func(*v1.VirtualCluster) {
	return func(o *v1.VirtualCluster) { o.Namespace = "" }
}
