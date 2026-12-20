// Package k3k holds the part of the k3k.io/v1beta1 Cluster that the operator uses.
package k3k

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"

	"github.com/capstan-operator/capstan"
)

var GroupVersion = schema.GroupVersion{Group: "k3k.io", Version: "v1beta1"}

type Mode string

const (
	Shared  Mode = "shared"
	Virtual Mode = "virtual"
)

type PersistenceType string

const Dynamic PersistenceType = "dynamic"

// Cluster declares only the fields the operator sets, so server-side apply leaves every other field to k3k.
type Cluster struct {
	operator.Resource

	Spec   ClusterSpec   `json:"spec,omitzero"`
	Status ClusterStatus `json:"status,omitzero"`
}

func (c *Cluster) DeepCopyObject() runtime.Object { return operator.Copy(c) }

type ClusterSpec struct {
	Mode        Mode         `json:"mode,omitempty"`
	Servers     *int32       `json:"servers,omitempty"`
	Agents      *int32       `json:"agents,omitempty"`
	Version     string       `json:"version,omitempty"`
	TLSSANs     []string     `json:"tlsSANs,omitempty"`
	Expose      *Expose      `json:"expose,omitempty"`
	Persistence *Persistence `json:"persistence,omitempty"`
}

type Expose struct {
	Ingress *Ingress `json:"ingress,omitempty"`
}

type Ingress struct {
	IngressClassName string            `json:"ingressClassName,omitempty"`
	Annotations      map[string]string `json:"annotations,omitempty"`
}

type Persistence struct {
	Type               PersistenceType `json:"type,omitempty"`
	StorageClassName   *string         `json:"storageClassName,omitempty"`
	StorageRequestSize string          `json:"storageRequestSize,omitempty"`
}

type ClusterStatus struct {
	Phase      string             `json:"phase,omitempty"`
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// ServicePort is the port of the server Service that reaches the K3s API server.
const ServicePort int32 = 443

// ServiceName is the name of the server Service that k3k creates for a cluster.
func ServiceName(cluster string) string {
	return safeName("k3k", cluster, "service")
}

func safeName(parts ...string) string {
	full := strings.Join(parts, "-")
	if len(full) < 64 {
		return full
	}

	sum := sha256.Sum256([]byte(full))
	digest := hex.EncodeToString(sum[:])
	if last := full[56]; 'a' <= last && last <= 'z' || '0' <= last && last <= '9' {
		return full[:57] + "-" + digest[:5]
	}

	return full[:56] + "-" + digest[:6]
}

// ServerClaimPrefix is the name of the volumeClaimTemplate of the server StatefulSet.
const ServerClaimPrefix = "varlibrancherk3s"

// ServerClaimNames are the names of the PVCs of the first servers of a cluster, one for each ordinal.
func ServerClaimNames(cluster string, servers int32) []string {
	set := safeName("k3k", cluster, "server")
	names := make([]string, 0, servers)
	for ordinal := range servers {
		names = append(names, fmt.Sprintf("%s-%s-%d", ServerClaimPrefix, set, ordinal))
	}

	return names
}
