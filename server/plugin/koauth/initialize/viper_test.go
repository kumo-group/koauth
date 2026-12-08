package initialize

import (
	"testing"

	"github.com/kumo-group/koauth/core/global"
	koplugin "github.com/kumo-group/koauth/plugin/koauth/plugin"
	"github.com/spf13/viper"
)

func TestViperLoadsEnabled(t *testing.T) {
	oldVP := global.KMA_VP
	oldConfig := koplugin.Config
	t.Cleanup(func() {
		global.KMA_VP = oldVP
		koplugin.Config = oldConfig
	})

	vp := viper.New()
	vp.Set("koauth.enabled", true)
	global.KMA_VP = vp
	Viper()
	if !koplugin.Config.Enabled {
		t.Fatal("koauth.enabled was not loaded")
	}

	global.KMA_VP = viper.New()
	koplugin.Config = oldConfig
	Viper()
	if koplugin.Config.Enabled {
		t.Fatal("missing koauth key must leave Enabled false")
	}
}
