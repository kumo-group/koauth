package system

import (
	"context"
	"strconv"
	"testing"

	adapter "github.com/casbin/gorm-adapter/v3"
	"github.com/kumo-group/koauth/internal/testutil"
	req "github.com/kumo-group/koauth/model/request"
	"github.com/kumo-group/koauth/model/system"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

const testSuperAdminAuthorityID uint = 888

func newPermissionStoreTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	return testutil.NewMemoryDBWithoutGlobal(t,
		&system.SysAuthority{},
		&system.SysApi{},
		&system.SysBaseMenu{},
		&system.SysBaseMenuBtn{},
		&system.SysAuthorityMenu{},
		&system.SysAuthorityBtn{},
		&system.SysPermissionGroup{},
		&system.SysPermissionGroupAPI{},
		&system.SysPermissionGroupMenu{},
		&system.SysPermissionGroupButton{},
		&system.SysAuthorityPermissionGroup{},
		&system.SysPermissionMutationLock{},
		&adapter.CasbinRule{},
	)
}

type permissionTestCatalog struct {
	dashboard    system.SysBaseMenu
	reportRoot   system.SysBaseMenu
	report       system.SysBaseMenu
	reportBtn    system.SysBaseMenuBtn
	dashboardAPI system.SysApi
	reportAPI    system.SysApi
}

func seedPermissionCatalog(t *testing.T, db *gorm.DB) permissionTestCatalog {
	t.Helper()
	catalog := permissionTestCatalog{
		dashboard:  system.SysBaseMenu{Path: "dashboard", Name: "dashboard", Component: "view/dashboard/index.vue", Meta: system.Meta{Title: "仪表盘"}},
		reportRoot: system.SysBaseMenu{Path: "reportCenter", Name: "reportCenter", Component: "view/routerHolder.vue", Meta: system.Meta{Title: "报表中心"}},
	}
	require.NoError(t, db.Create(&catalog.dashboard).Error)
	require.NoError(t, db.Create(&catalog.reportRoot).Error)

	catalog.report = system.SysBaseMenu{
		ParentId: catalog.reportRoot.ID, Path: "report", Name: "report",
		Component: "view/report/index.vue", Meta: system.Meta{Title: "报表"},
	}
	require.NoError(t, db.Create(&catalog.report).Error)

	catalog.reportBtn = system.SysBaseMenuBtn{Name: "reportExport", Desc: "导出报表", SysBaseMenuID: catalog.report.ID}
	require.NoError(t, db.Create(&catalog.reportBtn).Error)

	catalog.dashboardAPI = system.SysApi{Path: "/dashboard/data", Method: "GET", ApiGroup: "仪表盘"}
	require.NoError(t, db.Create(&catalog.dashboardAPI).Error)
	catalog.reportAPI = system.SysApi{Path: "/report/list", Method: "GET", ApiGroup: "报表中心"}
	require.NoError(t, db.Create(&catalog.reportAPI).Error)
	return catalog
}

func createPermissionTestRole(t *testing.T, db *gorm.DB) system.SysAuthority {
	t.Helper()
	role := system.SysAuthority{
		AuthorityId:        testSuperAdminAuthorityID,
		AuthorityName:      "超级管理员",
		DefaultRouter:      "dashboard",
		PermissionRevision: 1,
	}
	require.NoError(t, db.Create(&role).Error)
	return role
}

func TestEnsureRoleIndividualGrantsIsIdempotent(t *testing.T) {
	db := newPermissionStoreTestDB(t)
	catalog := seedPermissionCatalog(t, db)
	createPermissionTestRole(t, db)
	ctx := context.Background()

	changed, err := EnsureRoleIndividualGrants(ctx, db, testSuperAdminAuthorityID,
		[]uint{catalog.dashboardAPI.ID}, []uint{catalog.dashboard.ID}, []uint{catalog.reportBtn.ID})
	require.NoError(t, err)
	require.True(t, changed)

	current, err := individualPermissionResources(db, testSuperAdminAuthorityID)
	require.NoError(t, err)
	require.Equal(t, []uint{catalog.dashboardAPI.ID}, current.APIIDs)
	require.Equal(t, []uint{catalog.dashboard.ID, catalog.reportRoot.ID, catalog.report.ID}, current.MenuIDs, "按钮所属菜单与祖先目录应一并写入")
	require.Equal(t, []uint{catalog.reportBtn.ID}, current.ButtonIDs)

	changed, err = EnsureRoleIndividualGrants(ctx, db, testSuperAdminAuthorityID,
		[]uint{catalog.dashboardAPI.ID}, []uint{catalog.dashboard.ID}, []uint{catalog.reportBtn.ID})
	require.NoError(t, err)
	require.False(t, changed, "重复补齐不应再写入")

	// 管理员撤销后，再次执行种子也不应覆盖显式选择的现状。
	require.NoError(t, db.Where("authority_id = ?", testSuperAdminAuthorityID).Delete(&system.SysAuthorityBtn{}).Error)
	changed, err = EnsureRoleIndividualGrants(ctx, db, testSuperAdminAuthorityID, nil, nil, []uint{catalog.reportBtn.ID})
	require.NoError(t, err)
	require.True(t, changed)
}

func TestStoreIndividualPermissionResourcesClosesMenuAncestors(t *testing.T) {
	db := newPermissionStoreTestDB(t)
	catalog := seedPermissionCatalog(t, db)
	createPermissionTestRole(t, db)

	require.NoError(t, storeIndividualPermissionResources(db, testSuperAdminAuthorityID, req.PermissionResources{
		ButtonIDs: []uint{catalog.reportBtn.ID},
	}))

	current, err := individualPermissionResources(db, testSuperAdminAuthorityID)
	require.NoError(t, err)
	require.Equal(t, []uint{catalog.reportRoot.ID, catalog.report.ID}, current.MenuIDs)
	require.Equal(t, []uint{catalog.reportBtn.ID}, current.ButtonIDs)

	var row system.SysAuthorityBtn
	require.NoError(t, db.Where("authority_id = ?", testSuperAdminAuthorityID).First(&row).Error)
	require.Equal(t, catalog.report.ID, row.SysMenuID)
}

func TestEnsureRoleIndividualGrantsClosesMenuAncestors(t *testing.T) {
	db := newPermissionStoreTestDB(t)
	catalog := seedPermissionCatalog(t, db)
	createPermissionTestRole(t, db)
	ctx := context.Background()

	changed, err := EnsureRoleIndividualGrants(ctx, db, testSuperAdminAuthorityID, nil, nil, []uint{catalog.reportBtn.ID})
	require.NoError(t, err)
	require.True(t, changed)

	current, err := individualPermissionResources(db, testSuperAdminAuthorityID)
	require.NoError(t, err)
	require.Equal(t, []uint{catalog.reportRoot.ID, catalog.report.ID}, current.MenuIDs)

	changed, err = EnsureRoleIndividualGrants(ctx, db, testSuperAdminAuthorityID, nil, nil, []uint{catalog.reportBtn.ID})
	require.NoError(t, err)
	require.False(t, changed, "闭包结果已存在时不应重复写入")
}

func TestStoreGroupPermissionResourcesKeepsButtonOnly(t *testing.T) {
	db := newPermissionStoreTestDB(t)
	catalog := seedPermissionCatalog(t, db)
	group := system.SysPermissionGroup{Name: "只给按钮", Code: "button-only", Enabled: true, Revision: 1, BindingRevision: 1}
	require.NoError(t, db.Create(&group).Error)

	require.NoError(t, storeGroupPermissionResources(db, group.ID, req.PermissionResources{
		ButtonIDs: []uint{catalog.reportBtn.ID},
	}))

	grouped, err := groupPermissionResources(db, group.ID)
	require.NoError(t, err)
	require.Empty(t, grouped.MenuIDs, "权限组保持用户勾选，不做上游闭包")
	require.Equal(t, []uint{catalog.reportBtn.ID}, grouped.ButtonIDs)
}

func TestCloseGrantMenuAncestorsStopsAtMissingParent(t *testing.T) {
	db := newPermissionStoreTestDB(t)
	catalog := seedPermissionCatalog(t, db)
	require.NoError(t, db.Delete(&system.SysBaseMenu{}, catalog.reportRoot.ID).Error)

	idx, err := permissionIndex(db)
	require.NoError(t, err)
	require.Equal(t, []uint{catalog.report.ID}, closeGrantMenuAncestors(idx, nil, []uint{catalog.reportBtn.ID}),
		"祖先已被删除时补到断点为止，不报错也不写不存在的菜单")
}

func TestLoadRoleEffectiveIncludesGroupResourcesAndDerivedEntries(t *testing.T) {
	db := newPermissionStoreTestDB(t)
	catalog := seedPermissionCatalog(t, db)
	createPermissionTestRole(t, db)

	require.NoError(t, db.Create(&system.SysAuthorityMenu{
		MenuId: strconv.FormatUint(uint64(catalog.dashboard.ID), 10), AuthorityId: "888",
	}).Error)
	require.NoError(t, db.Create(&adapter.CasbinRule{
		Ptype: "p", V0: "888", V1: catalog.dashboardAPI.Path, V2: catalog.dashboardAPI.Method,
	}).Error)

	group := system.SysPermissionGroup{Name: "报表只读", Code: "report-read", Enabled: true, Revision: 1, BindingRevision: 1}
	require.NoError(t, db.Create(&group).Error)
	require.NoError(t, db.Create(&system.SysPermissionGroupAPI{PermissionGroupID: group.ID, APIID: catalog.reportAPI.ID}).Error)
	require.NoError(t, db.Create(&system.SysPermissionGroupMenu{PermissionGroupID: group.ID, MenuID: catalog.report.ID}).Error)
	require.NoError(t, db.Create(&system.SysPermissionGroupButton{PermissionGroupID: group.ID, ButtonID: catalog.reportBtn.ID}).Error)
	require.NoError(t, db.Create(&system.SysAuthorityPermissionGroup{AuthorityId: testSuperAdminAuthorityID, PermissionGroupID: group.ID}).Error)

	effective, err := loadRoleEffective(db, testSuperAdminAuthorityID)
	require.NoError(t, err)
	require.Contains(t, effective.MenuIDs, catalog.dashboard.ID)
	require.Contains(t, effective.MenuIDs, catalog.report.ID)
	require.Contains(t, effective.MenuIDs, catalog.reportRoot.ID, "组菜单的祖先目录应派生")
	require.Contains(t, effective.ButtonIDs, catalog.reportBtn.ID)
	require.Contains(t, effective.APIIDs, catalog.dashboardAPI.ID)
	require.Contains(t, effective.APIIDs, catalog.reportAPI.ID)

	require.NoError(t, db.Model(&group).Update("enabled", false).Error)
	effective, err = loadRoleEffective(db, testSuperAdminAuthorityID)
	require.NoError(t, err)
	require.NotContains(t, effective.APIIDs, catalog.reportAPI.ID)
	require.NotContains(t, effective.MenuIDs, catalog.report.ID)
	require.NotContains(t, effective.ButtonIDs, catalog.reportBtn.ID)
	require.Contains(t, effective.APIIDs, catalog.dashboardAPI.ID, "单独授权不受禁用组影响")
}
