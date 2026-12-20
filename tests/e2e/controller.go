//go:build e2e

package e2e

import "fmt"

type controller struct {
	name       string
	gatewayAPI string
	direct     bool
	install    func(*env)
	ingress    *ingressExposure
	gateway    *gatewayExposure
	expose     endpoint
}

type ingressExposure struct {
	class      string
	annotation string
	service    string
}

type gatewayExposure struct {
	class string
	port  int
}

type endpoint struct {
	namespace string
	service   func(*env) string
	port      int
}

var controllers = map[string]controller{}

func register(c controller) {
	controllers[c.name] = c
}

func (c controller) settings() string {
	if c.gateway != nil {
		return fmt.Sprintf(`apiVersion: %s/v1
kind: VirtualClusterSettings
metadata:
  name: cluster
spec:
  exposure: gateway
  gateway:
    name: %s
    namespace: %s
    sectionName: %s
`, domain, gatewayName, gatewayNamespace, gatewaySection)
	}
	return fmt.Sprintf(`apiVersion: %s/v1
kind: VirtualClusterSettings
metadata:
  name: cluster
spec:
  exposure: ingress
  ingress:
    className: %s
    annotations:
      %s: "true"
`, domain, c.ingress.class, c.ingress.annotation)
}

func fixedService(service string) func(*env) string {
	return func(*env) string { return service }
}
