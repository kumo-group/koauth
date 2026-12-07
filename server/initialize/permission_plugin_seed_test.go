package initialize

import (
	"context"
	"strings"
	"testing"

	adapter "github.com/casbin/gorm-adapter/v3"
	"github.com/kumo-group/koauth/internal/testutil"
	"github.com/kumo-group/koauth/model/system"
	pluginUtils "github.com/kumo-group/koauth/plugin/plugin-tool/utils"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func newPluginDefaultTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	return testutil.NewMemoryDBWithoutGlobal(t,
		&system.SysApi{},
		&system.SysBaseMenu{},
		&system.SysBaseMenuBtn{},
		&system.SysAuthority{},
		&system.SysAuthorityMenu{},
		&system.SysAuthorityBtn{},
		&system.SysPermissionMetadataSeed{},
		&system.SysPermissionMutationLock{},
		&adapter.CasbinRule{},
	)
}

type pluginDefaultFixture struct {
	api        system.SysApi
	menu       system.SysBaseMenu
	buttonName string
	buttonID   uint
}

func newPluginDefaultFixture(t *testing.T, db *gorm.DB) pluginDefaultFixture {
	t.Helper()
	require.NoError(t, db.Create(&system.SysAuthority{
		AuthorityId: 888, AuthorityName: "超级管理员", DefaultRouter: "dashboard",
	}).Error)

	fixture := pluginDefaultFixture{
		api:        system.SysApi{Path: "/report/createReport", Method: "POST", ApiGroup: "自定义报表"},
		menu:       system.SysBaseMenu{Name: "customReport", Path: "customReport", Component: "plugin/report/view/index.vue"},
		buttonName: "reportCreate",
	}
	require.NoError(t, db.Create(&fixture.api).Error)
	require.NoError(t, db.Create(&fixture.menu).Error)
	button := system.SysBaseMenuBtn{Name: fixture.buttonName, Desc: "新建报表", SysBaseMenuID: fixture.menu.ID}
	require.NoError(t, db.Create(&button).Error)
	fixture.buttonID = button.ID
	return fixture
}

func pluginDefaultResources(fixture pluginDefaultFixture, apis ...system.SysApi) []pluginUtils.PluginResources {
	if len(apis) == 0 {
		apis = []system.SysApi{fixture.api}
	}
	menu := fixture.menu
	menu.MenuBtn = []system.SysBaseMenuBtn{{Name: fixture.buttonName}}
	return []pluginUtils.PluginResources{
		{Name: "report", APIs: apis, Menus: []system.SysBaseMenu{menu}},
	}
}

func countPluginGrants(t *testing.T, db *gorm.DB) (policies, menuGrants, buttonGrants, markers int64) {
	t.Helper()
	require.NoError(t, db.Model(&adapter.CasbinRule{}).
		Where("ptype = ? AND v0 = ?", "p", "888").
		Count(&policies).Error)
	require.NoError(t, db.Model(&system.SysAuthorityMenu{}).
		Where("sys_authority_authority_id = ?", "888").
		Count(&menuGrants).Error)
	require.NoError(t, db.Model(&system.SysAuthorityBtn{}).
		Where("authority_id = ?", 888).
		Count(&buttonGrants).Error)
	var seedRows []system.SysPermissionMetadataSeed
	require.NoError(t, db.Find(&seedRows).Error)
	for _, row := range seedRows {
		if strings.HasPrefix(row.Key, pluginDefaultSeedPrefix) {
			markers++
		}
	}
	return policies, menuGrants, buttonGrants, markers
}

func TestSeedPluginDefaultPermissionsIsIdempotent(t *testing.T) {
	db := newPluginDefaultTestDB(t)
	fixture := newPluginDefaultFixture(t, db)
	resources := pluginDefaultResources(fixture)

	require.NoError(t, seedPluginDefaultPermissions(context.Background(), db, resources))
	policies, menuGrants, buttonGrants, markers := countPluginGrants(t, db)
	require.Equal(t, int64(1), policies)
	require.Equal(t, int64(1), menuGrants)
	require.Equal(t, int64(1), buttonGrants)
	require.Equal(t, int64(3), markers)

	require.NoError(t, seedPluginDefaultPermissions(context.Background(), db, resources))
	policies, menuGrants, buttonGrants, markers = countPluginGrants(t, db)
	require.Equal(t, int64(1), policies)
	require.Equal(t, int64(1), menuGrants)
	require.Equal(t, int64(1), buttonGrants)
	require.Equal(t, int64(3), markers)
}

func TestSeedPluginDefaultPermissionsDoesNotRestoreRevokedGrants(t *testing.T) {
	db := newPluginDefaultTestDB(t)
	fixture := newPluginDefaultFixture(t, db)
	resources := pluginDefaultResources(fixture)

	require.NoError(t, seedPluginDefaultPermissions(context.Background(), db, resources))
	require.NoError(t, db.Where("ptype = ? AND v0 = ?", "p", "888").Delete(&adapter.CasbinRule{}).Error)
	require.NoError(t, db.Where("sys_authority_authority_id = ?", "888").Delete(&system.SysAuthorityMenu{}).Error)
	require.NoError(t, db.Where("authority_id = ?", 888).Delete(&system.SysAuthorityBtn{}).Error)

	require.NoError(t, seedPluginDefaultPermissions(context.Background(), db, resources))
	policies, menuGrants, buttonGrants, _ := countPluginGrants(t, db)
	require.Zero(t, policies, "重启后不应恢复管理员撤销的 API 授权")
	require.Zero(t, menuGrants, "重启后不应恢复管理员撤销的菜单授权")
	require.Zero(t, buttonGrants, "重启后不应恢复管理员撤销的按钮授权")
}

func TestSeedPluginDefaultPermissionsGrantsOnlyNewResources(t *testing.T) {
	db := newPluginDefaultTestDB(t)
	fixture := newPluginDefaultFixture(t, db)
	require.NoError(t, seedPluginDefaultPermissions(context.Background(), db, pluginDefaultResources(fixture)))
	require.NoError(t, db.Where("ptype = ? AND v0 = ?", "p", "888").Delete(&adapter.CasbinRule{}).Error)

	newAPI := system.SysApi{Path: "/report/updateReport", Method: "PUT", ApiGroup: "自定义报表"}
	require.NoError(t, db.Create(&newAPI).Error)
	upgraded := pluginDefaultResources(fixture, fixture.api, newAPI)

	require.NoError(t, seedPluginDefaultPermissions(context.Background(), db, upgraded))

	var policies []adapter.CasbinRule
	require.NoError(t, db.Where("ptype = ? AND v0 = ?", "p", "888").Find(&policies).Error)
	require.Len(t, policies, 1, "只为新增资源补权")
	require.Equal(t, newAPI.Path, policies[0].V1)
	require.Equal(t, newAPI.Method, policies[0].V2)
}

func TestSeedPluginDefaultPermissionsKeepsRevokedAfterCatalogRebuild(t *testing.T) {
	db := newPluginDefaultTestDB(t)
	fixture := newPluginDefaultFixture(t, db)
	resources := pluginDefaultResources(fixture)

	require.NoError(t, seedPluginDefaultPermissions(context.Background(), db, resources))
	require.NoError(t, db.Where("ptype = ? AND v0 = ?", "p", "888").Delete(&adapter.CasbinRule{}).Error)
	require.NoError(t, db.Where("sys_authority_authority_id = ?", "888").Delete(&system.SysAuthorityMenu{}).Error)
	require.NoError(t, db.Where("authority_id = ?", 888).Delete(&system.SysAuthorityBtn{}).Error)

	require.NoError(t, db.Where("sys_base_menu_id = ?", fixture.menu.ID).Delete(&system.SysBaseMenuBtn{}).Error)
	require.NoError(t, db.Delete(&system.SysBaseMenu{}, fixture.menu.ID).Error)
	// 占位菜单保证重建记录拿到新的自增 ID（sqlite 可能复用已删除的最大 ID）。
	require.NoError(t, db.Create(&system.SysBaseMenu{Name: "catalogRebuildPlaceholder"}).Error)
	rebuilt := system.SysBaseMenu{Name: fixture.menu.Name, Path: fixture.menu.Path, Component: fixture.menu.Component}
	require.NoError(t, db.Create(&rebuilt).Error)
	require.NoError(t, db.Create(&system.SysBaseMenuBtn{
		Name: fixture.buttonName, Desc: "新建报表", SysBaseMenuID: rebuilt.ID,
	}).Error)
	require.NotEqual(t, fixture.menu.ID, rebuilt.ID, "目录重建后记录 ID 应发生变化")

	require.NoError(t, seedPluginDefaultPermissions(context.Background(), db, resources))
	policies, menuGrants, buttonGrants, markers := countPluginGrants(t, db)
	require.Zero(t, policies, "记录 ID 变化后不应重新授予已撤销的 API 授权")
	require.Zero(t, menuGrants, "记录 ID 变化后不应重新授予已撤销的菜单授权")
	require.Zero(t, buttonGrants, "记录 ID 变化后不应重新授予已撤销的按钮授权")
	require.Equal(t, int64(3), markers, "标记按资源自然标识去重，不随记录 ID 增长")
}

func TestSeedPluginDefaultPermissionsSkipsWhenRoleMissing(t *testing.T) {
	db := newPluginDefaultTestDB(t)
	api := system.SysApi{Path: "/report/createReport", Method: "POST"}
	menu := system.SysBaseMenu{Name: "customReport"}
	require.NoError(t, db.Create(&api).Error)
	require.NoError(t, db.Create(&menu).Error)

	resources := []pluginUtils.PluginResources{
		{Name: "report", APIs: []system.SysApi{api}, Menus: []system.SysBaseMenu{menu}},
	}
	require.NoError(t, seedPluginDefaultPermissions(context.Background(), db, resources))

	var markers int64
	require.NoError(t, db.Model(&system.SysPermissionMetadataSeed{}).Count(&markers).Error)
	require.Zero(t, markers)
}
