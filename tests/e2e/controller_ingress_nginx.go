//go:build e2e

package e2e

func init() {
	register(controller{
		name:       "ingress-nginx",
		gatewayAPI: "v1.7.0",
		install:    installIngressNginx,
		ingress: &ingressExposure{
			class:      "nginx",
			annotation: "nginx.ingress.kubernetes.io/ssl-passthrough",
			service:    "ingress-nginx-controller.ingress-nginx",
		},
		expose: endpoint{namespace: "ingress-nginx", service: fixedService("ingress-nginx-controller"), port: 443},
	})
}

func installIngressNginx(e *env) {
	e.helmRepo("ingress-nginx", "https://kubernetes.github.io/ingress-nginx")
	e.helm("upgrade", "--install", "ingress-nginx", "ingress-nginx/ingress-nginx", "--version", "4.15.1",
		"-n", "ingress-nginx", "--create-namespace",
		"--set", "controller.extraArgs.enable-ssl-passthrough=true",
		"--set", "controller.service.type=ClusterIP",
		"--wait", "--timeout", "5m")
}
