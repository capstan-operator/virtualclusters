//go:build e2e

package e2e

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"fmt"
	"net"
	"strconv"
	"time"

	"k8s.io/client-go/tools/clientcmd"
)

func (e *env) reachVirtualAPIServer() {
	e.t.Helper()
	address := e.address()
	e.step("the virtual API server answers through %s with SNI %s", address, e.hostname)
	roots := e.virtualClusterRoots()
	eventually(e.t, 6*time.Minute, "the virtual API server through "+e.controller.name, func() error {
		return handshake(address, e.hostname, roots)
	})
}

func (e *env) address() string {
	e.t.Helper()
	port := e.hostPort
	if !e.controller.direct {
		port = e.forward(e.controller.expose)
	}
	return net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
}

func (e *env) virtualClusterRoots() *x509.CertPool {
	e.t.Helper()
	encoded := e.kubectl("-n", namespace, "get", "secret", "k3k-"+name+"-kubeconfig", "-o", `jsonpath={.data.kubeconfig\.yaml}`)
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		e.t.Fatal(err)
	}
	config, err := clientcmd.Load(raw)
	if err != nil {
		e.t.Fatal(err)
	}
	roots := x509.NewCertPool()
	for _, cluster := range config.Clusters {
		roots.AppendCertsFromPEM(cluster.CertificateAuthorityData)
	}
	return roots
}

func handshake(address, hostname string, roots *x509.CertPool) error {
	dialer := &net.Dialer{Timeout: 10 * time.Second}
	conn, err := tls.DialWithDialer(dialer, "tcp", address, &tls.Config{ServerName: hostname, RootCAs: roots})
	if err != nil {
		return fmt.Errorf("TLS to %s with SNI %s: %w", address, hostname, err)
	}
	return conn.Close()
}
