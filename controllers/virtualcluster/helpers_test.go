package virtualcluster_test

import (
	"testing"

	"github.com/capstan-operator/capstan/operatortest"

	v1 "github.com/capstan-operator/virtualclusters/api/v1"
	"github.com/capstan-operator/virtualclusters/controllers/virtualcluster"
	"github.com/capstan-operator/virtualclusters/tests/factory"
)

func reconcile(t *testing.T, subject *v1.VirtualCluster, opts ...operatortest.Option) *operatortest.Outcome {
	t.Helper()

	return operatortest.Reconcile(t, virtualcluster.Reconcile, subject, append([]operatortest.Option{operatortest.WithObjects(factory.Settings())}, opts...)...)
}
