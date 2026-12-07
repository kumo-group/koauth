package initialize

import (
	"testing"

	adapter "github.com/casbin/gorm-adapter/v3"
	"github.com/kumo-group/koauth/model/system"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func newPermissionGroupSeedTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db := newLogViewerTestDB(t)
	require.NoError(t, db.Create(&system.SysAuthority{AuthorityId: 888, AuthorityName: "管理员", PermissionRevision: 1}).Error)
	require.NoError(t, db.Create(&system.SysBaseMenu{Name: "permission", Path: "permission", Component: "view/routerHolder.vue"}).Error)
	return db
}

func assertPermissionGroupGrants(t *testing.T, db *gorm.DB, expected int64) {
	t.Helper()
	var menu system.SysBaseMenu
	require.NoError(t, db.First(&menu, "name = ?", "permissionGroup").Error)
	var menuCount, apiCount int64
	require.NoError(t, db.Model(&system.SysAuthorityMenu{}).
		Where("sys_authority_authority_id = ? AND sys_base_menu_id = ?", "888", menu.ID).Count(&menuCount).Error)
	require.Equal(t, expected, menuCount)
	for _, api := range permissionGroupAPIs {
		require.NoError(t, db.Model(&adapter.CasbinRule{}).
			Where("ptype = ? AND v0 = ? AND v1 = ? AND v2 = ?", "p", "888", api.Path, api.Method).Count(&apiCount).Error)
		require.Equal(t, expected, apiCount, "%s %s", api.Method, api.Path)
	}
}

func TestPermissionGroupSeedPreservesExistingRevocationsWithoutMarker(t *testing.T) {
	db := newPermissionGroupSeedTestDB(t)
	var parent system.SysBaseMenu
	require.NoError(t, db.First(&parent, "name = ?", "permission").Error)
	// Older installations already have the feature, but may predate seed markers.
	require.NoError(t, db.Create(&system.SysBaseMenu{
		ParentId: parent.ID, Name: "permissionGroup", Path: "permissionGroup",
		Component: "view/superAdmin/permissionGroup/index.vue",
	}).Error)

	for range 2 {
		require.NoError(t, ensurePermissionGroupData(db))
		assertPermissionGroupGrants(t, db, 0)
	}
	var role system.SysAuthority
	require.NoError(t, db.First(&role, "authority_id = ?", 888).Error)
	require.Equal(t, uint64(1), role.PermissionRevision)
	var marker system.SysPermissionMetadataSeed
	require.NoError(t, db.First(&marker, "key = ?", "permission-group-admin").Error)
}

func TestPermissionGroupSeedGrantsNewFeatureOnce(t *testing.T) {
	db := newPermissionGroupSeedTestDB(t)
	require.NoError(t, ensurePermissionGroupData(db))
	assertPermissionGroupGrants(t, db, 1)
	var role system.SysAuthority
	require.NoError(t, db.First(&role, "authority_id = ?", 888).Error)
	revision := role.PermissionRevision

	require.NoError(t, db.Where("sys_authority_authority_id = ?", "888").Delete(&system.SysAuthorityMenu{}).Error)
	require.NoError(t, db.Where("ptype = ? AND v0 = ?", "p", "888").Delete(&adapter.CasbinRule{}).Error)
	for range 2 {
		require.NoError(t, ensurePermissionGroupData(db))
		assertPermissionGroupGrants(t, db, 0)
	}
	require.NoError(t, db.First(&role, "authority_id = ?", 888).Error)
	require.Equal(t, revision, role.PermissionRevision)
}

func TestPermissionGroupSeedRollsBackWhenMarkerCannotBeSaved(t *testing.T) {
	db := newPermissionGroupSeedTestDB(t)
	const callbackName = "test:reject_permission_seed"
	require.NoError(t, db.Callback().Create().Before("gorm:create").Register(callbackName, func(tx *gorm.DB) {
		if tx.Statement.Table == "sys_permission_metadata_seeds" {
			tx.AddError(gorm.ErrInvalidData)
		}
	}))
	t.Cleanup(func() { _ = db.Callback().Create().Remove(callbackName) })

	require.ErrorIs(t, ensurePermissionGroupData(db), gorm.ErrInvalidData)
	var count int64
	require.NoError(t, db.Model(&system.SysPermissionMetadataSeed{}).Count(&count).Error)
	require.Zero(t, count)
	require.NoError(t, db.Model(&system.SysAuthorityMenu{}).Count(&count).Error)
	require.Zero(t, count)
	require.NoError(t, db.Model(&adapter.CasbinRule{}).Count(&count).Error)
	require.Zero(t, count)
}

func TestPermissionGroupSeedSkipsMissingAdministrator(t *testing.T) {
	db := newPermissionGroupSeedTestDB(t)
	require.NoError(t, db.Where("authority_id = ?", 888).Delete(&system.SysAuthority{}).Error)
	require.NoError(t, ensurePermissionGroupData(db))
	assertPermissionGroupGrants(t, db, 0)
}
