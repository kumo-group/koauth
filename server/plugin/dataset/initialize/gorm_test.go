package initialize

import (
	"context"
	"testing"

	"github.com/kumo-group/koauth/internal/testutil"
	"github.com/kumo-group/koauth/plugin/dataset/model"
)

func TestGormMigratesDatasetTables(t *testing.T) {
	db := testutil.NewMemoryDB(t, testutil.WithoutAutoMigrate())
	Gorm(context.Background())
	for _, entity := range model.AllModels() {
		if !db.Migrator().HasTable(entity) {
			t.Fatalf("table for %T was not migrated", entity)
		}
	}
	for _, field := range []string{"SourceAlias", "SourceField"} {
		if !db.Migrator().HasColumn(&model.DatasetField{}, field) {
			t.Fatalf("dataset field column %s was not migrated", field)
		}
	}
	for _, field := range []string{"Field", "Operator"} {
		if !db.Migrator().HasColumn(&model.DatasetParameter{}, field) {
			t.Fatalf("dataset parameter column %s was not migrated", field)
		}
	}
}
