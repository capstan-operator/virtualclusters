//go:build e2e

package e2e

import (
	"fmt"
	"time"
)

func init() {
	register(controller{
		name:    "envoy-gateway",
		install: installEnvoyGateway,
		gateway: &gatewayExposure{class: "eg", port: 443},
		expose:  endpoint{namespace: "envoy-gateway-system", service: envoyService, port: 443},
	})
}

func installEnvoyGateway(e *env) {
	e.helm("upgrade", "--install", "eg", "oci://docker.io/envoyproxy/gateway-helm", "--version", "v1.10.1",
		"-n", "envoy-gateway-system", "--create-namespace",
		"--wait", "--timeout", "5m")
	e.apply(`apiVersion: gateway.networking.k8s.io/v1
kind: GatewayClass
metadata:
  name: eg
spec:
  controllerName: gateway.envoyproxy.io/gatewayclass-controller
`)
}

func envoyService(e *env) string {
	selector := fmt.Sprintf("gateway.envoyproxy.io/owning-gateway-namespace=%s,gateway.envoyproxy.io/owning-gateway-name=%s",
		gatewayNamespace, gatewayName)
	var service string
	eventually(e.t, 2*time.Minute, "the Envoy Service for the Gateway", func() error {
		out, err := e.try("", "kubectl", "-n", "envoy-gateway-system", "get", "svc", "-l", selector,
			"-o", "jsonpath={.items[0].metadata.name}")
		if err == nil && out == "" {
			err = fmt.Errorf("no Service with %s", selector)
		}
		service = out
		return err
	})
	return service
}
