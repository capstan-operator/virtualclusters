package factory

import v1 "github.com/capstan-operator/virtualclusters/api/v1"

// Settings returns the settings in the state the schema defaults give them, after applying the modifiers.
func Settings(modify ...func(*v1.VirtualClusterSettings)) *v1.VirtualClusterSettings {
	settings := &v1.VirtualClusterSettings{
		Kind:       "VirtualClusterSettings",
		APIVersion: v1.GroupVersion.String(),
		Name:       "cluster",
		Spec: v1.VirtualClusterSettingsSpec{
			Exposure: v1.ExposureIngress,
			Ingress:  v1.IngressSettings{ClassName: "nginx", Annotations: map[string]string{"nginx.ingress.kubernetes.io/ssl-passthrough": "true"}},
		},
	}

	for _, m := range modify {
		m(settings)
	}

	return settings
}

func ExposedThroughIngress(className string, annotations map[string]string) func(*v1.VirtualClusterSettings) {
	return func(s *v1.VirtualClusterSettings) {
		s.Spec.Exposure = v1.ExposureIngress
		s.Spec.Ingress = v1.IngressSettings{ClassName: className, Annotations: annotations}
	}
}

func ExposedThroughGateway(gateway v1.GatewaySettings) func(*v1.VirtualClusterSettings) {
	return func(s *v1.VirtualClusterSettings) {
		s.Spec.Exposure = v1.ExposureGateway
		s.Spec.Gateway = gateway
	}
}
