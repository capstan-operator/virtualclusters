// The app command runs the operator and its console commands.
package main

import (
	"github.com/capstan-operator/capstan"

	"github.com/capstan-operator/virtualclusters/bootstrap"
)

func main() {
	operator.Run(bootstrap.Options())
}
