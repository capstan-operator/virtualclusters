//go:build e2e

package e2e

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

const (
	group     = "virtualclusters.capstan-operator.github.io"
	namespace = "tenants"
	name      = "alice"
	hostname  = name + ".k8s.example.com"
)

type env struct {
	t          testing.TB
	controller controller
	cluster    string
	work       string
	kubeconfig string
	hostPort   int
	tools      string
	mode       string
	hostname   string
	nodes      int
}

func newEnv(t *testing.T, c controller, mode string, nodes int) *env {
	t.Helper()
	work := t.TempDir()
	return &env{
		t:          t,
		controller: c,
		cluster:    "virtualclusters-" + c.name + "-" + mode,
		mode:       mode,
		hostname:   hostname,
		nodes:      nodes,
		work:       work,
		kubeconfig: filepath.Join(work, "host.kubeconfig"),
		hostPort:   freePort(t),
	}
}

func (e *env) environ() []string {
	return append(os.Environ(),
		"KUBECONFIG="+e.kubeconfig,
		"HELM_CONFIG_HOME="+filepath.Join(e.work, "helm", "config"),
		"HELM_CACHE_HOME="+filepath.Join(e.work, "helm", "cache"),
		"HELM_DATA_HOME="+filepath.Join(e.work, "helm", "data"),
	)
}

func (e *env) command(ctx context.Context, stdin, program string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, program, args...)
	cmd.Env = e.environ()
	cmd.Stdin = strings.NewReader(stdin)
	return cmd
}

func (e *env) try(stdin, program string, args ...string) (string, error) {
	var stdout, stderr bytes.Buffer
	cmd := e.command(context.Background(), stdin, program, args...)
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return stdout.String(), fmt.Errorf("%s %s: %w\n%s", program, strings.Join(args, " "), err, stderr.String())
	}
	return strings.TrimSpace(stdout.String()), nil
}

func (e *env) must(stdin, program string, args ...string) string {
	e.t.Helper()
	out, err := e.try(stdin, program, args...)
	if err != nil {
		e.t.Fatal(err)
	}
	return out
}

func (e *env) kubectl(args ...string) string {
	e.t.Helper()
	return e.must("", "kubectl", args...)
}

func (e *env) apply(manifest string) {
	e.t.Helper()
	e.must(manifest, "kubectl", "apply", "--server-side", "--force-conflicts", "-f", "-")
}

func (e *env) helm(args ...string) {
	e.t.Helper()
	e.must("", "helm", args...)
}

func (e *env) helmRepo(repo, url string) {
	e.t.Helper()
	e.helm("repo", "add", repo, url)
	e.helm("repo", "update", repo)
}

func (e *env) step(format string, args ...any) {
	e.t.Logf("==> "+format, args...)
}

type background struct {
	cmd  *exec.Cmd
	done chan struct{}
}

func (e *env) start(logName, program string, args ...string) *background {
	e.t.Helper()
	return e.startIn("", logName, program, args...)
}

func (e *env) startIn(dir, logName, program string, args ...string) *background {
	e.t.Helper()
	logFile, err := os.Create(filepath.Join(e.work, logName+".log"))
	if err != nil {
		e.t.Fatal(err)
	}
	cmd := e.command(context.Background(), "", program, args...)
	cmd.Dir = dir
	cmd.Stdout, cmd.Stderr = logFile, logFile
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		e.t.Fatal(err)
	}
	b := &background{cmd: cmd, done: make(chan struct{})}
	go func() {
		_ = cmd.Wait()
		close(b.done)
	}()
	e.t.Cleanup(func() {
		b.stop()
		_ = logFile.Close()
		if e.t.Failed() {
			tail, _ := os.ReadFile(logFile.Name())
			e.t.Logf("%s log:\n%s", logName, lastLines(string(tail), 60))
		}
	})
	return b
}

func (b *background) stop() {
	_ = syscall.Kill(-b.cmd.Process.Pid, syscall.SIGKILL)
	<-b.done
}

func (b *background) running() bool {
	select {
	case <-b.done:
		return false
	default:
		return true
	}
}

func lastLines(text string, n int) string {
	lines := strings.Split(text, "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}

func eventually(t testing.TB, timeout time.Duration, what string, check func() error) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	var err error
	for {
		if err = check(); err == nil {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("%s: %v", what, err)
		}
		time.Sleep(3 * time.Second)
	}
}

func freePort(t testing.TB) int {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	return listener.Addr().(*net.TCPAddr).Port
}
