package initialize

import (
	"testing"

	"github.com/kumo-group/koauth/core/config"
	"github.com/kumo-group/koauth/core/global"
)

func TestGormSelectsDomesticDatabaseConfig(t *testing.T) {
	oldConfig := global.KMA_CONFIG
	oldActiveDBName := global.KMA_ACTIVE_DBNAME
	t.Cleanup(func() {
		global.KMA_CONFIG = oldConfig
		global.KMA_ACTIVE_DBNAME = oldActiveDBName
	})

	tests := []struct {
		name   string
		config config.Server
		active func() *string
	}{
		{
			name: "dm",
			config: config.Server{
				System: config.System{DbType: "dm"},
				Dm:     config.Dm{},
			},
			active: func() *string { return &global.KMA_CONFIG.Dm.Dbname },
		},
		{
			name: "kingbase",
			config: config.Server{
				System:   config.System{DbType: "kingbase"},
				Kingbase: config.Kingbase{},
			},
			active: func() *string { return &global.KMA_CONFIG.Kingbase.Dbname },
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			global.KMA_CONFIG = tt.config
			if db := Gorm(); db != nil {
				t.Fatal("Gorm() should skip an empty database name")
			}
			if global.KMA_ACTIVE_DBNAME != tt.active() {
				t.Fatalf("Gorm() selected the wrong active database config for %s", tt.name)
			}
		})
	}
}
