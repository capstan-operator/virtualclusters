//go:build e2e

package e2e

func init() {
	register(controller{
		name:       "traefik",
		gatewayAPI: "v1.7.0",
		install:    installTraefik,
		gateway:    &gatewayExposure{class: "traefik", port: 8443},
		expose:     endpoint{namespace: "traefik", service: fixedService("traefik"), port: 443},
	})
}

func installTraefik(e *env) {
	e.helmRepo("traefik", "https://traefik.github.io/charts")
	e.helm("upgrade", "--install", "traefik", "traefik/traefik", "--version", "43.3.1",
		"-n", "traefik", "--create-namespace",
		"--set", "providers.kubernetesGateway.enabled=true",
		"--set", "gateway.enabled=false",
		"--set", "service.spec.type=ClusterIP",
		"--wait", "--timeout", "5m")
}
