package virtualcluster_test

import (
	"testing"

	"github.com/capstan-operator/capstan/operatortest"

	v1 "github.com/capstan-operator/virtualclusters/api/v1"
	"github.com/capstan-operator/virtualclusters/controllers/virtualcluster"
)

func reconcile(t *testing.T, subject *v1.VirtualCluster, opts ...operatortest.ReconcileOption) *operatortest.Outcome {
	t.Helper()

	return operatortest.Reconcile(t, virtualcluster.Reconcile, subject, opts...)
}
