package virtualcluster

import (
	"slices"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/capstan-operator/capstan"

	"github.com/capstan-operator/virtualclusters/api/k3k"
	v1 "github.com/capstan-operator/virtualclusters/api/v1"
)

func hostnameHolder(virtualCluster *v1.VirtualCluster, clusters []*k3k.Cluster) *k3k.Cluster {
	for _, cluster := range clusters {
		if !isOwnedBy(cluster, virtualCluster) && slices.Contains(cluster.Spec.TLSSANs, virtualCluster.Spec.Hostname) {
			return cluster
		}
	}

	return nil
}

func isOwnedBy(cluster *k3k.Cluster, virtualCluster *v1.VirtualCluster) bool {
	kind := v1.GroupVersion.WithKind("VirtualCluster").Kind

	return slices.ContainsFunc(cluster.OwnerReferences, func(owner metav1.OwnerReference) bool {
		return owner.UID == virtualCluster.UID && owner.Kind == kind
	})
}

func blocked(virtualCluster *v1.VirtualCluster, holder *k3k.Cluster) *operator.Result {
	virtualCluster.Status.Phase = v1.Blocked
	virtualCluster.Status.Endpoint = ""
	hostname, name := virtualCluster.Spec.Hostname, holder.Namespace+"/"+holder.Name

	return operator.NotReadyf(ReasonHostnameTaken, "%s already serves %s.", name, hostname).
		Event(operator.Warning, ReasonHostnameTaken, "%s is already a SAN on %s; refusing to issue a second certificate for it.", hostname, name)
}
