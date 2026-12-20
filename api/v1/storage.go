package v1

import (
	"k8s.io/apimachinery/pkg/api/resource"
)

// Storage is the persistent volume of each server of a virtual cluster.
type Storage struct {
	// Class is the StorageClass. Left out, the default StorageClass of the cluster is used. It cannot change.
	Class string `json:"class,omitempty"`
	// Size is the size of the volume of each server. It can grow, never shrink, and only when the StorageClass allows expansion.
	Size resource.Quantity `json:"size,omitzero"`
}
