//go:build e2e

package e2e

import (
	"net"
	"strconv"
	"time"
)

func (e *env) forward(target endpoint) int {
	e.t.Helper()
	service := target.service(e)
	e.step("port-forward to %s/%s", target.namespace, service)
	var port int
	eventually(e.t, 3*time.Minute, "port-forward to "+service, func() error {
		port = freePort(e.t)
		forward := e.start("port-forward", "kubectl", "-n", target.namespace, "port-forward",
			"svc/"+service, strconv.Itoa(port)+":"+strconv.Itoa(target.port))
		for range 10 {
			time.Sleep(time.Second)
			if !forward.running() {
				break
			}
			if conn, err := net.Dial("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port))); err == nil {
				return conn.Close()
			}
		}
		forward.stop()
		return net.ErrClosed
	})
	return port
}
