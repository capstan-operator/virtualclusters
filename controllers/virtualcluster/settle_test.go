package virtualcluster_test

import (
	"bytes"
	"log/slog"
	"testing"

	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/capstan-operator/capstan/operatortest"

	v1 "github.com/capstan-operator/virtualclusters/api/v1"
	"github.com/capstan-operator/virtualclusters/tests/factory"
)

func captureLogs(t *testing.T) *bytes.Buffer {
	t.Helper()

	var out bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&out, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })

	return &out
}

func TestASecondReconcileWithNoChangeDecidesNothingNew(t *testing.T) {
	subject := factory.VirtualCluster()
	serving := factory.K3kCluster(factory.Named("tenants", "alice"), factory.InPhase("Ready"))
	logs := captureLogs(t)

	first := reconcile(t, subject, operatortest.WithOwned(serving))
	ready := first.Result.Readiness()
	meta.SetStatusCondition(&subject.Status.Conditions, metav1.Condition{Type: "Ready", Status: ready.Status, Reason: ready.Reason, Message: ready.Message})
	if logs.Len() == 0 {
		t.Fatal("the first reconcile logged nothing, want its decision")
	}
	logs.Reset()
	phase, endpoint := subject.Status.Phase, subject.Status.Endpoint

	second := reconcile(t, subject, operatortest.WithOwned(serving))

	if logs.Len() != 0 {
		t.Errorf("the second reconcile logged %q, want nothing", logs.String())
	}
	if got := second.Result.Readiness(); got.Reason != ready.Reason || subject.Status.Phase != phase || subject.Status.Endpoint != endpoint {
		t.Errorf("status moved: %s %q %q, want %s %q %q", got.Reason, subject.Status.Phase, subject.Status.Endpoint, ready.Reason, phase, endpoint)
	}
	if subject.Status.Phase != v1.Ready {
		t.Errorf("phase = %q, want Ready", subject.Status.Phase)
	}
}
