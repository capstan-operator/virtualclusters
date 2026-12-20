package virtualcluster

import (
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/capstan-operator/virtualclusters/api/gateway"
	"github.com/capstan-operator/virtualclusters/api/k3k"
	v1 "github.com/capstan-operator/virtualclusters/api/v1"
)

const virtualClusterLabel = "virtualclusters.capstan-operator.github.io/virtual-cluster"

func desired(virtualCluster *v1.VirtualCluster, settings *v1.VirtualClusterSettings) []client.Object {
	objects := []client.Object{cluster(virtualCluster, settings.Spec)}
	if settings.Spec.Exposure == v1.ExposureGateway {
		objects = append(objects, route(virtualCluster, settings.Spec.Gateway))
	}

	return objects
}

func cluster(virtualCluster *v1.VirtualCluster, settings v1.VirtualClusterSettingsSpec) *k3k.Cluster {
	spec := virtualCluster.Spec
	servers, agents := spec.Size.Servers(), int32(0)

	cluster := &k3k.Cluster{
		Name:      virtualCluster.Name,
		Namespace: virtualCluster.Namespace,
		Labels:    map[string]string{virtualClusterLabel: virtualCluster.Name},
		Spec: k3k.ClusterSpec{
			Mode:    k3k.Shared,
			Servers: &servers,
			Agents:  &agents,
			Version: spec.Version,
			TLSSANs: []string{spec.Hostname},
			Persistence: &k3k.Persistence{
				Type:               k3k.Dynamic,
				StorageRequestSize: spec.Size.Storage(),
			},
		},
	}
	if settings.Exposure != v1.ExposureGateway {
		cluster.Spec.Expose = &k3k.Expose{Ingress: &k3k.Ingress{
			IngressClassName: settings.Ingress.ClassName,
			Annotations:      settings.Ingress.Annotations,
		}}
	}

	return cluster
}

func route(virtualCluster *v1.VirtualCluster, settings v1.GatewaySettings) *gateway.TLSRoute {
	return &gateway.TLSRoute{
		Name:      virtualCluster.Name,
		Namespace: virtualCluster.Namespace,
		Labels:    map[string]string{virtualClusterLabel: virtualCluster.Name},
		Spec: gateway.TLSRouteSpec{
			ParentRefs: []gateway.ParentReference{{Name: settings.Name, Namespace: settings.Namespace, SectionName: settings.SectionName}},
			Hostnames:  []string{virtualCluster.Spec.Hostname},
			Rules: []gateway.TLSRouteRule{{
				BackendRefs: []gateway.BackendReference{{Name: k3k.ServiceName(virtualCluster.Name), Port: k3k.ServicePort}},
			}},
		},
	}
}
