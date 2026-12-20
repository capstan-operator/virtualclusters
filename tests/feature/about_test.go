package feature_test

import (
	"testing"

	"github.com/capstan-operator/virtualclusters/bootstrap"
	"github.com/capstan-operator/virtualclusters/tests"
)

func TestAboutPrintsTheNameAndTheGroup(t *testing.T) {
	options := bootstrap.Options()
	cluster := tests.New(t)

	cluster.Operator().Command("about").
		AssertSuccess().
		AssertRow("Name", options.Name).
		AssertRow("Group", options.Group)
}
