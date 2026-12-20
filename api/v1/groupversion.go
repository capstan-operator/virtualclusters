// Package v1 declares the virtualclusters.capstan-operator.github.io/v1 API types of the operator.
package v1

import "k8s.io/apimachinery/pkg/runtime/schema"

const Group = "virtualclusters.capstan-operator.github.io"

var GroupVersion = schema.GroupVersion{Group: Group, Version: "v1"}
