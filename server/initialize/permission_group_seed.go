package initialize

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/model/system"
	systemService "github.com/kumo-group/koauth/service/system"
	"github.com/kumo-group/koauth/utils/datascope"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var permissionGroupAPIs = []system.SysApi{
	{ApiGroup: "权限组", Method: "POST", Path: "/permissionGroup/list", Description: "分页查询权限组"},
	{ApiGroup: "权限组", Method: "POST", Path: "/permissionGroup/get", Description: "查看权限组定义"},
	{ApiGroup: "权限组", Method: "POST", Path: "/permissionGroup/create", Description: "创建权限组"},
	{ApiGroup: "权限组", Method: "PUT", Path: "/permissionGroup/update", Description: "修改权限组并更新引用角色"},
	{ApiGroup: "权限组", Method: "POST", Path: "/permissionGroup/preview", Description: "预览权限组变更影响"},
	{ApiGroup: "权限组", Method: "POST", Path: "/permissionGroup/copy", Description: "复制权限组定义"},
	{ApiGroup: "权限组", Method: "DELETE", Path: "/permissionGroup/delete", Description: "删除无引用权限组"},
	{ApiGroup: "权限组", Method: "POST", Path: "/permissionGroup/references", Description: "查看权限组引用角色"},
	{ApiGroup: "角色授权", Method: "POST", Path: "/authorityPermission/catalog", Description: "获取可授权资源目录"},
	{ApiGroup: "角色授权", Method: "POST", Path: "/authorityPermission/get", Description: "读取角色来源和有效权限"},
	{ApiGroup: "角色授权", Method: "POST", Path: "/authorityPermission/preview", Description: "预览角色混合授权"},
	{ApiGroup: "角色授权", Method: "PUT", Path: "/authorityPermission/save", Description: "统一保存角色混合授权"},
}

func EnsurePermissionGroupData() error {
	if global.KMA_DB == nil {
		return nil
	}
	return system.WithPermissionPublication([]uint{888}, func() error {
		return ensurePermissionGroupData(global.KMA_DB)
	})
}

func ensurePermissionGroupData(db *gorm.DB) error {
	ctx := datascope.WithSystem(context.Background())
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if tx.Migrator().HasTable(&system.SysPermissionMutationLock{}) {
			if err := systemService.LockPermissionSourceMutation(ctx, tx); err != nil {
				return err
			}
		}

		var apiIDs []uint
		for _, definition := range permissionGroupAPIs {
			var api system.SysApi
			if err := tx.Where("path = ? AND method = ?", definition.Path, definition.Method).Attrs(definition).FirstOrCreate(&api).Error; err != nil {
				return err
			}
			apiIDs = append(apiIDs, api.ID)
		}
		var parent system.SysBaseMenu
		if err := tx.Where("name = ?", "permission").First(&parent).Error; err != nil {
			return fmt.Errorf("find permission menu: %w", err)
		}
		menu := system.SysBaseMenu{
			MenuLevel: 1, ParentId: parent.ID, Path: "permissionGroup", Name: "permissionGroup",
			Component: "view/superAdmin/permissionGroup/index.vue", Sort: 5,
			Meta: system.Meta{Title: "权限组", Icon: "role-kma"},
		}
		result := tx.Where("name = ?", menu.Name).Attrs(menu).FirstOrCreate(&menu)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			// 已有功能的库可能早于 seed 标记；仅补标记，不能把人工撤权当作待补授权。
			return tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&system.SysPermissionMetadataSeed{
				Key: "permission-group-admin", AuthorityId: 888, SeededAt: time.Now(),
			}).Error
		}
		return ensureMetadataDirectGrants(ctx, tx, "permission-group-admin", 888, apiIDs, []uint{menu.ID, parent.ID})
	})
}

// ensureMetadataDirectGrants 向角色的旧三表幂等补齐内置授权。标记只写一次，
// 管理员之后撤销内置权限不会被下一次启动复活。
func ensureMetadataDirectGrants(ctx context.Context, tx *gorm.DB, seedKey string, roleID uint, apiIDs, menuIDs []uint) error {
	var marker system.SysPermissionMetadataSeed
	markerErr := tx.Where(&system.SysPermissionMetadataSeed{Key: seedKey}).First(&marker).Error
	if markerErr == nil {
		return nil
	}
	if !errors.Is(markerErr, gorm.ErrRecordNotFound) {
		return markerErr
	}
	markSeeded := func() error {
		return tx.Create(&system.SysPermissionMetadataSeed{Key: seedKey, AuthorityId: roleID, SeededAt: time.Now()}).Error
	}
	var role system.SysAuthority
	if err := tx.First(&role, "authority_id = ?", roleID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return markSeeded()
		}
		return err
	}
	changed, err := systemService.EnsureRoleIndividualGrants(ctx, tx, roleID, apiIDs, menuIDs, nil)
	if err != nil {
		return err
	}
	if changed {
		if err := systemService.BumpAuthorityPermissionRevisions(ctx, tx, []uint{roleID}); err != nil {
			return err
		}
	}
	return markSeeded()
}

// First installation uses the same idempotent metadata seed after all legacy
// API/menu/role initializers have completed.
type permissionMetadataInitializer struct{}

func init() {
	systemService.RegisterInit(systemService.InitOrderExternal-2, &permissionMetadataInitializer{})
}

func (*permissionMetadataInitializer) InitializerName() string { return "permission_group_metadata" }
func (*permissionMetadataInitializer) MigrateTable(ctx context.Context) (context.Context, error) {
	return ctx, nil
}
func (*permissionMetadataInitializer) TableCreated(context.Context) bool { return true }
func (*permissionMetadataInitializer) DataInserted(context.Context) bool { return false }
func (*permissionMetadataInitializer) InitializeData(ctx context.Context) (context.Context, error) {
	db, ok := ctx.Value("db").(*gorm.DB)
	if !ok {
		return ctx, systemService.ErrMissingDBContext
	}
	if err := ensureLogViewerData(db); err != nil {
		return ctx, err
	}
	return ctx, ensurePermissionGroupData(db)
}
