package virtualcluster_test

import (
	"testing"

	"github.com/capstan-operator/capstan"
	"github.com/capstan-operator/capstan/operatortest"

	"github.com/capstan-operator/virtualclusters/controllers/virtualcluster"
	"github.com/capstan-operator/virtualclusters/tests/factory"
)

func TestADeletedTenantThatServedWarnsWithItsEndpointAndReleasesTheFinalizer(t *testing.T) {
	subject := factory.VirtualCluster(factory.Published("https://alice.example"))

	outcome := operatortest.Reconcile(t, virtualcluster.Finalize, subject)

	want := operator.Event{
		Type:    operator.Warning,
		Reason:  virtualcluster.ReasonClusterTeardown,
		Message: "tenants/alice is being deleted; the control plane serving https://alice.example goes with it.",
	}
	if events := outcome.Events(); len(events) != 1 || events[0] != want {
		t.Errorf("events = %v, want [%v]", events, want)
	}
	if !outcome.Released() {
		t.Error("the finalizer was not released")
	}
}

func TestADeletedTenantThatNeverServedSaysNothingGoesWithItAndReleasesTheFinalizer(t *testing.T) {
	subject := factory.VirtualCluster()

	outcome := operatortest.Reconcile(t, virtualcluster.Finalize, subject)

	want := operator.Event{
		Type:    operator.Normal,
		Reason:  virtualcluster.ReasonClusterTeardown,
		Message: "tenants/alice is being deleted. It never served, so no control plane goes with it.",
	}
	if events := outcome.Events(); len(events) != 1 || events[0] != want {
		t.Errorf("events = %v, want [%v]", events, want)
	}
	if !outcome.Released() {
		t.Error("the finalizer was not released")
	}
}

func TestABlockedTenantNeverNamesItsHostnameInTheTeardown(t *testing.T) {
	subject := factory.VirtualCluster()
	subject.Status.Phase = "Blocked"

	outcome := operatortest.Reconcile(t, virtualcluster.Finalize, subject)

	if message := outcome.Events()[0].Message; message != "tenants/alice is being deleted. It never served, so no control plane goes with it." {
		t.Errorf("message = %q", message)
	}
}
