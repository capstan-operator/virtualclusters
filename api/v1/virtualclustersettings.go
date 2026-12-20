package v1

import (
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/capstan-operator/capstan"
	"github.com/capstan-operator/capstan/schema"
)

type Exposure string

const (
	ExposureIngress Exposure = "ingress"
	ExposureGateway Exposure = "gateway"
)

// VirtualClusterSettings holds how the operator exposes the API server of every virtual cluster. An admin changes it while the operator runs.
type VirtualClusterSettings struct {
	operator.Resource

	Spec VirtualClusterSettingsSpec `json:"spec"`
}

func (v *VirtualClusterSettings) DeepCopyObject() runtime.Object { return operator.Copy(v) }

func (v *VirtualClusterSettings) Scope() operator.Scope { return operator.ClusterScoped }

func (v *VirtualClusterSettings) Singleton() string { return "cluster" }

// VirtualClusterSettingsSpec is the desired state of a VirtualClusterSettings.
type VirtualClusterSettingsSpec struct {
	// Exposure is how a tenant's API server is reached: through an Ingress, or through a Gateway API TLSRoute. Both pass TLS through.
	Exposure Exposure `json:"exposure,omitzero"`
	// Ingress applies when exposure is ingress.
	Ingress IngressSettings `json:"ingress,omitzero"`
	// Gateway applies when exposure is gateway.
	Gateway GatewaySettings `json:"gateway,omitzero"`
}

// IngressSettings is the class and the annotations of the Ingress that k3k creates.
type IngressSettings struct {
	// ClassName is the IngressClass of the Ingress.
	ClassName string `json:"className,omitzero"`
	// Annotations are copied onto the Ingress. They must ask the controller for TLS passthrough. Left out, they are nginx.ingress.kubernetes.io/ssl-passthrough: "true".
	Annotations map[string]string `json:"annotations,omitempty"`
}

// GatewaySettings is the Gateway that every TLSRoute attaches to.
type GatewaySettings struct {
	// Name is the Gateway. It is required when exposure is gateway.
	Name string `json:"name,omitempty"`
	// Namespace is the namespace of the Gateway. Without it, the Gateway is in the namespace of the route.
	Namespace string `json:"namespace,omitempty"`
	// SectionName is the TLS listener, in Passthrough mode, on the Gateway.
	SectionName string `json:"sectionName,omitempty"`
}

func (s *VirtualClusterSettingsSpec) Rules() schema.Rules {
	return schema.For(s,
		schema.Field(&s.Exposure, schema.Default(string(ExposureIngress)), schema.In(ExposureIngress, ExposureGateway)),
		schema.CEL("self.exposure != 'gateway' || (has(self.gateway) && has(self.gateway.name) && self.gateway.name != '')", "gateway.name is required when exposure is gateway."),
	)
}

func (s *IngressSettings) Rules() schema.Rules {
	return schema.For(s,
		schema.Field(&s.ClassName, schema.Default("nginx")),
		schema.Field(&s.Annotations, schema.Default(map[string]string{"nginx.ingress.kubernetes.io/ssl-passthrough": "true"})),
	)
}
