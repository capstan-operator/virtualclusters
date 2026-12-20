//go:build e2e

package e2e

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
)

const istioVersion = "1.32.2"

func init() {
	register(controller{
		name:       "istio",
		gatewayAPI: "v1.7.0",
		install:    installIstio,
		gateway:    &gatewayExposure{class: "istio", port: 443},
		expose:     endpoint{namespace: gatewayNamespace, service: fixedService(gatewayName + "-istio"), port: 443},
	})
}

func installIstio(e *env) {
	e.must("", downloadIstioctl(e), "install", "-y", "--set", "profile=minimal")
}

func downloadIstioctl(e *env) string {
	e.t.Helper()
	system := runtime.GOOS
	if system == "darwin" {
		system = "osx"
	}
	url := fmt.Sprintf("https://github.com/istio/istio/releases/download/%[1]s/istioctl-%[1]s-%[2]s-%[3]s.tar.gz",
		istioVersion, system, runtime.GOARCH)
	response, err := http.Get(url)
	if err != nil {
		e.t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		e.t.Fatalf("GET %s: %s", url, response.Status)
	}
	archive, err := gzip.NewReader(response.Body)
	if err != nil {
		e.t.Fatal(err)
	}
	reader := tar.NewReader(archive)
	path := filepath.Join(e.work, "istioctl")
	for {
		header, err := reader.Next()
		if err == io.EOF {
			e.t.Fatalf("%s holds no istioctl", url)
		}
		if err != nil {
			e.t.Fatal(err)
		}
		if filepath.Base(header.Name) != "istioctl" {
			continue
		}
		binary, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY, 0o755)
		if err != nil {
			e.t.Fatal(err)
		}
		if _, err := io.Copy(binary, reader); err != nil {
			e.t.Fatal(err)
		}
		if err := binary.Close(); err != nil {
			e.t.Fatal(err)
		}
		return path
	}
}
