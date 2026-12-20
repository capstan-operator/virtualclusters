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

func (c controller) exposure() string {
	if c.gateway != nil {
		return fmt.Sprintf(`  expose:
    gateway:
      name: %s
      namespace: %s
      sectionName: %s
`, gatewayName, gatewayNamespace, gatewaySection)
	}
	return fmt.Sprintf(`  expose:
    ingress:
      className: %s
      annotations:
        %s: "true"
`, c.ingress.class, c.ingress.annotation)
}

func fixedService(service string) func(*env) string {
	return func(*env) string { return service }
}
