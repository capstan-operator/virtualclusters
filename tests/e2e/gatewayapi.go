//go:build e2e

package e2e

import "fmt"

func (e *env) installGatewayAPICRDs() {
	e.t.Helper()
	version := e.controller.gatewayAPI
	if version == "" {
		return
	}
	e.step("installing the Gateway API CRDs %s", version)
	e.kubectl("apply", "--server-side", "-f",
		fmt.Sprintf("https://github.com/kubernetes-sigs/gateway-api/releases/download/%s/standard-install.yaml", version))
}

func (e *env) applyGateway() {
	e.t.Helper()
	g := e.controller.gateway
	e.step("a Gateway with a TLS Passthrough listener on port %d", g.port)
	e.apply(fmt.Sprintf(`apiVersion: v1
kind: Namespace
metadata:
  name: %[1]s
---
apiVersion: gateway.networking.k8s.io/v1
kind: Gateway
metadata:
  name: %[2]s
  namespace: %[1]s
spec:
  gatewayClassName: %[3]s
  listeners:
    - name: %[4]s
      protocol: TLS
      port: %[5]d
      tls:
        mode: Passthrough
      allowedRoutes:
        namespaces:
          from: All
        kinds:
          - kind: TLSRoute
`, gatewayNamespace, gatewayName, g.class, gatewaySection, g.port))
	e.kubectl("-n", gatewayNamespace, "wait", "gateway/"+gatewayName, "--for=condition=Accepted", "--timeout=3m")
}

const (
	gatewayNamespace = "gateway-system"
	gatewayName      = "e2e"
	gatewaySection   = "passthrough"
)
