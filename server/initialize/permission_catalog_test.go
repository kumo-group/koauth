package initialize

import (
	"testing"

	adapter "github.com/casbin/gorm-adapter/v3"
	"github.com/kumo-group/koauth/internal/testutil"
	"github.com/kumo-group/koauth/model/system"
	"github.com/stretchr/testify/require"
)

func TestEnsurePermissionCatalogRemovesLegacyAndDedupesAPIs(t *testing.T) {
	db := testutil.NewMemoryDB(t,
		&system.SysApi{},
		&system.SysAuthority{},
		&system.SysPermissionGroupAPI{},
		&system.SysPermissionGroupMenu{},
		&system.SysPermissionGroupButton{},
		&system.SysAuthorityPermissionGroup{},
		&system.SysPermissionMutationLock{},
		&adapter.CasbinRule{},
	)

	role := system.SysAuthority{AuthorityId: 888, AuthorityName: "超级管理员", DefaultRouter: "dashboard", PermissionRevision: 1}
	require.NoError(t, db.Create(&role).Error)

	legacy := system.SysApi{Path: "/flow/startTransitionExample", Method: "POST", ApiGroup: "流程中心"}
	require.NoError(t, db.Create(&legacy).Error)
	seeded := system.SysApi{Path: "/flow/createFlow", Method: "POST", ApiGroup: "流程管理"}
	require.NoError(t, db.Create(&seeded).Error)
	registered := system.SysApi{Path: "/flow/createFlow", Method: "POST", ApiGroup: "流程中心"}
	require.NoError(t, db.Create(&registered).Error)

	require.NoError(t, db.Create(&adapter.CasbinRule{
		Ptype: "p", V0: "888", V1: legacy.Path, V2: legacy.Method,
	}).Error)

	require.NoError(t, EnsurePermissionCatalog())

	var apis []system.SysApi
	require.NoError(t, db.Find(&apis, "path = ? AND method = ?", "/flow/createFlow", "POST").Error)
	require.Len(t, apis, 1)
	require.Equal(t, registered.ID, apis[0].ID)

	var legacyPolicies int64
	require.NoError(t, db.Model(&adapter.CasbinRule{}).
		Where("ptype = ? AND v1 = ? AND v2 = ?", "p", legacy.Path, legacy.Method).
		Count(&legacyPolicies).Error)
	require.Zero(t, legacyPolicies, "下线接口的单独策略应一并清理")

	var refreshed system.SysAuthority
	require.NoError(t, db.First(&refreshed, "authority_id = ?", 888).Error)
	require.Greater(t, refreshed.PermissionRevision, role.PermissionRevision, "受影响角色版本应递增")
}
