package v1

import (
	"maps"

	"github.com/capstan-operator/capstan/schema"
)

// Expose is how the API server of a virtual cluster is reached. Set exactly one of ingress and gateway. Both pass TLS through.
type Expose struct {
	// Ingress makes k3k create an Ingress.
	Ingress *IngressExpose `json:"ingress,omitempty"`
	// Gateway makes the operator create a Gateway API TLSRoute.
	Gateway *GatewayExpose `json:"gateway,omitempty"`
}

// IngressExpose is the class and the annotations of the Ingress that k3k creates.
type IngressExpose struct {
	// ClassName is the IngressClass of the Ingress.
	ClassName string `json:"className,omitempty"`
	// Annotations are copied onto the Ingress. They must ask the controller for TLS passthrough.
	Annotations map[string]string `json:"annotations,omitempty"`
}

// GatewayExpose is the Gateway that the TLSRoute attaches to.
type GatewayExpose struct {
	// Name is the Gateway.
	Name string `json:"name,omitempty"`
	// Namespace is the namespace of the Gateway.
	Namespace string `json:"namespace,omitempty"`
	// SectionName is the TLS listener, in Passthrough mode, on the Gateway.
	SectionName string `json:"sectionName,omitempty"`
}

func (e *Expose) Rules() schema.Rules {
	return schema.For(e,
		schema.CEL("has(self.ingress) != has(self.gateway)", "set exactly one of ingress and gateway."),
	)
}

func (i *IngressExpose) Copy() *IngressExpose {
	if i == nil {
		return nil
	}
	copied := *i
	copied.Annotations = maps.Clone(i.Annotations)

	return &copied
}

func (g *GatewayExpose) Copy() *GatewayExpose {
	if g == nil {
		return nil
	}
	copied := *g

	return &copied
}
