// Package controllers registers the controllers of the operator.
package controllers

import (
	"time"

	"github.com/capstan-operator/capstan"

	"github.com/capstan-operator/virtualclusters/api/gateway"
	"github.com/capstan-operator/virtualclusters/api/k3k"
	v1 "github.com/capstan-operator/virtualclusters/api/v1"
	"github.com/capstan-operator/virtualclusters/controllers/virtualcluster"
)

// All lists the controllers.
func All(c *operator.Router, cfg *operator.Config) {
	c.Reconcile(virtualcluster.Reconcile).
		Owns[k3k.Cluster]().
		Owns[gateway.TLSRoute]().
		Watches[v1.VirtualClusterSettings]().
		Finalize(virtualcluster.Finalize).
		Every(300 * time.Second)
}
