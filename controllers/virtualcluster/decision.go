package virtualcluster

import (
	"log/slog"

	"k8s.io/apimachinery/pkg/api/meta"

	"github.com/capstan-operator/capstan"

	v1 "github.com/capstan-operator/virtualclusters/api/v1"
)

type decision struct {
	phase  v1.Phase
	reason string
}

func decisionOf(virtualCluster *v1.VirtualCluster) decision {
	d := decision{phase: virtualCluster.Status.Phase}
	if ready := meta.FindStatusCondition(virtualCluster.Status.Conditions, "Ready"); ready != nil {
		d.reason = ready.Reason
	}

	return d
}

func decided(r *operator.Request, before decision, virtualCluster *v1.VirtualCluster, result *operator.Result) *operator.Result {
	after := decision{phase: virtualCluster.Status.Phase, reason: result.Readiness().Reason}
	if after != before {
		slog.InfoContext(r, "virtual cluster decided", "name", virtualCluster.Name, "namespace", virtualCluster.Namespace, "phase", after.phase, "reason", after.reason)
	}

	return result
}
