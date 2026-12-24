// Package controllers registers the controllers of the operator.
package controllers

import (
	"time"

	corev1 "k8s.io/api/core/v1"
	storagev1 "k8s.io/api/storage/v1"

	operator "github.com/capstan-operator/capstan"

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
		Watches[v1.VirtualCluster]().
		Patches[corev1.PersistentVolumeClaim]().
		Watches[corev1.PersistentVolumeClaim]().
		Watches[corev1.Pod]().
		Finalize(virtualcluster.Finalize).
		Every(300 * time.Second)
	c.Mutate(virtualcluster.ApplyProfile).
		OnCreate().
		Reads[v1.VirtualClusterProfile]()
	c.Validate(virtualcluster.RequireProfile).
		OnCreate().
		Reads[v1.VirtualClusterProfile]()
	c.Validate(virtualcluster.RequireFields)
	c.Validate(virtualcluster.LimitStorageGrowth).
		OnUpdate().
		Reads[storagev1.StorageClass]()
}
