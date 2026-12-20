package virtualcluster

import (
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/capstan-operator/virtualclusters/api/gateway"
	"github.com/capstan-operator/virtualclusters/api/k3k"
	v1 "github.com/capstan-operator/virtualclusters/api/v1"
)

const virtualClusterLabel = "virtualclusters.capstan-operator.github.io/virtual-cluster"

func desired(virtualCluster *v1.VirtualCluster, existing *k3k.Cluster) []client.Object {
	objects := []client.Object{cluster(virtualCluster, existing)}
	if virtualCluster.Spec.Expose.Gateway != nil {
		objects = append(objects, route(virtualCluster, *virtualCluster.Spec.Expose.Gateway))
	}

	return objects
}

func cluster(virtualCluster *v1.VirtualCluster, existing *k3k.Cluster) *k3k.Cluster {
	spec := virtualCluster.Spec
	servers, agents := spec.Servers(), spec.Agents()

	cluster := &k3k.Cluster{
		Name:      virtualCluster.Name,
		Namespace: virtualCluster.Namespace,
		Labels:    map[string]string{virtualClusterLabel: virtualCluster.Name},
		Spec: k3k.ClusterSpec{
			Mode:    k3k.Mode(spec.Mode),
			Servers: &servers,
			Agents:  &agents,
			Version: spec.Version,
			TLSSANs: []string{spec.Hostname},
			Persistence: &k3k.Persistence{
				Type:               k3k.Dynamic,
				StorageRequestSize: requestSize(spec, existing),
			},
		},
	}
	if spec.Storage.Class != "" {
		cluster.Spec.Persistence.StorageClassName = &spec.Storage.Class
	}
	if ingress := spec.Expose.Ingress; ingress != nil {
		cluster.Spec.Expose = &k3k.Expose{Ingress: &k3k.Ingress{
			IngressClassName: ingress.ClassName,
			Annotations:      ingress.Annotations,
		}}
	}

	return cluster
}

func requestSize(spec v1.VirtualClusterSpec, existing *k3k.Cluster) string {
	if existing != nil && existing.Spec.Persistence != nil && existing.Spec.Persistence.StorageRequestSize != "" {
		return existing.Spec.Persistence.StorageRequestSize
	}

	return spec.Storage.Size.String()
}

func route(virtualCluster *v1.VirtualCluster, gw v1.GatewayExpose) *gateway.TLSRoute {
	return &gateway.TLSRoute{
		Name:      virtualCluster.Name,
		Namespace: virtualCluster.Namespace,
		Labels:    map[string]string{virtualClusterLabel: virtualCluster.Name},
		Spec: gateway.TLSRouteSpec{
			ParentRefs: []gateway.ParentReference{{Name: gw.Name, Namespace: gw.Namespace, SectionName: gw.SectionName}},
			Hostnames:  []string{virtualCluster.Spec.Hostname},
			Rules: []gateway.TLSRouteRule{{
				BackendRefs: []gateway.BackendReference{{Name: k3k.ServiceName(virtualCluster.Name), Port: k3k.ServicePort}},
			}},
		},
	}
}
