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

	clusters, err := r.List[k3k.Cluster](nil, operator.InAllNamespaces())
	if err != nil {
		return operator.Fail(err)
	}

	virtualClusters, err := r.List[v1.VirtualCluster](nil, operator.InAllNamespaces())
	if err != nil {
		return operator.Fail(err)
	}

	if holder := hostnameHolder(virtualCluster, virtualClusters, clusters); holder != "" {
		return decided(r, before, virtualCluster, blocked(virtualCluster, holder))
	}

	claims, err := serverClaims(r, virtualCluster)
	if err != nil {
		return operator.Fail(err)
	}

	pods, err := serverPods(r, virtualCluster)
	if err != nil {
		return operator.Fail(err)
	}

	existing := r.Owned[k3k.Cluster]()
	result := operator.Apply(desired(virtualCluster, existing)...)
	for _, claim := range grown(claims, virtualCluster) {
		result = result.Patch(claim)
	}

	return decided(r, before, virtualCluster, observe(r, virtualCluster, existing, pods, resizing(claims, virtualCluster), result))
}
