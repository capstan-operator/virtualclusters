package v1

import (
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/capstan-operator/capstan"
	"github.com/capstan-operator/capstan/schema"
)

// VirtualClusterProfile holds values for the fields that a VirtualCluster leaves empty. A VirtualCluster picks it with an annotation.
type VirtualClusterProfile struct {
	operator.Resource

	Spec VirtualClusterProfileSpec `json:"spec,omitzero"`
}

func (v *VirtualClusterProfile) DeepCopyObject() runtime.Object { return operator.Copy(v) }

func (v *VirtualClusterProfile) Scope() operator.Scope { return operator.ClusterScoped }

func (v *VirtualClusterProfile) ShortNames() []string { return []string{"vcp"} }

// VirtualClusterProfileSpec has the fields of a VirtualClusterSpec, except the hostname. Every field is optional.
type VirtualClusterProfileSpec struct {
	// Version is the K3s version, such as v1.32.1-k3s1.
	Version string `json:"version,omitempty"`
	// Mode is shared or virtual.
	Mode Mode `json:"mode,omitempty"`
	// Nodes is 1, 2, 3 or 5.
	Nodes int32 `json:"nodes,omitempty"`
	// Storage is the persistent volume of each server.
	Storage Storage `json:"storage,omitzero"`
	// Expose is how the API server is reached.
	Expose Expose `json:"expose,omitzero"`
}

func (s *VirtualClusterProfileSpec) Rules() schema.Rules {
	return schema.For(s,
		schema.Field(&s.Version, schema.Semver().RequireVPrefix().Prerelease(`k3s[0-9]+`).NoBuild()),
		schema.Field(&s.Mode, schema.In(Shared, Virtual)),
		schema.Field(&s.Nodes, schema.In(1, 2, 3, 5)),
		schema.CEL(sharedNodesRule, "shared mode takes 1 or 3 nodes."),
	)
}
