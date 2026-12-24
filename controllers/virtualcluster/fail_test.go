package virtualcluster_test

import (
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/capstan-operator/capstan/operatortest"

	"github.com/capstan-operator/virtualclusters/api/k3k"
	v1 "github.com/capstan-operator/virtualclusters/api/v1"
	"github.com/capstan-operator/virtualclusters/tests/factory"
)

func TestEachK3kPhaseGivesItsPhaseConditionAndEndpoint(t *testing.T) {
	cases := []struct {
		name     string
		cluster  []func(*k3k.Cluster)
		phase    v1.Phase
		status   metav1.ConditionStatus
		reason   string
		endpoint string
	}{
		{"no k3k Cluster", nil, v1.Provisioning, metav1.ConditionFalse, "ClusterNotCreated", ""},
		{"Ready", phased("Ready"), v1.Ready, metav1.ConditionTrue, "ClusterReady", "https://alice.k8s.acme.com"},
		{"Failed with no reason", phased("Failed"), v1.Failed, metav1.ConditionFalse, "ClusterFailed", ""},
		{"Failed with a k3k reason", append(phased("Failed"), reasoned("ServerCrashLoop")), v1.Failed, metav1.ConditionFalse, "ServerCrashLoop", ""},
		{"empty", phased(""), v1.Provisioning, metav1.ConditionUnknown, "AwaitingK3k", ""},
		{"Unknown", phased("Unknown"), v1.Provisioning, metav1.ConditionUnknown, "AwaitingK3k", ""},
		{"Restoring", phased("Restoring"), v1.Provisioning, metav1.ConditionFalse, "Restoring", ""},
		{"Pending", phased("Pending"), v1.Provisioning, metav1.ConditionFalse, "Pending", ""},
		{"Provisioning", phased("Provisioning"), v1.Provisioning, metav1.ConditionFalse, "Provisioning", ""},
		{"Terminating", phased("Terminating"), v1.Provisioning, metav1.ConditionFalse, "Terminating", ""},
		{"a phase from a newer k3k", phased("Hibernating"), v1.Provisioning, metav1.ConditionUnknown, "UnrecognisedPhase", ""},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			subject := factory.VirtualCluster()
			var opts []operatortest.ReconcileOption
			if c.cluster != nil {
				opts = append(opts, operatortest.WithOwned(factory.K3kCluster(append(c.cluster, factory.Named("tenants", "alice"))...)))
			}

			outcome := reconcile(t, subject, opts...)

			got := outcome.Result.Readiness()
			if got.Status != c.status || got.Reason != c.reason {
				t.Errorf("Ready = %s/%s (%s), want %s/%s", got.Status, got.Reason, got.Message, c.status, c.reason)
			}
			if subject.Status.Phase != c.phase || subject.Status.Endpoint != c.endpoint {
				t.Errorf("phase = %q, endpoint = %q, want %q, %q", subject.Status.Phase, subject.Status.Endpoint, c.phase, c.endpoint)
			}
		})
	}
}

func phased(phase string) []func(*k3k.Cluster) {
	return []func(*k3k.Cluster){factory.InPhase(phase)}
}

func reasoned(reason string) func(*k3k.Cluster) {
	return func(c *k3k.Cluster) {
		c.Status.Conditions = []metav1.Condition{{Type: "Ready", Status: metav1.ConditionFalse, Reason: reason, Message: "k3k says " + reason}}
	}
}
