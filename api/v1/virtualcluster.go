package v1

import (
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/capstan-operator/capstan"
	"github.com/capstan-operator/capstan/schema"
)

const ProfileAnnotation = Group + "/profile"

const hostnamePattern = `^[a-z0-9]([-a-z0-9]{0,61}[a-z0-9])?(\.[a-z0-9]([-a-z0-9]{0,61}[a-z0-9])?)*$`

const sharedNodesRule = "!has(self.mode) || self.mode != 'shared' || !has(self.nodes) || self.nodes == 1 || self.nodes == 3"

type Mode string

const (
	Shared  Mode = "shared"
	Virtual Mode = "virtual"
)

type Phase string

const (
	Provisioning Phase = "Provisioning"
	Ready        Phase = "Ready"
	Resizing     Phase = "Resizing"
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
	// Hostname is the DNS name of the virtual API server, such as alice.k8s.acme.com. It cannot change, because k3k issues the certificate once. It feeds the certificate, the Ingress or TLSRoute host and the endpoint.
	Hostname string `json:"hostname,omitempty"`
	// Version is the K3s version, such as v1.32.1-k3s1.
	Version string `json:"version,omitempty"`
	// Mode is shared or virtual. It cannot change.
	Mode Mode `json:"mode,omitempty"`
	// Nodes is 1, 2, 3 or 5. One server for 1 and 2, three servers for 3 and 5, the rest are agents. Shared mode takes 1 or 3.
	Nodes int32 `json:"nodes,omitempty"`
	// Storage is the persistent volume of each server.
	Storage Storage `json:"storage,omitzero"`
	// Expose is how the API server is reached.
	Expose Expose `json:"expose,omitzero"`
}

// Servers is the number of k3k servers. Two servers have no quorum, three survive one loss.
func (s VirtualClusterSpec) Servers() int32 {
	if s.Nodes >= 3 {
		return 3
	}

	return 1
}

func (s VirtualClusterSpec) Agents() int32 {
	if s.Mode == Shared {
		return 0
	}

	return s.Nodes - s.Servers()
}

// VirtualClusterStatus is the observed state of a VirtualCluster.
type VirtualClusterStatus struct {
	operator.Status

	// Phase is Provisioning, Ready, Resizing, Blocked or Failed.
	Phase Phase `json:"phase,omitempty"`
	// Endpoint is the URL of the virtual API server. It is set while the phase is Ready or Resizing.
	Endpoint string `json:"endpoint,omitempty"`
}

func (s *VirtualClusterSpec) Rules() schema.Rules {
	return schema.For(s,
		schema.Field(&s.Hostname, schema.Pattern(hostnamePattern), schema.Max(253), schema.Immutable()),
		schema.Field(&s.Version, schema.Semver().RequireVPrefix().Prerelease(`k3s[0-9]+`).NoBuild()),
		schema.Field(&s.Mode, schema.In(Shared, Virtual), schema.Immutable()),
		schema.Field(&s.Nodes, schema.In(1, 2, 3, 5)),
		schema.CEL(sharedNodesRule, "shared mode takes 1 or 3 nodes."),
		schema.CEL("!has(oldSelf.storage) || !has(self.storage) || (has(self.storage.class) == has(oldSelf.storage.class) && (!has(self.storage.class) || self.storage.class == oldSelf.storage.class))", "storage.class is immutable."),
	)
}

func (v *VirtualCluster) ShortNames() []string { return []string{"vc"} }

func (v *VirtualCluster) Columns() []operator.Column {
	return []operator.Column{
		{Name: "Hostname", JSONPath: ".spec.hostname"},
		{Name: "Mode", JSONPath: ".spec.mode"},
		{Name: "Nodes", JSONPath: ".spec.nodes"},
		{Name: "Phase", JSONPath: ".status.phase"},
		{Name: "Endpoint", JSONPath: ".status.endpoint"},
		operator.AgeColumn(),
	}
}
