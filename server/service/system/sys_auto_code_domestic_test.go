package system

import (
	"testing"

	"github.com/kumo-group/koauth/core/config"
	"github.com/kumo-group/koauth/core/global"
)

func TestAutoCodeDatabaseSupportsDomesticDatabases(t *testing.T) {
	oldConfig := global.KMA_CONFIG
	t.Cleanup(func() { global.KMA_CONFIG = oldConfig })

	for _, tt := range []struct {
		name     string
		dbType   string
		business string
		want     Database
	}{
		{name: "dm primary", dbType: "dm", want: AutoCodeOracle},
		{name: "kingbase primary", dbType: "kingbase", want: AutoCodePgsql},
		{name: "dm business", business: "dm-business", want: AutoCodeOracle},
		{name: "kingbase business", business: "kingbase-business", want: AutoCodePgsql},
	} {
		t.Run(tt.name, func(t *testing.T) {
			global.KMA_CONFIG = config.Server{System: config.System{DbType: tt.dbType}}
			if tt.business != "" {
				global.KMA_CONFIG.DBList = []config.SpecializedDB{{
					AliasName: tt.business,
					Type:      map[string]string{"dm-business": "dm", "kingbase-business": "kingbase"}[tt.business],
				}}
			}

			if got := (&AutoCodeService{}).Database(tt.business); got != tt.want {
				t.Fatalf("Database(%q) = %T, want %T", tt.business, got, tt.want)
			}
		})
	}
}
