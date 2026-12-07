package system

import (
	"context"
	"errors"
	"strconv"
	"testing"

	adapter "github.com/casbin/gorm-adapter/v3"
	"github.com/kumo-group/koauth/internal/testutil"
	"github.com/kumo-group/koauth/model/system"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

type userAuthorityGroupFixture struct {
	db      *gorm.DB
	catalog permissionTestCatalog
	role    system.SysAuthority
	user    system.SysUser
}

func newUserAuthorityGroupFixture(t *testing.T, defaultRouter string, bindUser bool) userAuthorityGroupFixture {
	t.Helper()
	// SetUserAuthority uses KMA_DB; keep these tests sequential and let testutil restore it.
	db := testutil.NewMemoryDB(t,
		&system.SysUser{},
		&system.SysUserAuthority{},
		&system.SysAuthority{},
		&system.SysApi{},
		&system.SysBaseMenu{},
		&system.SysBaseMenuParameter{},
		&system.SysBaseMenuBtn{},
		&system.SysAuthorityMenu{},
		&system.SysAuthorityBtn{},
		&system.SysPermissionGroup{},
		&system.SysPermissionGroupAPI{},
		&system.SysPermissionGroupMenu{},
		&system.SysPermissionGroupButton{},
		&system.SysAuthorityPermissionGroup{},
		&adapter.CasbinRule{},
	)
	catalog := seedPermissionCatalog(t, db)
	role := createPermissionTestRole(t, db)
	// Explicit UPDATE preserves an empty homepage despite the model's dashboard default.
	require.NoError(t, db.Model(&role).Update("default_router", defaultRouter).Error)
	currentRole := system.SysAuthority{AuthorityId: role.AuthorityId + 1, AuthorityName: "当前角色"}
	require.NoError(t, db.Create(&currentRole).Error)
	user := system.SysUser{Username: "role-switch-user", AuthorityId: currentRole.AuthorityId}
	require.NoError(t, db.Create(&user).Error)
	require.NoError(t, db.Create(&system.SysUserAuthority{
		SysUserId: user.ID, SysAuthorityAuthorityId: currentRole.AuthorityId,
	}).Error)
	if bindUser {
		require.NoError(t, db.Create(&system.SysUserAuthority{
			SysUserId: user.ID, SysAuthorityAuthorityId: role.AuthorityId,
		}).Error)
	}
	return userAuthorityGroupFixture{db: db, catalog: catalog, role: role, user: user}
}

func (f userAuthorityGroupFixture) createGroup(t *testing.T, enabled, bound bool, menuID, buttonID uint) system.SysPermissionGroup {
	t.Helper()
	group := system.SysPermissionGroup{
		Name: "角色切换权限组", Code: "role-switch", Enabled: enabled, Revision: 1, BindingRevision: 1,
	}
	require.NoError(t, f.db.Create(&group).Error)
	if menuID != 0 {
		require.NoError(t, f.db.Create(&system.SysPermissionGroupMenu{
			PermissionGroupID: group.ID, MenuID: menuID,
		}).Error)
	}
	if buttonID != 0 {
		require.NoError(t, f.db.Create(&system.SysPermissionGroupButton{
			PermissionGroupID: group.ID, ButtonID: buttonID,
		}).Error)
	}
	if bound {
		require.NoError(t, f.db.Create(&system.SysAuthorityPermissionGroup{
			AuthorityId: f.role.AuthorityId, PermissionGroupID: group.ID,
		}).Error)
	}
	return group
}

func (f userAuthorityGroupFixture) assertAuthority(t *testing.T, want uint) {
	t.Helper()
	var stored system.SysUser
	require.NoError(t, f.db.First(&stored, f.user.ID).Error)
	assert.Equal(t, want, stored.AuthorityId, "应只在允许切换时修改当前角色")
}

func TestSetUserAuthorityAcceptsGroupHomepageWithoutDirectGrants(t *testing.T) {
	for _, resource := range []string{"menu", "button-derived-menu"} {
		t.Run(resource, func(t *testing.T) {
			f := newUserAuthorityGroupFixture(t, "report", true)
			menuID, buttonID := f.catalog.report.ID, uint(0)
			if resource == "button-derived-menu" {
				menuID, buttonID = 0, f.catalog.reportBtn.ID
			}
			group := f.createGroup(t, true, true, menuID, buttonID)
			before, err := individualPermissionResources(f.db, f.role.AuthorityId)
			require.NoError(t, err)
			require.Empty(t, before.MenuIDs)
			require.Empty(t, before.ButtonIDs)
			groupBefore, err := groupPermissionResources(f.db, group.ID)
			require.NoError(t, err)

			err = UserServiceApp.SetUserAuthority(context.Background(), f.user.ID, f.role.AuthorityId)

			assert.NoError(t, err, "首页来自启用且绑定的权限组时应允许切换")
			f.assertAuthority(t, f.role.AuthorityId)
			after, err := individualPermissionResources(f.db, f.role.AuthorityId)
			require.NoError(t, err)
			assert.Equal(t, before, after, "组授权及派生菜单不能固化为单独授权")
			groupAfter, err := groupPermissionResources(f.db, group.ID)
			require.NoError(t, err)
			assert.Equal(t, groupBefore, groupAfter, "切换角色不能改写权限组资源")
			var binding system.SysAuthorityPermissionGroup
			require.NoError(t, f.db.First(&binding, "authority_id = ? AND permission_group_id = ?", f.role.AuthorityId, group.ID).Error)
		})
	}
}

func TestSetUserAuthorityRejectsUnavailableGroupHomepage(t *testing.T) {
	tests := []struct {
		name      string
		enabled   bool
		bound     bool
		boundUser bool
		wantError string
	}{
		{
			name: "disabled-group", enabled: false, bound: true, boundUser: true,
			wantError: "找不到默认路由,无法切换本角色",
		},
		{
			name: "unbound-group", enabled: true, bound: false, boundUser: true,
			wantError: "找不到默认路由,无法切换本角色",
		},
		{
			name: "user-without-role-binding", enabled: true, bound: true, boundUser: false,
			wantError: "该用户无此角色",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newUserAuthorityGroupFixture(t, "report", tt.boundUser)
			f.createGroup(t, tt.enabled, tt.bound, f.catalog.report.ID, 0)
			// Keep a valid internal page available: only the selected group homepage is forbidden.
			require.NoError(t, f.db.Create(&system.SysAuthorityMenu{
				MenuId:      strconv.FormatUint(uint64(f.catalog.dashboard.ID), 10),
				AuthorityId: strconv.FormatUint(uint64(f.role.AuthorityId), 10),
			}).Error)

			err := UserServiceApp.SetUserAuthority(context.Background(), f.user.ID, f.role.AuthorityId)

			assert.EqualError(t, err, tt.wantError)
			f.assertAuthority(t, f.user.AuthorityId)
		})
	}
}

func TestSetUserAuthorityAllowsEmptyHomepageWithoutEnterablePage(t *testing.T) {
	// The permission-groups contract clears the homepage when no internal leaf is
	// enterable; an assigned role must remain switchable so the UI can show NoPermission.
	for _, resource := range []string{"no-menu", "directory-only", "external-link-only"} {
		t.Run(resource, func(t *testing.T) {
			f := newUserAuthorityGroupFixture(t, "", true)
			switch resource {
			case "directory-only":
				f.createGroup(t, true, true, f.catalog.reportRoot.ID, 0)
			case "external-link-only":
				external := system.SysBaseMenu{
					Path: "https://example.invalid/report", Name: "externalReport", Component: "view/report/index.vue",
				}
				require.NoError(t, f.db.Create(&external).Error)
				f.createGroup(t, true, true, external.ID, 0)
			}

			err := UserServiceApp.SetUserAuthority(context.Background(), f.user.ID, f.role.AuthorityId)

			assert.NoError(t, err, "无可进入内部页面且首页为空是合法的无权限页状态")
			f.assertAuthority(t, f.role.AuthorityId)
			var role system.SysAuthority
			require.NoError(t, f.db.First(&role, "authority_id = ?", f.role.AuthorityId).Error)
			assert.Empty(t, role.DefaultRouter, "切换角色不能凭空补出首页")
		})
	}
}

func TestSetUserAuthorityKeepsDirectHomepageCompatible(t *testing.T) {
	for _, hidden := range []bool{false, true} {
		t.Run(strconv.FormatBool(hidden), func(t *testing.T) {
			f := newUserAuthorityGroupFixture(t, "report", true)
			require.NoError(t, f.db.Model(&f.catalog.report).Update("hidden", hidden).Error)
			require.NoError(t, f.db.Create(&system.SysAuthorityMenu{
				MenuId:      strconv.FormatUint(uint64(f.catalog.report.ID), 10),
				AuthorityId: strconv.FormatUint(uint64(f.role.AuthorityId), 10),
			}).Error)

			err := UserServiceApp.SetUserAuthority(context.Background(), f.user.ID, f.role.AuthorityId)

			assert.NoError(t, err, "直接授权的内部首页应保持兼容，隐藏菜单仍可进入")
			f.assertAuthority(t, f.role.AuthorityId)
		})
	}
}

func TestSetUserAuthorityReturnsPermissionQueryErrors(t *testing.T) {
	for _, table := range []string{"sys_user_authority", "sys_authority_menus", "sys_permission_groups"} {
		t.Run(table, func(t *testing.T) {
			f := newUserAuthorityGroupFixture(t, "report", true)
			require.NoError(t, f.db.Create(&system.SysAuthorityMenu{
				MenuId:      strconv.FormatUint(uint64(f.catalog.report.ID), 10),
				AuthorityId: strconv.FormatUint(uint64(f.role.AuthorityId), 10),
			}).Error)
			f.createGroup(t, true, true, f.catalog.report.ID, 0)
			queryError := errors.New("role-switch permission query unavailable")
			const callbackName = "test:role_switch_query_error"
			require.NoError(t, f.db.Callback().Query().Before("gorm:query").Register(callbackName, func(tx *gorm.DB) {
				if tx.Statement.Table == table {
					tx.AddError(queryError)
				}
			}))
			t.Cleanup(func() { _ = f.db.Callback().Query().Remove(callbackName) })

			err := UserServiceApp.SetUserAuthority(context.Background(), f.user.ID, f.role.AuthorityId)

			assert.ErrorIs(t, err, queryError, "权限查询失败应返回原始错误并拒绝切换")
			f.assertAuthority(t, f.user.AuthorityId)
		})
	}
}

func TestPermissionGroupRejectsMissingGroup(t *testing.T) {
	f := newUserAuthorityGroupFixture(t, "report", true)
	for _, id := range []uint{0, 999} {
		_, err := permissionGroup(f.db, id)
		require.Error(t, err)
	}
}

func TestSetUserAuthorityRejectsEmptyHomepageWithEnterablePage(t *testing.T) {
	f := newUserAuthorityGroupFixture(t, "", true)
	// A direct grant isolates the empty-homepage guard from group resolution.
	require.NoError(t, f.db.Create(&system.SysAuthorityMenu{
		MenuId:      strconv.FormatUint(uint64(f.catalog.report.ID), 10),
		AuthorityId: strconv.FormatUint(uint64(f.role.AuthorityId), 10),
	}).Error)

	err := UserServiceApp.SetUserAuthority(context.Background(), f.user.ID, f.role.AuthorityId)

	assert.EqualError(t, err, "找不到默认路由,无法切换本角色")
	f.assertAuthority(t, f.user.AuthorityId)
}
