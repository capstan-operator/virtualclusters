package virtualcluster_test

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"

	"github.com/capstan-operator/capstan/operatortest"

	"github.com/capstan-operator/virtualclusters/api/k3k"
	v1 "github.com/capstan-operator/virtualclusters/api/v1"
	"github.com/capstan-operator/virtualclusters/tests/factory"
)

func payload(t *testing.T, object any) map[string]any {
	t.Helper()

	raw, err := json.Marshal(object)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}

	return decoded
}

func lookup(t *testing.T, tree map[string]any, path string) any {
	t.Helper()

	return at(t, tree, strings.Split(path, ".")...)
}

func at(t *testing.T, tree map[string]any, path ...string) any {
	t.Helper()

	var node any = tree
	for _, key := range path {
		var next any
		var ok bool
		switch typed := node.(type) {
		case map[string]any:
			next, ok = typed[key]
		case []any:
			index, err := strconv.Atoi(key)
			if ok = err == nil && index < len(typed); ok {
				next = typed[index]
			}
		}
		if !ok {
			t.Fatalf("payload has no %v: %v", path, tree)
		}
		node = next
	}

	return node
}

func TestANewVirtualClusterAppliesOneK3kClusterWithEveryPlatformField(t *testing.T) {
	subject := factory.VirtualCluster()

	outcome := reconcile(t, subject)

	if got := len(outcome.Result.Applied()); got != 1 {
		t.Fatalf("applied %d objects, want 1", got)
	}
	sent := payload(t, outcome.Applied[k3k.Cluster]("alice"))

	want := map[string]any{
		"spec.mode":                            "shared",
		"spec.servers":                         float64(1),
		"spec.agents":                          float64(0),
		"spec.version":                         "v1.32.1-k3s1",
		"spec.expose.ingress.ingressClassName": "nginx",
		"spec.persistence.type":                "dynamic",
		"spec.persistence.storageRequestSize":  "5Gi",
	}
	for path, value := range want {
		if got := at(t, sent, strings.Split(path, ".")...); got != value {
			t.Errorf("%s = %v, want %v", path, got, value)
		}
	}
	if got := at(t, sent, "spec", "tlsSANs").([]any); len(got) != 1 || got[0] != subject.Spec.Hostname {
		t.Errorf("spec.tlsSANs = %v, want [%s]", got, subject.Spec.Hostname)
	}
	if got := at(t, sent, "spec", "expose", "ingress", "annotations", "nginx.ingress.kubernetes.io/ssl-passthrough"); got != "true" {
		t.Errorf("the ssl-passthrough annotation = %v, want true", got)
	}
	if got := at(t, sent, "metadata", "labels", "virtualclusters.capstan-operator.github.io/virtual-cluster"); got != "alice" {
		t.Errorf("the virtual-cluster label = %v, want alice", got)
	}
}

func TestEachSizeGivesItsServersAndStorage(t *testing.T) {
	cases := []struct {
		size    v1.Size
		servers float64
		storage string
	}{
		{v1.Small, 1, "1Gi"},
		{v1.Medium, 1, "5Gi"},
		{v1.Large, 3, "10Gi"},
	}

	for _, c := range cases {
		t.Run(string(c.size), func(t *testing.T) {
			outcome := reconcile(t, factory.VirtualCluster(factory.Sized(c.size)))

			sent := payload(t, outcome.Applied[k3k.Cluster]("alice"))
			if got := at(t, sent, "spec", "servers"); got != c.servers {
				t.Errorf("spec.servers = %v, want %v", got, c.servers)
			}
			if got := at(t, sent, "spec", "persistence", "storageRequestSize"); got != c.storage {
				t.Errorf("spec.persistence.storageRequestSize = %v, want %v", got, c.storage)
			}
		})
	}
}

func TestAChangedSizeOrVersionUpdatesTheK3kCluster(t *testing.T) {
	subject := factory.VirtualCluster()
	existing := reconcile(t, subject).Applied[k3k.Cluster]("alice")

	subject.Spec.Size = v1.Large
	subject.Spec.Version = "v1.33.0-k3s1"
	outcome := reconcile(t, subject, operatortest.WithOwned(existing))

	sent := payload(t, outcome.Applied[k3k.Cluster]("alice"))
	if got := at(t, sent, "spec", "servers"); got != float64(3) {
		t.Errorf("spec.servers = %v, want 3", got)
	}
	if got := at(t, sent, "spec", "version"); got != "v1.33.0-k3s1" {
		t.Errorf("spec.version = %v, want v1.33.0-k3s1", got)
	}
	if pruned := outcome.Pruned[k3k.Cluster](); len(pruned) != 0 {
		t.Errorf("pruned %v, want nothing", pruned)
	}
}
