//go:build e2e

package e2e

func init() {
	register(controller{
		name:       "cilium",
		gatewayAPI: "v1.6.3",
		direct:     true,
		install:    installCilium,
		gateway:    &gatewayExposure{class: "cilium", port: 8443},
	})
}

func installCilium(e *env) {
	e.helmRepo("cilium", "https://helm.cilium.io")
	e.helm("upgrade", "--install", "cilium", "cilium/cilium", "--version", "1.20.6",
		"-n", "kube-system",
		"--set", "image.pullPolicy=IfNotPresent",
		"--set", "ipam.mode=kubernetes",
		"--set", "kubeProxyReplacement=true",
		"--set", "k8sServiceHost="+e.cluster+"-control-plane",
		"--set", "k8sServicePort=6443",
		"--set", "operator.replicas=1",
		"--set", "gatewayAPI.enabled=true",
		"--set", "gatewayAPI.hostNetwork.enabled=true",
		"--wait", "--timeout", "10m")
}
