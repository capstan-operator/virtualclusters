package factory

import (
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/capstan-operator/virtualclusters/api/k3k"
)

// K3kCluster returns a k3k Cluster that holds no hostname.
func K3kCluster(modify ...func(*k3k.Cluster)) *k3k.Cluster {
	cluster := &k3k.Cluster{Name: "other", Namespace: "elsewhere"}

	for _, m := range modify {
		m(cluster)
	}

	return cluster
}

func Holding(hostname string) func(*k3k.Cluster) {
	return func(c *k3k.Cluster) { c.Spec.TLSSANs = []string{hostname} }
}

func InPhase(phase string) func(*k3k.Cluster) {
	return func(c *k3k.Cluster) { c.Status.Phase = phase }
}

func Named(namespace, name string) func(*k3k.Cluster) {
	return func(c *k3k.Cluster) { c.Namespace, c.Name = namespace, name }
}

func CreatedAt(at time.Time) func(*k3k.Cluster) {
	return func(c *k3k.Cluster) { c.CreationTimestamp = metav1.NewTime(at) }
}
