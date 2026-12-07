package plugin

import (
	"sync/atomic"

	"github.com/kumo-group/koauth/plugin/dashboard/config"
)

var runtimeConfig atomic.Value

func init() {
	runtimeConfig.Store(config.Config{}.WithDefaults())
}

func GetConfig() config.Config {
	return runtimeConfig.Load().(config.Config)
}

func SetConfig(value config.Config) {
	runtimeConfig.Store(value.WithDefaults())
}
