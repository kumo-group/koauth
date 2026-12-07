package initialize

import (
	"context"
	"testing"

	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/internal/testutil"
	"github.com/kumo-group/koauth/plugin/dashboard/model"
	"github.com/stretchr/testify/require"
)

func TestGormMigratesDashboardTables(t *testing.T) {
	db := testutil.NewMemoryDB(t, testutil.WithoutAutoMigrate())
	Gorm(context.Background())
	for _, entity := range model.AllModels() {
		if !db.Migrator().HasTable(entity) {
			t.Fatalf("table for %T was not migrated", entity)
		}
	}
}

func TestGormHonorsDisabledAutoMigrate(t *testing.T) {
	testutil.NewMemoryDB(t, testutil.WithoutAutoMigrate())
	oldValue := global.KMA_CONFIG.System.DisableAutoMigrate
	global.KMA_CONFIG.System.DisableAutoMigrate = true
	t.Cleanup(func() { global.KMA_CONFIG.System.DisableAutoMigrate = oldValue })

	require.Panics(t, func() { Gorm(context.Background()) })
}

func TestGormAcceptsPreparedSchemaWhenAutoMigrateDisabled(t *testing.T) {
	db := testutil.NewMemoryDB(t, testutil.WithoutAutoMigrate())
	for _, entity := range model.AllModels() {
		require.NoError(t, db.Migrator().CreateTable(entity))
	}
	oldValue := global.KMA_CONFIG.System.DisableAutoMigrate
	global.KMA_CONFIG.System.DisableAutoMigrate = true
	t.Cleanup(func() { global.KMA_CONFIG.System.DisableAutoMigrate = oldValue })

	require.NotPanics(t, func() { Gorm(context.Background()) })
}
