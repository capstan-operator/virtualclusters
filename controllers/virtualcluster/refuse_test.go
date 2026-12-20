package virtualcluster_test

import (
	"testing"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"

	"github.com/capstan-operator/capstan"
	"github.com/capstan-operator/capstan/operatortest"

	"github.com/capstan-operator/virtualclusters/api/k3k"
	v1 "github.com/capstan-operator/virtualclusters/api/v1"
	"github.com/capstan-operator/virtualclusters/controllers/virtualcluster"
	"github.com/capstan-operator/virtualclusters/tests/factory"
)

func TestAHostnameHeldByAnotherNamespaceIsRefusedWithAnEventAndNoApply(t *testing.T) {
	subject := factory.VirtualCluster()
	holder := factory.K3kCluster(factory.Named("bob-space", "bob"), factory.Holding(subject.Spec.Hostname))

	outcome := reconcile(t, subject, operatortest.WithObjects(holder))

	outcome.AssertNotReady(virtualcluster.ReasonHostnameTaken)
	if got := outcome.Result.Readiness().Message; got != "bob-space/bob already serves "+subject.Spec.Hostname+"." {
		t.Errorf("message = %q", got)
	}
	if len(outcome.Result.Applied()) != 0 {
		t.Errorf("applied %d objects, want none", len(outcome.Result.Applied()))
	}
	if subject.Status.Phase != v1.Blocked {
		t.Errorf("phase = %q, want Blocked", subject.Status.Phase)
	}
	wantEvent := operator.Event{
		Type:    operator.Warning,
		Reason:  virtualcluster.ReasonHostnameTaken,
		Message: subject.Spec.Hostname + " is already a SAN on bob-space/bob; refusing to issue a second certificate for it.",
	}
	if events := outcome.Events(); len(events) != 1 || events[0] != wantEvent {
		t.Errorf("events = %v, want [%v]", events, wantEvent)
	}
}

func TestAK3kClusterOwnedByTheSameVirtualClusterIsNotAConflict(t *testing.T) {
	subject := factory.VirtualCluster()
	own := factory.K3kCluster(factory.Named("tenants", "alice"), factory.Holding(subject.Spec.Hostname))

	outcome := reconcile(t, subject, operatortest.WithOwned(own), operatortest.WithObjects(own))

	outcome.Applied[k3k.Cluster]("alice")
	if subject.Status.Phase == v1.Blocked {
		t.Errorf("phase = Blocked, want the phase k3k gives")
	}
}

func aged(name string, created time.Time) func(*v1.VirtualCluster) {
	return func(o *v1.VirtualCluster) {
		o.Name, o.UID = name, types.UID(name+"-uid")
		o.CreationTimestamp = metav1.NewTime(created)
	}
}

func TestOfTwoVirtualClustersCreatedAtOnceTheOlderProceedsAndTheNewerIsBlocked(t *testing.T) {
	now := time.Now()
	older := factory.VirtualCluster(aged("older", now.Add(-time.Minute)))
	newer := factory.VirtualCluster(aged("newer", now))

	proceeding := reconcile(t, older, operatortest.WithObjects(newer))
	refused := reconcile(t, newer, operatortest.WithObjects(older))

	proceeding.Applied[k3k.Cluster]("older")
	if older.Status.Phase == v1.Blocked {
		t.Errorf("the older phase = Blocked, want it to proceed")
	}
	refused.AssertNotReady(virtualcluster.ReasonHostnameTaken)
	if newer.Status.Phase != v1.Blocked || len(refused.Result.Applied()) != 0 {
		t.Errorf("the newer phase = %q with %d applied objects, want Blocked and none", newer.Status.Phase, len(refused.Result.Applied()))
	}
}

func TestTwoVirtualClustersCreatedAtTheSameInstantAreOrderedByNamespaceAndName(t *testing.T) {
	now := time.Now()
	first := factory.VirtualCluster(aged("a", now))
	second := factory.VirtualCluster(aged("b", now))

	reconcile(t, first, operatortest.WithObjects(second)).Applied[k3k.Cluster]("a")
	reconcile(t, second, operatortest.WithObjects(first)).AssertNotReady(virtualcluster.ReasonHostnameTaken)
}

func TestAnOlderVirtualClusterWithAnotherHostnameBlocksNothing(t *testing.T) {
	now := time.Now()
	older := factory.VirtualCluster(aged("older", now.Add(-time.Minute)), factory.Serving("other.k8s.acme.com"))
	newer := factory.VirtualCluster(aged("newer", now))

	reconcile(t, newer, operatortest.WithObjects(older)).Applied[k3k.Cluster]("newer")
}

func TestAK3kClusterOwnedByAYoungerVirtualClusterNeverBlocksTheOlderOne(t *testing.T) {
	subject := factory.VirtualCluster()
	other := factory.VirtualCluster(aged("mallory", time.Now().Add(time.Minute)))
	holder := factory.K3kCluster(factory.Named("tenants", "mallory"), factory.Holding(subject.Spec.Hostname))
	reconcile(t, other, operatortest.WithOwned(holder))

	outcome := reconcile(t, subject, operatortest.WithObjects(holder, other))

	outcome.Applied[k3k.Cluster]("alice")
}
