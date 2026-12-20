# virtualclusters

A Kubernetes operator, built with [Capstan](https://capstan-operator.github.io/), that puts a small tenant API in front of [k3k](https://github.com/rancher/k3k).

A tenant writes three fields. They get a virtual cluster at their own hostname, on a certificate that is valid for that hostname. The operator makes every other k3k choice once, in the reconciler.

## Requirements

- k3k is installed on the host cluster. The operator does not install it. Target chart: 1.1.0.
- The Gateway API CRDs, with `TLSRoute` v1, are installed. The operator stops at startup without them, also in mode `ingress`.
- Mode `ingress`: an ingress controller whose passthrough a standard Ingress can request. Mode `gateway`: a Gateway API implementation and a Gateway with a `TLS` listener in `Passthrough` mode.

```bash
helm install k3k k3k/k3k --version 1.1.0 -n k3k-system --create-namespace
```

## A VirtualCluster

```yaml
apiVersion: virtualclusters.capstan-operator.github.io/v1
kind: VirtualCluster
metadata:
  name: alice
  namespace: tenants
spec:
  hostname: alice.virtualclusters.capstan-operator.github.io
  size: medium
  version: v1.32.1-k3s1
```

| Field | Rules |
|---|---|
| `spec.hostname` | One DNS label under the platform domain. It cannot change. |
| `spec.size` | `small`, `medium` or `large`. |
| `spec.version` | A K3s version. |

The API server enforces the hostname rules through the CRD schema, also while the operator is down.

The status shows `phase` (`Provisioning`, `Ready`, `Blocked` or `Failed`), `endpoint` and a `Ready` condition. The endpoint is set only when the phase is `Ready`.

## Exposure

The platform admin chooses how a tenant's API server is reached. A tenant never sees it. Both modes pass TLS through, because k3k terminates TLS in the virtual API server.

```yaml
apiVersion: virtualclusters.capstan-operator.github.io/v1
kind: VirtualClusterSettings
metadata:
  name: cluster
spec:
  exposure: gateway
  gateway:
    name: traefik
    namespace: traefik
    sectionName: passthrough
```

| Setting | Default |
|---|---|
| `exposure` (`ingress` or `gateway`) | `ingress` |
| `ingress.className` | `nginx` |
| `ingress.annotations` | `nginx.ingress.kubernetes.io/ssl-passthrough: "true"` |
| `gateway.name`, `gateway.namespace`, `gateway.sectionName` | none. `gateway.name` is required in mode `gateway`. |

- `ingress`: k3k creates the Ingress with the class and annotations of the settings.
- `gateway`: the operator applies one `TLSRoute` per VirtualCluster, with the Gateway of the settings as parent. A Gateway in another namespace needs `allowedRoutes` or a `ReferenceGrant`.

A change of the settings reconciles every VirtualCluster. A switch of `exposure` prunes the object of the other mode.

## What the operator does

- It applies one k3k `Cluster` with the same name and namespace, in shared mode, with the hostname as a TLS SAN.
- A `small` and a `medium` cluster get one server. A `large` cluster gets three.
- It refuses a hostname that another k3k `Cluster` already holds. The phase is `Blocked` and a `HostnameTaken` event says why.
- It reads the k3k phase and publishes it. A phase that is not reported yet is `Unknown`, not `False`.
- The k3k `Cluster` has an owner reference, so the garbage collector deletes it. The finalizer only announces the deletion.
- In mode `gateway` it applies one `TLSRoute` to the k3k server Service on port 443, and prunes it in mode `ingress`.
- The operator declares k3k `Cluster` and `TLSRoute` in `Options.Requires`. It writes no CRD for them and stops at startup when either is not served.

## Develop

```bash
capstan test
capstan fmt
capstan build --out=deploy
```

`capstan test` needs no cluster.

## End-to-end

```bash
go test -tags e2e ./tests/e2e -run 'TestExposure/traefik' -timeout 30m -v
```

The controller is `ingress-nginx`, `haproxy`, `traefik`, `envoy-gateway`, `istio` or `cilium`. Without the `-run` filter the test runs all six, one after the other. Each run makes its own kind cluster and kubeconfig, installs the pinned controller and k3k 1.1.0, runs the operator, sets the `VirtualClusterSettings` for the controller and creates a VirtualCluster. It passes when a TLS handshake with SNI `<hostname>` through the controller reaches the virtual API server on a certificate valid for `<hostname>`. The test needs `kind`, `helm`, `kubectl` and Docker. It deletes the kind cluster at the end, unless `E2E_KEEP=1`. The workflow `.github/workflows/e2e.yml` runs the six controllers on every pull request.

## Layout

```
api/v1/                  VirtualCluster and VirtualClusterSettings types and rules
api/k3k/                 the part of the k3k Cluster that the operator uses
api/gateway/             the part of the Gateway API TLSRoute that the operator uses
bootstrap/               Options(): the whole operator as data
controllers/virtualcluster/  reconcile, finalize and the k3k Cluster it builds
tests/                   tests.New(t), factories and feature tests
tests/e2e/                the end-to-end test, one file per controller
```
