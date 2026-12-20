package virtualcluster_test

import (
	"testing"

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

func TestAHostnameThatAnotherVirtualClusterOwnsIsStillAConflict(t *testing.T) {
	subject := factory.VirtualCluster()
	other := factory.VirtualCluster(func(o *v1.VirtualCluster) { o.Name, o.UID = "mallory", "mallory-uid" })
	holder := factory.K3kCluster(factory.Named("tenants", "mallory"), factory.Holding(subject.Spec.Hostname))
	reconcile(t, other, operatortest.WithOwned(holder))

	outcome := reconcile(t, subject, operatortest.WithObjects(holder))

	outcome.AssertNotReady(virtualcluster.ReasonHostnameTaken)
}
