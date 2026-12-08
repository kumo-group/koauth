package koauth

import (
	"testing"

	interfaces "github.com/kumo-group/koauth/pkg/plugin/v2"
)

func TestPluginRegistered(t *testing.T) {
	for _, item := range interfaces.Registered() {
		if _, ok := item.(*plugin); ok {
			return
		}
	}
	t.Fatal("koauth plugin was not registered")
}
