package system

import (
	"context"
	"testing"

	adapter "github.com/casbin/gorm-adapter/v3"
	"github.com/kumo-group/koauth/internal/testutil"
	"github.com/kumo-group/koauth/model/system"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func newAPICatalogCleanupTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	return testutil.NewMemoryDBWithoutGlobal(t,
		&system.SysApi{},
		&system.SysAuthority{},
		&system.SysPermissionGroupAPI{},
		&system.SysPermissionGroupMenu{},
		&system.SysPermissionGroupButton{},
		&system.SysAuthorityPermissionGroup{},
		&adapter.CasbinRule{},
	)
}

func TestRemoveSysAPIsDropsCatalogGrantsAndPolicies(t *testing.T) {
	db := newAPICatalogCleanupTestDB(t)
	role := system.SysAuthority{AuthorityId: 888, AuthorityName: "超级管理员", PermissionRevision: 1}
	require.NoError(t, db.Create(&role).Error)

	stale := system.SysApi{Path: "/flow/startTransitionExample", Method: "POST", ApiGroup: "流程中心"}
	require.NoError(t, db.Create(&stale).Error)
	online := system.SysApi{Path: "/flow/work/start", Method: "POST", ApiGroup: "流程实例"}
	require.NoError(t, db.Create(&online).Error)

	require.NoError(t, db.Create(&system.SysPermissionGroupAPI{PermissionGroupID: 11, APIID: stale.ID}).Error)
	require.NoError(t, db.Create(&system.SysAuthorityPermissionGroup{AuthorityId: 888, PermissionGroupID: 11}).Error)
	require.NoError(t, db.Create(&adapter.CasbinRule{Ptype: "p", V0: "888", V1: stale.Path, V2: stale.Method}).Error)
	require.NoError(t, db.Create(&adapter.CasbinRule{Ptype: "p", V0: "888", V1: online.Path, V2: online.Method}).Error)

	removed, err := RemoveSysAPIs(context.Background(), db, []APIIdentity{
		{Path: stale.Path, Method: "post"},
	})
	require.NoError(t, err)
	require.Equal(t, 1, removed)

	var apis []system.SysApi
	require.NoError(t, db.Find(&apis).Error)
	require.Len(t, apis, 1)
	require.Equal(t, online.ID, apis[0].ID)

	var groupRefs int64
	require.NoError(t, db.Model(&system.SysPermissionGroupAPI{}).Count(&groupRefs).Error)
	require.Zero(t, groupRefs)

	var policies []adapter.CasbinRule
	require.NoError(t, db.Find(&policies).Error)
	require.Len(t, policies, 1)
	require.Equal(t, online.Path, policies[0].V1)

	var refreshed system.SysAuthority
	require.NoError(t, db.First(&refreshed, "authority_id = ?", 888).Error)
	require.Greater(t, refreshed.PermissionRevision, role.PermissionRevision, "直接持有与组持有角色都应递增版本")
}

func TestDedupeSysAPIsMergesDuplicateGrants(t *testing.T) {
	db := newAPICatalogCleanupTestDB(t)
	seeded := system.SysApi{Path: "/flow/createFlow", Method: "POST", ApiGroup: "流程管理"}
	require.NoError(t, db.Create(&seeded).Error)
	registered := system.SysApi{Path: "/flow/createFlow", Method: "POST", ApiGroup: "流程中心"}
	require.NoError(t, db.Create(&registered).Error)

	require.NoError(t, db.Create(&system.SysPermissionGroupAPI{PermissionGroupID: 11, APIID: seeded.ID}).Error)
	require.NoError(t, db.Create(&adapter.CasbinRule{Ptype: "p", V0: "888", V1: seeded.Path, V2: seeded.Method}).Error)

	deduped, err := DedupeSysAPIs(context.Background(), db)
	require.NoError(t, err)
	require.Equal(t, 1, deduped)

	var apis []system.SysApi
	require.NoError(t, db.Find(&apis).Error)
	require.Len(t, apis, 1)
	require.Equal(t, registered.ID, apis[0].ID, "应保留插件最新登记的那条记录")

	var groupRefs []system.SysPermissionGroupAPI
	require.NoError(t, db.Find(&groupRefs).Error)
	require.Len(t, groupRefs, 1)
	require.Equal(t, registered.ID, groupRefs[0].APIID)

	var policyCount int64
	require.NoError(t, db.Model(&adapter.CasbinRule{}).Count(&policyCount).Error)
	require.Equal(t, int64(1), policyCount, "Casbin 以 path+method 为身份，去重不应影响单独策略")
}
