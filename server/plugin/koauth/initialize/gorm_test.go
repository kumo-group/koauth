package initialize

import (
	"context"
	"testing"

	"github.com/kumo-group/koauth/internal/testutil"
	"github.com/kumo-group/koauth/plugin/koauth/model"
)

func TestGormMigratesUserTables(t *testing.T) {
	db := testutil.NewMemoryDB(t, testutil.WithoutAutoMigrate())
	Gorm(context.Background())
	Gorm(context.Background())
	for _, entity := range []any{new(model.User), new(model.EmailCode), new(model.UserAudit), new(model.Session), new(model.App), new(model.OAuthClient), new(model.Permission), new(model.Grant), new(model.GrantAudit), new(model.AuthorizationCode), new(model.RefreshToken), new(model.RevokedJTI)} {
		if !db.Migrator().HasTable(entity) {
			t.Fatalf("table for %T was not migrated", entity)
		}
	}
}
