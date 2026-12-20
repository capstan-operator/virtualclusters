package virtualcluster

import (
	"fmt"

	corev1 "k8s.io/api/core/v1"

	"github.com/capstan-operator/capstan"

	"github.com/capstan-operator/virtualclusters/api/k3k"
	v1 "github.com/capstan-operator/virtualclusters/api/v1"
)

func serverClaims(r *operator.Request, virtualCluster *v1.VirtualCluster) ([]*corev1.PersistentVolumeClaim, error) {
	var claims []*corev1.PersistentVolumeClaim
	for _, name := range k3k.ServerClaimNames(virtualCluster.Name, virtualCluster.Spec.Servers()) {
		claim, err := r.Get[corev1.PersistentVolumeClaim](name)
		if err != nil {
			return nil, err
		}
		if claim != nil {
			claims = append(claims, claim)
		}
	}

	return claims, nil
}

func smallerThan(claims []*corev1.PersistentVolumeClaim, virtualCluster *v1.VirtualCluster) []*corev1.PersistentVolumeClaim {
	var small []*corev1.PersistentVolumeClaim
	for _, claim := range claims {
		if requested := claim.Spec.Resources.Requests[corev1.ResourceStorage]; requested.Cmp(virtualCluster.Spec.Storage.Size) < 0 {
			small = append(small, claim)
		}
	}

	return small
}

func grown(claims []*corev1.PersistentVolumeClaim, virtualCluster *v1.VirtualCluster) []*corev1.PersistentVolumeClaim {
	var patches []*corev1.PersistentVolumeClaim
	for _, claim := range smallerThan(claims, virtualCluster) {
		patches = append(patches, &corev1.PersistentVolumeClaim{
			Name:      claim.Name,
			Namespace: claim.Namespace,
			Spec: corev1.PersistentVolumeClaimSpec{
				Resources: corev1.VolumeResourceRequirements{
					Requests: corev1.ResourceList{corev1.ResourceStorage: virtualCluster.Spec.Storage.Size},
				},
			},
		})
	}

	return patches
}

func resizing(claims []*corev1.PersistentVolumeClaim, virtualCluster *v1.VirtualCluster) string {
	for _, claim := range claims {
		requested := claim.Spec.Resources.Requests[corev1.ResourceStorage]
		capacity, bound := claim.Status.Capacity[corev1.ResourceStorage]
		if requested.Cmp(virtualCluster.Spec.Storage.Size) < 0 || bound && capacity.Cmp(virtualCluster.Spec.Storage.Size) < 0 {
			return fmt.Sprintf("%s is growing to %s.", claim.Name, virtualCluster.Spec.Storage.Size.String())
		}
	}

	return ""
}
