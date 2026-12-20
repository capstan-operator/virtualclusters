package k3k_test

import (
	"strings"
	"testing"

	"github.com/capstan-operator/virtualclusters/api/k3k"
)

func TestTheServiceOfAShortClusterNameIsK3kNameService(t *testing.T) {
	if got := k3k.ServiceName("alice"); got != "k3k-alice-service" {
		t.Errorf("ServiceName = %q, want k3k-alice-service", got)
	}
}

func TestTheServiceOfALongClusterNameIsCutAt63CharactersWithADigest(t *testing.T) {
	name := strings.Repeat("a", 60)

	got := k3k.ServiceName(name)

	if len(got) > 63 {
		t.Errorf("ServiceName has %d characters, want at most 63", len(got))
	}
	if !strings.HasPrefix(got, "k3k-"+name[:53]+"-") {
		t.Errorf("ServiceName = %q, want the first 57 characters of k3k-%s-service, a dash and a digest", got, name)
	}
}
