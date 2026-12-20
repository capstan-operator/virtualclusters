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
			journey(t, newEnv(t, controllers[controllerName], "shared", 1))
		})
	}
}

func TestVirtualMode(t *testing.T) {
	journey(t, newEnv(t, controllers["envoy-gateway"], "virtual", 2))
}

func journey(t *testing.T, e *env) {
	e.createKindCluster()
	e.installGatewayAPICRDs()
	e.step("installing %s", e.controller.name)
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
	e.createVirtualCluster()
	e.checkExposure()
	e.checkStorageGrowthIsRefused()
	e.reachVirtualAPIServer()
}
