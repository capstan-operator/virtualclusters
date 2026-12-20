// Package virtualcluster reconciles virtual clusters into k3k Clusters.
package virtualcluster

import (
	"github.com/capstan-operator/capstan"

	"github.com/capstan-operator/virtualclusters/api/k3k"
	v1 "github.com/capstan-operator/virtualclusters/api/v1"
)

// Reconcile applies the k3k Cluster of a VirtualCluster and reports the phase that k3k gives it.
func Reconcile(r *operator.Request, virtualCluster *v1.VirtualCluster) *operator.Result {
	before := decisionOf(virtualCluster)

	settings, err := r.Require[v1.VirtualClusterSettings]("cluster")
	if err != nil {
		return operator.Fail(err)
	}

	clusters, err := r.List[k3k.Cluster](nil, operator.InAllNamespaces())
	if err != nil {
		return operator.Fail(err)
	}

	if holder := hostnameHolder(virtualCluster, clusters); holder != nil {
		return decided(r, before, virtualCluster, blocked(virtualCluster, holder))
	}

	result := operator.Apply(desired(virtualCluster, settings)...)

	return decided(r, before, virtualCluster, observe(virtualCluster, r.Owned[k3k.Cluster](), result))
}
