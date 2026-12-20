//go:build e2e

package e2e

import "strings"

const k3kVersion = "1.1.0"

func (e *env) installK3k() {
	e.t.Helper()
	e.step("installing k3k %s", k3kVersion)
	e.helmRepo("k3k", "https://rancher.github.io/k3k")
	e.helm("upgrade", "--install", "k3k", "k3k/k3k", "--version", k3kVersion,
		"-n", "k3k-system", "--create-namespace", "--wait", "--timeout", "5m")
}

func (e *env) checkServedVersions() {
	e.t.Helper()
	served := `-o=jsonpath={.spec.versions[?(@.served==true)].name}`
	if got := e.kubectl("get", "crd", "clusters.k3k.io", served); got != "v1beta1" {
		e.t.Fatalf("k3k serves %q; api/k3k declares v1beta1", got)
	}
	got := e.kubectl("get", "crd", "tlsroutes.gateway.networking.k8s.io", served)
	if !strings.Contains(" "+got+" ", " v1 ") {
		e.t.Fatalf("TLSRoute serves %q; api/gateway declares v1", got)
	}
}
