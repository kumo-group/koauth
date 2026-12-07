package system

import (
	"testing"

	adapter "github.com/casbin/gorm-adapter/v3"
	"github.com/kumo-group/koauth/internal/testutil"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func newCasbinAdapterTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	return testutil.NewMemoryDB(t,
		&SysApi{},
		&SysPermissionGroup{},
		&SysPermissionGroupAPI{},
		&SysPermissionGroupMenu{},
		&SysPermissionGroupButton{},
		&SysAuthorityPermissionGroup{},
		&adapter.CasbinRule{},
	)
}

func TestPermissionPolicyAdapterMergesEnabledGroupPolicies(t *testing.T) {
	db := newCasbinAdapterTestDB(t)
	api := SysApi{Path: "/report/list", Method: "GET", ApiGroup: "报表中心"}
	require.NoError(t, db.Create(&api).Error)

	group := SysPermissionGroup{Name: "报表只读", Code: "report-read", Enabled: true, Revision: 1, BindingRevision: 1}
	require.NoError(t, db.Create(&group).Error)
	require.NoError(t, db.Create(&SysPermissionGroupAPI{PermissionGroupID: group.ID, APIID: api.ID}).Error)
	require.NoError(t, db.Create(&SysAuthorityPermissionGroup{AuthorityId: 5, PermissionGroupID: group.ID}).Error)

	e, err := newCasbinEnforcer()
	require.NoError(t, err)
	allowed, err := e.Enforce("5", api.Path, api.Method)
	require.NoError(t, err)
	require.True(t, allowed, "绑定且启用的权限组应贡献策略")

	// 重复加载不能丢失组策略，这就是采用适配器包装而非内存 AddPolicy 的原因。
	require.NoError(t, e.LoadPolicy())
	allowed, err = e.Enforce("5", api.Path, api.Method)
	require.NoError(t, err)
	require.True(t, allowed, "重新加载策略后组策略仍然生效")

	var stored int64
	require.NoError(t, db.Model(&adapter.CasbinRule{}).Where("v0 = ?", "5").Count(&stored).Error)
	require.Zero(t, stored, "组策略绝不能写入 casbin_rule")

	require.NoError(t, db.Model(&group).Update("enabled", false).Error)
	require.NoError(t, e.LoadPolicy())
	allowed, err = e.Enforce("5", api.Path, api.Method)
	require.NoError(t, err)
	require.False(t, allowed, "禁用组不再贡献策略")
}

func TestPermissionPolicyAdapterRejectsSavePolicy(t *testing.T) {
	newCasbinAdapterTestDB(t)
	e, err := newCasbinEnforcer()
	require.NoError(t, err)
	require.Error(t, e.SavePolicy(), "组合视图不允许整表写回 casbin_rule")
}
