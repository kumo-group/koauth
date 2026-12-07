package initialize

import (
	"testing"

	adapter "github.com/casbin/gorm-adapter/v3"
	"github.com/kumo-group/koauth/internal/testutil"
	"github.com/kumo-group/koauth/model/system"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// newLogViewerTestDB 建出 ensureLogViewerData 完整链路所需的表：
// 资源目录、旧授权三表、角色与一次性种子标记。
func newLogViewerTestDB(t *testing.T) *gorm.DB {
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

func TestEnsureLogViewerDataIsIdempotent(t *testing.T) {
	db := newLogViewerTestDB(t)
	require.NoError(t, db.Create(&system.SysAuthority{AuthorityId: 888, AuthorityName: "超级管理员", DefaultRouter: "dashboard"}).Error)
	monitor := system.SysBaseMenu{Path: "monitor", Name: "monitor", Component: "view/routerHolder.vue"}
	require.NoError(t, db.Create(&monitor).Error)

	require.NoError(t, ensureLogViewerData(db))
	require.NoError(t, ensureLogViewerData(db))

	var apiCount int64
	require.NoError(t, db.Model(&system.SysApi{}).Where("path LIKE ?", "/logViewer/%").Count(&apiCount).Error)
	require.Equal(t, int64(3), apiCount)

	var menu system.SysBaseMenu
	require.NoError(t, db.Where("name = ?", "logViewer").First(&menu).Error)
	require.Equal(t, monitor.ID, menu.ParentId)

	var menuRoleCount int64
	require.NoError(t, db.Model(&system.SysAuthorityMenu{}).
		Where("sys_base_menu_id = ? AND sys_authority_authority_id = ?", menu.ID, "888").
		Count(&menuRoleCount).Error)
	require.Equal(t, int64(1), menuRoleCount)

	var policyCount int64
	require.NoError(t, db.Model(&adapter.CasbinRule{}).
		Where("ptype = ? AND v0 = ? AND v1 LIKE ? AND v2 = ?", "p", "888", "/logViewer/%", "GET").
		Count(&policyCount).Error)
	require.Equal(t, int64(3), policyCount)
}

func TestEnsureLogViewerDataRequiresMonitorMenu(t *testing.T) {
	db := newLogViewerTestDB(t)
	require.NoError(t, db.Create(&system.SysAuthority{AuthorityId: 888, AuthorityName: "超级管理员", DefaultRouter: "dashboard"}).Error)

	require.Error(t, ensureLogViewerData(db))
}
