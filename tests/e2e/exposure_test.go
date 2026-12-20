//go:build e2e

package e2e

import (
	"slices"
	"testing"
)

func TestExposure(t *testing.T) {
	names := make([]string, 0, len(controllers))
	for name := range controllers {
		names = append(names, name)
	}
	slices.Sort(names)

	for _, controllerName := range names {
		t.Run(controllerName, func(t *testing.T) {
			e := newEnv(t, controllers[controllerName])

			e.createKindCluster()
			e.installGatewayAPICRDs()
			e.step("installing %s", controllerName)
			e.controller.install(e)
			if e.controller.gateway != nil {
				e.applyGateway()
			}
			if e.controller.ingress != nil {
				e.resolveInCluster(e.controller.ingress.service)
			}
			e.installK3k()
			e.checkServedVersions()
			e.runOperator()
			e.applySettings()
			e.createVirtualCluster()
			e.checkExposure()
			e.reachVirtualAPIServer()
		})
	}
}
