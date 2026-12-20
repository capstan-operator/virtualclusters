package virtualcluster

import (
	"slices"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/capstan-operator/capstan"

	"github.com/capstan-operator/virtualclusters/api/k3k"
	v1 "github.com/capstan-operator/virtualclusters/api/v1"
)

func hostnameHolder(virtualCluster *v1.VirtualCluster, others []*v1.VirtualCluster, clusters []*k3k.Cluster) string {
	for _, other := range others {
		if other.UID != virtualCluster.UID && other.DeletionTimestamp.IsZero() && other.Spec.Hostname == virtualCluster.Spec.Hostname && claimsFirst(other, virtualCluster) {
			return other.Namespace + "/" + other.Name
		}
	}
	for _, cluster := range clusters {
		if !hasVirtualClusterOwner(cluster) && slices.Contains(cluster.Spec.TLSSANs, virtualCluster.Spec.Hostname) {
			return cluster.Namespace + "/" + cluster.Name
		}
	}

	return ""
}

func claimsFirst(a, b *v1.VirtualCluster) bool {
	if !a.CreationTimestamp.Equal(&b.CreationTimestamp) {
		return a.CreationTimestamp.Before(&b.CreationTimestamp)
	}

	return a.Namespace+"/"+a.Name < b.Namespace+"/"+b.Name
}

func hasVirtualClusterOwner(cluster *k3k.Cluster) bool {
	kind := v1.GroupVersion.WithKind("VirtualCluster").Kind

	return slices.ContainsFunc(cluster.OwnerReferences, func(owner metav1.OwnerReference) bool {
		return owner.Kind == kind
	})
}

func blocked(virtualCluster *v1.VirtualCluster, holder string) *operator.Result {
	virtualCluster.Status.Phase = v1.Blocked
	virtualCluster.Status.Endpoint = ""
	hostname, name := virtualCluster.Spec.Hostname, holder

	return operator.NotReadyf(ReasonHostnameTaken, "%s already serves %s.", name, hostname).
		Event(operator.Warning, ReasonHostnameTaken, "%s is already a SAN on %s; refusing to issue a second certificate for it.", hostname, name)
}
