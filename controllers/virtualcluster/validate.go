package virtualcluster

import (
	"fmt"
	"strings"

	corev1 "k8s.io/api/core/v1"
	storagev1 "k8s.io/api/storage/v1"

	"github.com/capstan-operator/capstan"

	"github.com/capstan-operator/virtualclusters/api/k3k"
	v1 "github.com/capstan-operator/virtualclusters/api/v1"
)

const defaultClassAnnotation = "storageclass.kubernetes.io/is-default-class"

// RequireProfile refuses a new VirtualCluster whose profile annotation names a missing VirtualClusterProfile.
func RequireProfile(r *operator.Request, virtualCluster, old *v1.VirtualCluster) error {
	name := virtualCluster.Annotations[v1.ProfileAnnotation]
	if name == "" || r.Exists[v1.VirtualClusterProfile](name) {
		return nil
	}

	return operator.Invalid("metadata.annotations", "VirtualClusterProfile %s not found", name)
}

// RequireFields refuses a VirtualCluster that leaves a field empty, except storage.class.
func RequireFields(r *operator.Request, virtualCluster, old *v1.VirtualCluster) error {
	missing := missingFields(virtualCluster.Spec)
	if len(missing) == 0 {
		return nil
	}

	return operator.Invalid("spec", "missing fields: %s", strings.Join(missing, ", "))
}

func missingFields(spec v1.VirtualClusterSpec) []string {
	var missing []string
	require := func(path string, set bool) {
		if !set {
			missing = append(missing, path)
		}
	}

	require("hostname", spec.Hostname != "")
	require("version", spec.Version != "")
	require("mode", spec.Mode != "")
	require("nodes", spec.Nodes != 0)
	require("storage.size", !spec.Storage.Size.IsZero())

	ingress, gateway := spec.Expose.Ingress, spec.Expose.Gateway
	switch {
	case ingress == nil && gateway == nil:
		require("expose", false)
	case ingress != nil:
		require("expose.ingress.className", ingress.ClassName != "")
	case gateway != nil:
		require("expose.gateway.name", gateway.Name != "")
		require("expose.gateway.namespace", gateway.Namespace != "")
	}

	return missing
}

// LimitStorageGrowth refuses a smaller storage.size, and a larger one when the StorageClass does not allow expansion.
func LimitStorageGrowth(r *operator.Request, virtualCluster, old *v1.VirtualCluster) error {
	switch virtualCluster.Spec.Storage.Size.Cmp(old.Spec.Storage.Size) {
	case 0:
		return nil
	case -1:
		return operator.Invalid("spec.storage.size", "cannot shrink from %s to %s", old.Spec.Storage.Size.String(), virtualCluster.Spec.Storage.Size.String())
	}

	class, err := storageClassOf(r, virtualCluster)
	if err != nil {
		return operator.Invalid("spec.storage.size", "%s", err)
	}
	if class.AllowVolumeExpansion == nil || !*class.AllowVolumeExpansion {
		return operator.Invalid("spec.storage.size", "StorageClass %s does not allow volume expansion", class.Name)
	}

	return nil
}

func storageClassOf(r *operator.Request, virtualCluster *v1.VirtualCluster) (*storagev1.StorageClass, error) {
	name, err := boundClassName(r, virtualCluster)
	if err != nil {
		return nil, err
	}
	if name == "" {
		name = virtualCluster.Spec.Storage.Class
	}
	if name != "" {
		class, err := r.Get[storagev1.StorageClass](name)
		if err != nil {
			return nil, err
		}
		if class == nil {
			return nil, fmt.Errorf("StorageClass %s not found", name)
		}

		return class, nil
	}

	classes, err := r.List[storagev1.StorageClass](nil, operator.InAllNamespaces())
	if err != nil {
		return nil, err
	}
	for _, class := range classes {
		if class.Annotations[defaultClassAnnotation] == "true" {
			return class, nil
		}
	}

	return nil, fmt.Errorf("no storage.class is set and the cluster has no default StorageClass")
}

func boundClassName(r *operator.Request, virtualCluster *v1.VirtualCluster) (string, error) {
	claim, err := r.Get[corev1.PersistentVolumeClaim](k3k.ServerClaimNames(virtualCluster.Name, 1)[0])
	if err != nil || claim == nil || claim.Spec.StorageClassName == nil {
		return "", err
	}

	return *claim.Spec.StorageClassName, nil
}
