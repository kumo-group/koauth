package service

import (
	"context"
	"reflect"
	"testing"

	"github.com/kumo-group/koauth/core/config"
	"github.com/kumo-group/koauth/core/global"
)

func TestListConnectionsReturnsOnlyEnabledAliases(t *testing.T) {
	old := global.KMA_CONFIG.DBList
	t.Cleanup(func() { global.KMA_CONFIG.DBList = old })
	global.KMA_CONFIG.DBList = []config.SpecializedDB{
		{AliasName: "analytics"},
		{AliasName: "disabled", Disable: true},
	}

	connections := DatasetService{}.ListConnections(context.Background())
	want := []string{"system", "analytics"}
	if !reflect.DeepEqual(connections, want) {
		t.Fatalf("ListConnections() = %#v, want %#v", connections, want)
	}
}
