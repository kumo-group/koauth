package initialize

import (
	"context"
	"testing"

	"github.com/kumo-group/koauth/internal/testutil"
	"github.com/kumo-group/koauth/plugin/customform/model"
)

func TestGormMigratesCustomFormTables(t *testing.T) {
	db := testutil.NewMemoryDB(t, testutil.WithoutAutoMigrate())
	Gorm(context.Background())
	for _, entity := range []any{new(model.Definition), new(model.Version), new(model.Submission)} {
		if !db.Migrator().HasTable(entity) {
			t.Fatalf("table for %T was not migrated", entity)
		}
	}
}
