//go:build e2e

package e2e

import (
	"fmt"
	"os"
)

const defaultKindConfig = `kind: Cluster
apiVersion: kind.x-k8s.io/v1alpha4
nodes:
  - role: control-plane
`

const directKindConfig = `kind: Cluster
apiVersion: kind.x-k8s.io/v1alpha4
networking:
  disableDefaultCNI: true
  kubeProxyMode: none
nodes:
  - role: control-plane
    extraPortMappings:
      - containerPort: %d
        hostPort: %d
        protocol: TCP
`

func (e *env) createKindCluster() {
	e.t.Helper()
	e.step("creating kind cluster %s", e.cluster)
	_, _ = e.try("", "kind", "delete", "cluster", "--name", e.cluster)
	if os.Getenv("E2E_KEEP") != "1" {
		e.t.Cleanup(func() {
			_, _ = e.try("", "kind", "delete", "cluster", "--name", e.cluster)
		})
	}
	e.must(e.kindConfig(), "kind", "create", "cluster", "--name", e.cluster, "--kubeconfig", e.kubeconfig, "--config", "-")
}

func (e *env) kindConfig() string {
	if e.controller.direct {
		return fmt.Sprintf(directKindConfig, e.controller.gateway.port, e.hostPort)
	}
	return defaultKindConfig
}
