//go:build e2e

package e2e

import "fmt"

func (e *env) applySettings() {
	e.t.Helper()
	e.step("the platform admin sets the exposure for %s", e.controller.name)
	e.apply(e.controller.settings())
}

func (e *env) createVirtualCluster() {
	e.t.Helper()
	e.step("a tenant asks for a cluster")
	e.apply(fmt.Sprintf(`apiVersion: %s/v1
kind: VirtualCluster
metadata:
  name: %s
  namespace: %s
spec:
  hostname: %s
  size: small
  version: v1.32.1-k3s1
`, domain, name, namespace, hostname))
	e.step("waiting for Ready")
	e.kubectl("-n", namespace, "wait", "virtualcluster/"+name, "--for=jsonpath={.status.phase}=Ready", "--timeout=10m")
}

func (e *env) checkExposure() {
	e.t.Helper()
	if e.controller.gateway != nil {
		e.step("the TLSRoute is accepted by the Gateway")
		e.kubectl("-n", namespace, "wait", "tlsroute/"+name,
			`--for=jsonpath={.status.parents[0].conditions[?(@.type=="Accepted")].status}=True`, "--timeout=3m")
		return
	}
	i := e.controller.ingress
	e.step("the k3k Ingress carries %s and class %s", i.annotation, i.class)
	ingress := "k3k-" + name + "-ingress"
	annotation := e.kubectl("-n", namespace, "get", "ingress", ingress,
		"-o", fmt.Sprintf(`go-template={{index .metadata.annotations %q}}`, i.annotation))
	class := e.kubectl("-n", namespace, "get", "ingress", ingress, "-o", "jsonpath={.spec.ingressClassName}")
	if annotation != "true" || class != i.class {
		e.t.Fatalf("Ingress %s has class %q and %s=%q", ingress, class, i.annotation, annotation)
	}
}
