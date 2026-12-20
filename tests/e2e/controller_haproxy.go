//go:build e2e

package e2e

func init() {
	register(controller{
		name:       "haproxy",
		gatewayAPI: "v1.7.0",
		install:    installHAProxy,
		ingress: &ingressExposure{
			class:      "haproxy",
			annotation: "haproxy.org/ssl-passthrough",
			service:    "haproxy-kubernetes-ingress.haproxy",
		},
		expose: endpoint{namespace: "haproxy", service: fixedService("haproxy-kubernetes-ingress"), port: 443},
	})
}

func installHAProxy(e *env) {
	e.helmRepo("haproxytech", "https://haproxytech.github.io/helm-charts")
	e.helm("upgrade", "--install", "haproxy", "haproxytech/kubernetes-ingress", "--version", "1.58.3",
		"-n", "haproxy", "--create-namespace",
		"--set", "controller.service.type=ClusterIP",
		"--wait", "--timeout", "5m")
}
