// Package bootstrap builds the options that the binary and the tests share.
package bootstrap

import (
	"github.com/capstan-operator/capstan"

	"github.com/capstan-operator/virtualclusters/api/gateway"
	"github.com/capstan-operator/virtualclusters/api/k3k"
	"github.com/capstan-operator/virtualclusters/api/v1"
	"github.com/capstan-operator/virtualclusters/commands"
	"github.com/capstan-operator/virtualclusters/controllers"
	"github.com/capstan-operator/virtualclusters/services"
)

// Options describes the operator. Tests build the same value.
func Options() operator.Options {
	return operator.Options{
		Name:  "virtualclusters",
		Group: "virtualclusters.capstan-operator.github.io",

		Resources: []operator.Kind{
			operator.KindOf(v1.GroupVersion, &v1.VirtualCluster{}),
			operator.KindOf(v1.GroupVersion, &v1.VirtualClusterSettings{}),
		},

		Requires: []operator.Kind{
			operator.KindOf(k3k.GroupVersion, &k3k.Cluster{}),
			operator.KindOf(gateway.GroupVersion, &gateway.TLSRoute{}),
		},

		Services: operator.BuildServices(services.New),

		Controllers: controllers.All,
		Commands:    commands.All,
		Schedule:    commands.Schedule,
	}
}
