//go:build e2e

package e2e

import (
	"encoding/json"
	"strings"
)

func (e *env) resolveInCluster(target string) {
	e.t.Helper()
	e.step("the cluster resolves %s to %s", hostname, target)
	corefile := e.kubectl("-n", "kube-system", "get", "cm", "coredns", "-o", `jsonpath={.data.Corefile}`)
	if strings.Contains(corefile, hostname) {
		return
	}
	rule := "\n    rewrite name exact " + hostname + " " + target + ".svc.cluster.local"
	corefile = strings.Replace(corefile, ".:53 {", ".:53 {"+rule, 1)
	patch, err := json.Marshal(map[string]any{"data": map[string]string{"Corefile": corefile}})
	if err != nil {
		e.t.Fatal(err)
	}
	e.kubectl("-n", "kube-system", "patch", "cm", "coredns", "--type", "merge", "-p", string(patch))
	e.kubectl("-n", "kube-system", "rollout", "restart", "deploy/coredns")
	e.kubectl("-n", "kube-system", "rollout", "status", "deploy/coredns", "--timeout=2m")
}
