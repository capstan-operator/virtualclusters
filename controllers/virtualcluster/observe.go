package virtualcluster

import (
	"fmt"

	"k8s.io/apimachinery/pkg/api/meta"

	"github.com/capstan-operator/capstan"

	"github.com/capstan-operator/virtualclusters/api/k3k"
	v1 "github.com/capstan-operator/virtualclusters/api/v1"
)

const (
	k3kReady        = "Ready"
	k3kFailed       = "Failed"
	k3kUnknown      = "Unknown"
	k3kRestoring    = "Restoring"
	k3kPending      = "Pending"
	k3kProvisioning = "Provisioning"
	k3kTerminating  = "Terminating"
)

func observe(virtualCluster *v1.VirtualCluster, cluster *k3k.Cluster, growing string, result *operator.Result) *operator.Result {
	virtualCluster.Status.Phase = v1.Provisioning
	virtualCluster.Status.Endpoint = ""

	if cluster == nil {
		return result.NotReadyf(ReasonClusterNotCreated, "the k3k Cluster does not exist yet.")
	}

	name := cluster.Namespace + "/" + cluster.Name
	words := meta.FindStatusCondition(cluster.Status.Conditions, k3kReady)

	switch phase := cluster.Status.Phase; phase {
	case k3kReady:
		virtualCluster.Status.Endpoint = "https://" + virtualCluster.Spec.Hostname
		if growing != "" {
			virtualCluster.Status.Phase = v1.Resizing

			return result.NotReadyf(ReasonResizing, "%s", growing)
		}
		virtualCluster.Status.Phase = v1.Ready

		return result.Ready(ReasonClusterReady, "serving at %s.", virtualCluster.Status.Endpoint)
	case k3kFailed:
		virtualCluster.Status.Phase = v1.Failed

		return result.NotReadyf(reasonOf(words, ReasonClusterFailed), "%s", messageOf(words, name+" reports Failed."))
	case "", k3kUnknown:
		return result.Unknown(ReasonAwaitingK3k, "%s has not reported a phase yet.", name)
	case k3kRestoring:
		return result.NotReadyf(ReasonRestoring, "%s", messageOf(words, name+" is Restoring."))
	case k3kPending, k3kProvisioning, k3kTerminating:
		return result.NotReadyf(phase, "%s", messageOf(words, fmt.Sprintf("%s is %s.", name, phase)))
	default:
		return result.Unknown(ReasonUnrecognisedPhase, "%s reports the phase %q.", name, phase)
	}
}
