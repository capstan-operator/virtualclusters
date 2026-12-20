//go:build e2e

package e2e

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

func repositoryRoot(e *env) string {
	e.t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		e.t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			e.t.Fatal("go.mod not found above the test directory")
		}
		dir = parent
	}
}

func (e *env) runOperator() {
	e.t.Helper()
	e.step("running the operator against %s", e.cluster)
	e.apply(fmt.Sprintf("apiVersion: v1\nkind: Namespace\nmetadata:\n  name: %s\n", namespace))
	root := repositoryRoot(e)
	operator := e.startIn(root, "operator", e.installCapstan(root), "dev", "--yes", "--kubeconfig", e.kubeconfig,
		"--metrics-port", strconv.Itoa(freePort(e.t)), "--webhook-port", strconv.Itoa(freePort(e.t)))
	crd := "crd/virtualclustersettings." + domain
	eventually(e.t, 4*time.Minute, "the operator installs its CRDs", func() error {
		if !operator.running() {
			e.t.Fatal("capstan dev exited before it installed the CRDs")
		}
		_, err := e.try("", "kubectl", "get", crd)
		return err
	})
	e.kubectl("wait", "--for=condition=Established", crd, "--timeout=2m")
}

func (e *env) installCapstan(root string) string {
	e.t.Helper()
	version := e.must("", "go", "list", "-C", root, "-m", "-f", "{{.Version}}", "github.com/capstan-operator/capstan")
	bin := filepath.Join(e.work, "bin")
	cmd := e.command(context.Background(), "", "go", "install", "github.com/capstan-operator/capstan/cmd/capstan@"+version)
	cmd.Dir = e.work
	cmd.Env = append(cmd.Env, "GOBIN="+bin, "GOFLAGS=-mod=mod")
	if out, err := cmd.CombinedOutput(); err != nil {
		e.t.Fatalf("go install capstan@%s: %v\n%s", version, err, out)
	}
	return filepath.Join(bin, "capstan")
}
