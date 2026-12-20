//go:build e2e

package e2e

import (
	"fmt"
	"strings"
	"time"
)

func (e *env) virtualCluster(size string) string {
	return fmt.Sprintf(`apiVersion: %s/v1
kind: VirtualCluster
metadata:
  name: %s
  namespace: %s
spec:
  hostname: %s
  version: v1.32.1-k3s1
  mode: %s
  nodes: %d
  storage:
    size: %s
%s`, group, name, namespace, e.hostname, e.mode, e.nodes, size, e.controller.exposure())
}

func (e *env) createVirtualCluster() {
	e.t.Helper()
	e.step("a tenant asks for a %s cluster with %d nodes", e.mode, e.nodes)
	manifest := e.virtualCluster("1Gi")
	eventually(e.t, 2*time.Minute, "the webhooks accept the VirtualCluster", func() error {
		_, err := e.try(manifest, "kubectl", "apply", "--server-side", "--force-conflicts", "-f", "-")
		return err
	})
	e.step("waiting for Ready")
	e.kubectl("-n", namespace, "wait", "virtualcluster/"+name, "--for=jsonpath={.status.phase}=Ready", "--timeout=10m")
}

func (e *env) checkStorageGrowthIsRefused() {
	e.t.Helper()
	e.step("a larger storage.size is refused because the default StorageClass cannot expand")
	_, err := e.try(e.virtualCluster("2Gi"), "kubectl", "apply", "--server-side", "--force-conflicts", "-f", "-")
	if err == nil {
		e.t.Fatal("storage.size 2Gi was accepted, want a refusal")
	}
	if !strings.Contains(err.Error(), "does not allow volume expansion") {
		e.t.Fatalf("the refusal does not name volume expansion: %v", err)
	}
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
