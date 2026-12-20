package virtualcluster

import (
	"github.com/capstan-operator/capstan"

	v1 "github.com/capstan-operator/virtualclusters/api/v1"
)

// Finalize announces the deletion and releases the finalizer. Garbage collection removes the k3k Cluster.
func Finalize(r *operator.Request, virtualCluster *v1.VirtualCluster) *operator.Result {
	name := virtualCluster.Namespace + "/" + virtualCluster.Name
	endpoint := virtualCluster.Status.Endpoint

	if endpoint == "" {
		return operator.Release().Event(operator.Normal, ReasonClusterTeardown, "%s is being deleted. It never served, so no control plane goes with it.", name)
	}

	return operator.Release().Event(operator.Warning, ReasonClusterTeardown, "%s is being deleted; the control plane serving %s goes with it.", name, endpoint)
}
