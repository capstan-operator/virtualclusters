# virtualclusters

A Kubernetes operator that gives each tenant a virtual Kubernetes cluster, through [k3k](https://github.com/rancher/k3k). It is built with [Capstan](https://capstan-operator.github.io/).

A tenant writes one `VirtualCluster`. The operator creates the k3k `Cluster`, the exposure, and a certificate that is valid for the tenant's hostname.

## Requirements

- k3k 1.1.0 on the host cluster. The operator does not install it.
- The Gateway API CRDs, with `TLSRoute` v1. The operator stops at startup without them, also when you use an Ingress.
- An ingress controller or a Gateway API implementation that passes TLS through. k3k terminates TLS in the virtual API server, so the controller must not.

## Install

Install k3k.

```bash
helm repo add k3k https://rancher.github.io/k3k
helm install k3k k3k/k3k --version 1.1.0 -n k3k-system --create-namespace
```

Install the Gateway API CRDs.

```bash
kubectl apply --server-side -f https://github.com/kubernetes-sigs/gateway-api/releases/download/v1.7.0/standard-install.yaml
```

Install the operator from the OCI chart.

```bash
helm install virtualclusters oci://ghcr.io/capstan-operator/charts/virtualclusters \
  --namespace virtualclusters --create-namespace
```

The image is `ghcr.io/capstan-operator/virtualclusters`, for `linux/amd64` and `linux/arm64`. The chart runs two replicas, because the operator serves its own webhooks. Values: `image.*`, `replicaCount`, `resources`, `podAnnotations`, `imagePullSecrets`, `nodeSelector`, `tolerations`, `affinity` and `extraEnv`.

Helm installs the CRDs once and never upgrades them. After each chart upgrade, apply them again.

```bash
helm show crds oci://ghcr.io/capstan-operator/charts/virtualclusters --version <version> \
  | kubectl apply --server-side -f -
```

## Quick start

A tenant asks for a cluster.

```yaml
apiVersion: virtualclusters.capstan-operator.github.io/v1
kind: VirtualCluster
metadata:
  name: alice
  namespace: tenants
spec:
  hostname: alice.k8s.acme.com
  version: v1.32.1-k3s1
  mode: shared
  nodes: 1
  storage:
    size: 5Gi
  expose:
    ingress:
      className: nginx
      annotations:
        nginx.ingress.kubernetes.io/ssl-passthrough: "true"
```

Wait until it is ready.

```bash
kubectl -n tenants wait virtualcluster/alice --for=jsonpath='{.status.phase}'=Ready --timeout=10m
```

k3k writes the kubeconfig into the Secret `k3k-<name>-kubeconfig`, under the key `kubeconfig.yaml`.

```bash
kubectl -n tenants get secret k3k-alice-kubeconfig -o jsonpath='{.data.kubeconfig\.yaml}' | base64 -d > alice.kubeconfig
```

Point DNS for `alice.k8s.acme.com` at your ingress or gateway. Then connect.

```bash
kubectl --kubeconfig alice.kubeconfig get nodes
```

Check the `server` field of the kubeconfig. To reach the cluster through its hostname, set it to `https://alice.k8s.acme.com`.

## Fields

| Field | Rules |
|---|---|
| `spec.hostname` | An RFC 1123 DNS name, such as `alice.k8s.acme.com`. It cannot change, because k3k does not reissue the certificate for a new name. It feeds the certificate SANs, the Ingress host or TLSRoute hostname, and `status.endpoint`. |
| `spec.version` | A K3s version. |
| `spec.mode` | `shared` or `virtual`. It cannot change. |
| `spec.nodes` | `1`, `2`, `3` or `5`. It can change. Shared mode takes `1` or `3`. |
| `spec.storage.class` | A StorageClass. Optional. Left out, the default StorageClass is used. It cannot change. |
| `spec.storage.size` | A quantity such as `5Gi`. It can grow. It never shrinks. |
| `spec.expose` | Exactly one of `ingress` or `gateway`. |
| `spec.expose.ingress` | `className` is required. `annotations` is optional, for controllers that need none. |
| `spec.expose.gateway` | `name` and `namespace` are required. `sectionName` is optional. Left out, the route attaches to every matching listener. |

The nodes become k3k servers and agents.

| `nodes` | Servers | Agents |
|---|---|---|
| 1 | 1 | 0 |
| 2 | 1 | 1 |
| 3 | 3 | 0 |
| 5 | 3 | 2 |

Shared mode has no agents. Two servers have no quorum, so the operator never picks two.

On create and on update, every field must be set, except `storage.class`, `expose.ingress.annotations` and `expose.gateway.sectionName`. The operator refuses the object and names the missing fields. Use a profile to avoid repeating the same values.

## VirtualClusterProfile

A `VirtualClusterProfile` object holds the values that a tenant leaves out. It is cluster-scoped. It has the same fields as a VirtualCluster, except `hostname`, and every field is optional.

```yaml
apiVersion: virtualclusters.capstan-operator.github.io/v1
kind: VirtualClusterProfile
metadata:
  name: platform
spec:
  version: v1.32.1-k3s1
  mode: shared
  nodes: 1
  storage:
    size: 5Gi
  expose:
    gateway:
      name: platform
      namespace: gateway-system
      sectionName: passthrough
```

A tenant picks it with an annotation.

```yaml
apiVersion: virtualclusters.capstan-operator.github.io/v1
kind: VirtualCluster
metadata:
  name: alice
  namespace: tenants
  annotations:
    virtualclusters.capstan-operator.github.io/profile: platform
spec:
  hostname: alice.k8s.acme.com
```

The rules are short.

- The operator fills empty fields only. It never overwrites a field the tenant set.
- It copies the values on create. A later change of the profile does not reach existing clusters.
- A tenant who sets `expose.gateway` never gets the `expose.ingress` of the profile.
- An annotation that names a missing object refuses the VirtualCluster with `VirtualClusterProfile <name> not found`.
- No annotation means no profile applied.

Different tenants can use different profile objects.

## Exposure

Both ways pass TLS through. The tenant chooses in `spec.expose`, or takes it from the profile.

With `ingress`, k3k creates the Ingress. The annotations must ask the controller for passthrough.

| Controller | `className` | Annotation |
|---|---|---|
| ingress-nginx | `nginx` | `nginx.ingress.kubernetes.io/ssl-passthrough: "true"` |
| HAProxy | `haproxy` | `haproxy.org/ssl-passthrough: "true"` |

ingress-nginx also needs the controller flag `--enable-ssl-passthrough`.

```yaml
spec:
  expose:
    ingress:
      className: haproxy
      annotations:
        haproxy.org/ssl-passthrough: "true"
```

With `gateway`, the operator creates one `TLSRoute` for the VirtualCluster. The Gateway needs a `TLS` listener in `Passthrough` mode.

| Controller | Gateway class used in the e2e tests |
|---|---|
| Traefik | `traefik` |
| Envoy Gateway | `eg` |
| Istio | `istio` |
| Cilium | `cilium` |

```yaml
apiVersion: gateway.networking.k8s.io/v1
kind: Gateway
metadata:
  name: platform
  namespace: gateway-system
spec:
  gatewayClassName: traefik
  listeners:
    - name: passthrough
      protocol: TLS
      port: 443
      tls:
        mode: Passthrough
      allowedRoutes:
        namespaces:
          from: All
        kinds:
          - kind: TLSRoute
```

```yaml
spec:
  expose:
    gateway:
      name: platform
      namespace: gateway-system
      sectionName: passthrough
```

A change from one to the other prunes the object of the first.

## Storage growth

`storage.size` can grow. It can never shrink.

```yaml
spec:
  storage:
    size: 20Gi
```

The webhook accepts a larger size only when the StorageClass allows expansion (`allowVolumeExpansion: true`). The StorageClass is `storage.class`. When that is empty, it is the default StorageClass, the one with the annotation `storageclass.kubernetes.io/is-default-class: "true"`. The webhook refuses a smaller size.

k3k does not let you change its own `storageRequestSize`. So the operator keeps that value at its creation size. It raises the claim of every server instead. On each reconcile it patches every server PVC that is below `storage.size`, so a server that you add later gets the new size too. While a claim has less capacity than `storage.size`, the phase is `Resizing`.

kind's `local-path` StorageClass cannot expand. A size increase on kind is refused.

## Status

| Field | Meaning |
|---|---|
| `status.phase` | `Provisioning`, `Ready`, `Resizing`, `Blocked` or `Failed`. |
| `status.endpoint` | `https://<hostname>`. Set while the phase is `Ready` or `Resizing`. |
| condition `Ready` | `True`, `False` or `Unknown`, with a reason and a message. |

| Phase | Meaning |
|---|---|
| `Provisioning` | k3k has not finished, has not reported a phase, or reported `Failed` while its server pods are still starting. |
| `Ready` | The virtual API server serves. |
| `Resizing` | The server volumes grow to `storage.size`. |
| `Blocked` | Another VirtualCluster, or a k3k `Cluster` that no VirtualCluster owns, already holds the hostname. The oldest VirtualCluster wins, and namespace and name break a tie. A `HostnameTaken` event says which. |
| `Failed` | k3k reports `Failed` and a server pod cannot start (`ServerNotStarting`), 15 minutes passed since its `Cluster` was created and no server pod runs, or every server pod has run for 2 minutes. |

The k3k `Cluster` has an owner reference, so deleting the VirtualCluster deletes it.

## Development

Install [mise](https://mise.jdx.dev/), then run:

```sh
mise install
```

This installs Go, golangci-lint, pre-commit, helm and kubeconform, and sets up the git hooks. Commits run the format, vet, tidy, fix and lint checks. Pushes run the tests, then the chart checks.

```bash
capstan test
capstan fmt
capstan build --out=deploy
```

`capstan test` needs no cluster.

The end-to-end tests run on kind with the real k3k. They need `kind`, `helm`, `kubectl` and Docker.

```bash
go test -tags e2e ./tests/e2e -run 'TestExposure/traefik$' -timeout 30m -v
```

The controller is `ingress-nginx`, `haproxy`, `traefik`, `envoy-gateway`, `istio` or `cilium`. One more test runs mode `virtual` with two nodes on Envoy Gateway.

```bash
go test -tags e2e ./tests/e2e -run 'TestVirtualMode$' -timeout 30m -v
```

Each run makes its own kind cluster and deletes it at the end, unless `E2E_KEEP=1`. A run passes when a TLS handshake with SNI `<hostname>` reaches the virtual API server on a certificate that is valid for it, and a larger `storage.size` is refused. The workflow `.github/workflows/e2e.yml` runs all seven on every push. A pull request from someone else runs them only after you add the `e2e` label. You can also start it by hand.

## Layout

```
api/v1/                      VirtualCluster and VirtualClusterProfile
api/k3k/                     the part of the k3k Cluster that the operator uses
api/gateway/                 the part of the Gateway API TLSRoute that the operator uses
bootstrap/                   Options(): the whole operator as data
controllers/virtualcluster/  reconcile, webhooks and the objects it builds
tests/                       tests.New(t), factories and feature tests
tests/e2e/                   the end-to-end tests, one file per controller
```

## License

MIT, Copyright (c) 2026 Bruno Bernard. See [LICENSE.md](LICENSE.md).
