// Package gateway holds the part of the gateway.networking.k8s.io/v1 TLSRoute that the operator uses.
package gateway

import (
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"

	"github.com/capstan-operator/capstan"
)

var GroupVersion = schema.GroupVersion{Group: "gateway.networking.k8s.io", Version: "v1"}

// TLSRoute declares only the fields the operator sets, so server-side apply leaves every other field to the Gateway API.
type TLSRoute struct {
	operator.Resource

	Spec TLSRouteSpec `json:"spec,omitzero"`
}

func (r *TLSRoute) DeepCopyObject() runtime.Object { return operator.Copy(r) }

type TLSRouteSpec struct {
	ParentRefs []ParentReference `json:"parentRefs,omitempty"`
	Hostnames  []string          `json:"hostnames,omitempty"`
	Rules      []TLSRouteRule    `json:"rules,omitempty"`
}

type ParentReference struct {
	Name        string `json:"name"`
	Namespace   string `json:"namespace,omitempty"`
	SectionName string `json:"sectionName,omitempty"`
}

type TLSRouteRule struct {
	BackendRefs []BackendReference `json:"backendRefs,omitempty"`
}

type BackendReference struct {
	Name string `json:"name"`
	Port int32  `json:"port"`
}
