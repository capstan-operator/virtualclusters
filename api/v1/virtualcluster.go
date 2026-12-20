package v1

import (
	"regexp"

	"k8s.io/apimachinery/pkg/runtime"

	"github.com/capstan-operator/capstan"
	"github.com/capstan-operator/capstan/schema"
)

const Domain = "virtualclusters.capstan-operator.github.io"

var hostnamePattern = `^[a-z0-9]([-a-z0-9]*[a-z0-9])?\.` + regexp.QuoteMeta(Domain) + `$`

type Size string

const (
	Small  Size = "small"
	Medium Size = "medium"
	Large  Size = "large"
)

// Servers is the number of k3k servers. Two servers have no quorum, three survive one loss.
func (s Size) Servers() int32 {
	if s == Large {
		return 3
	}

	return 1
}

func (s Size) Storage() string {
	switch s {
	case Large:
		return "10Gi"
	case Medium:
		return "5Gi"
	default:
		return "1Gi"
	}
}

type Phase string

const (
	Provisioning Phase = "Provisioning"
	Ready        Phase = "Ready"
	Blocked      Phase = "Blocked"
	Failed       Phase = "Failed"
)

// VirtualCluster is a virtual cluster at the hostname of a tenant.
type VirtualCluster struct {
	operator.Resource

	Spec   VirtualClusterSpec   `json:"spec,omitzero"`
	Status VirtualClusterStatus `json:"status,omitzero"`
}

func (v *VirtualCluster) DeepCopyObject() runtime.Object { return operator.Copy(v) }

// VirtualClusterSpec is the desired state of a VirtualCluster.
type VirtualClusterSpec struct {
	// Hostname is one DNS label under the platform domain. It cannot change, because its certificate is already issued.
	Hostname string `json:"hostname"`
	// Size is small, medium or large.
	Size Size `json:"size"`
	// Version is the K3s version, such as v1.32.1-k3s1.
	Version string `json:"version"`
}

// VirtualClusterStatus is the observed state of a VirtualCluster.
type VirtualClusterStatus struct {
	operator.Status

	// Phase is Provisioning, Ready, Blocked or Failed.
	Phase Phase `json:"phase,omitempty"`
	// Endpoint is the URL of the virtual API server. It is set only when the phase is Ready.
	Endpoint string `json:"endpoint,omitempty"`
}

func (s *VirtualClusterSpec) Rules() schema.Rules {
	return schema.For(s,
		schema.Field(&s.Hostname, schema.Required(), schema.Pattern(hostnamePattern), schema.Immutable()),
		schema.Field(&s.Size, schema.Required(), schema.In(Small, Medium, Large)),
		schema.Field(&s.Version, schema.Required(), schema.Min(1)),
	)
}

func (v *VirtualCluster) ShortNames() []string { return []string{"vc"} }

func (v *VirtualCluster) Columns() []operator.Column {
	return []operator.Column{
		{Name: "Hostname", JSONPath: ".spec.hostname"},
		{Name: "Size", JSONPath: ".spec.size"},
		{Name: "Phase", JSONPath: ".status.phase"},
		{Name: "Endpoint", JSONPath: ".status.endpoint"},
		operator.AgeColumn(),
	}
}
