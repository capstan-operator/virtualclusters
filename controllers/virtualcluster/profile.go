package virtualcluster

import (
	"github.com/capstan-operator/capstan"

	v1 "github.com/capstan-operator/virtualclusters/api/v1"
)

// ApplyProfile copies the values of the VirtualClusterProfile that the annotation names into the empty fields of a new VirtualCluster.
func ApplyProfile(r *operator.Request, virtualCluster *v1.VirtualCluster) {
	name := virtualCluster.Annotations[v1.ProfileAnnotation]
	if name == "" {
		return
	}

	profile, err := r.Get[v1.VirtualClusterProfile](name)
	if err != nil || profile == nil {
		return
	}

	fill(&virtualCluster.Spec, profile.Spec)
}

func fill(spec *v1.VirtualClusterSpec, profile v1.VirtualClusterProfileSpec) {
	if spec.Version == "" {
		spec.Version = profile.Version
	}
	if spec.Mode == "" {
		spec.Mode = profile.Mode
	}
	if spec.Nodes == 0 {
		spec.Nodes = profile.Nodes
	}
	if spec.Storage.Class == "" {
		spec.Storage.Class = profile.Storage.Class
	}
	if spec.Storage.Size.IsZero() {
		spec.Storage.Size = profile.Storage.Size.DeepCopy()
	}
	fillExpose(&spec.Expose, profile.Expose)
}

func fillExpose(expose *v1.Expose, profile v1.Expose) {
	if expose.Ingress == nil && expose.Gateway == nil {
		expose.Ingress = profile.Ingress.Copy()
		expose.Gateway = profile.Gateway.Copy()

		return
	}
	if expose.Ingress != nil && profile.Ingress != nil {
		if expose.Ingress.ClassName == "" {
			expose.Ingress.ClassName = profile.Ingress.ClassName
		}
		if len(expose.Ingress.Annotations) == 0 {
			expose.Ingress.Annotations = profile.Ingress.Copy().Annotations
		}
	}
	if expose.Gateway != nil && profile.Gateway != nil {
		if expose.Gateway.Name == "" {
			expose.Gateway.Name = profile.Gateway.Name
		}
		if expose.Gateway.Namespace == "" {
			expose.Gateway.Namespace = profile.Gateway.Namespace
		}
		if expose.Gateway.SectionName == "" {
			expose.Gateway.SectionName = profile.Gateway.SectionName
		}
	}
}
