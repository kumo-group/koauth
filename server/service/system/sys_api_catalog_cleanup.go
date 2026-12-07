package system

import (
	"context"
	"errors"
	"strconv"
	"strings"

	adapter "github.com/casbin/gorm-adapter/v3"
	req "github.com/kumo-group/koauth/model/request"
	model "github.com/kumo-group/koauth/model/system"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// APIIdentity 描述一个接口的身份。权限目录、Casbin 与直接授权都以
// path+method 作为稳定身份，同一身份只应存在一条 sys_apis 记录。
type APIIdentity struct {
	Path   string
	Method string
}

// RemoveSysAPIs 删除已经下线的接口目录记录、权限组成员与 Casbin 单独策略，
// 并递增受影响角色（直接持有 ∪ 组持有）的权限版本。
// 调用方必须已持有 LockPermissionSourceMutation。
func RemoveSysAPIs(ctx context.Context, db *gorm.DB, endpoints []APIIdentity) (int, error) {
	db = db.WithContext(ctx)
	removed := 0
	var affected []uint
	for _, endpoint := range endpoints {
		path := strings.TrimSpace(endpoint.Path)
		method := strings.ToUpper(strings.TrimSpace(endpoint.Method))
		if path == "" || method == "" {
			continue
		}

		var apis []model.SysApi
		if err := db.Where("path = ? AND method = ?", path, method).Find(&apis).Error; err != nil {
			return removed, err
		}
		ids := make([]uint, 0, len(apis))
		for _, api := range apis {
			ids = append(ids, api.ID)
		}
		direct, err := permissionAPIHolders(db, path, method)
		if err != nil {
			return removed, err
		}
		bound, err := groupBoundAuthorityIDs(ctx, db, ids, nil, nil)
		if err != nil {
			return removed, err
		}
		affected = append(affected, direct...)
		affected = append(affected, bound...)

		if len(ids) > 0 {
			if err := db.Where("api_id IN ?", ids).Delete(&model.SysPermissionGroupAPI{}).Error; err != nil {
				return removed, err
			}
		}
		if err := db.Where("ptype = ? AND v1 = ? AND v2 = ?", "p", path, method).
			Delete(&adapter.CasbinRule{}).Error; err != nil {
			return removed, err
		}
		if len(ids) == 0 {
			continue
		}
		if err := db.Where("id IN ?", ids).Delete(&model.SysApi{}).Error; err != nil {
			return removed, err
		}
		removed += len(ids)
	}
	if err := bumpAuthorityRevisions(ctx, db, affected); err != nil {
		return removed, err
	}
	return removed, nil
}

// DedupeSysAPIs 按 path+method 合并重复的接口目录记录。保留 ID 最大的一条
// （插件每次启动都会刷新该条），并把直接授权与权限组引用改指向保留记录。
// 有效权限仍按 path+method 计算，因此合并不会改变任何角色的实际权限。
// 调用方必须已持有 LockPermissionSourceMutation。
func DedupeSysAPIs(ctx context.Context, db *gorm.DB) (int, error) {
	db = db.WithContext(ctx)
	var apis []model.SysApi
	if err := db.Order("id").Find(&apis).Error; err != nil {
		return 0, err
	}

	kept := make(map[string]model.SysApi, len(apis))
	dropped := make([]model.SysApi, 0)
	for _, api := range apis {
		key := apiIdentityKey(api.Path, api.Method)
		current, exists := kept[key]
		if !exists {
			kept[key] = api
			continue
		}
		if api.ID > current.ID {
			dropped = append(dropped, current)
			kept[key] = api
			continue
		}
		dropped = append(dropped, api)
	}

	for _, stale := range dropped {
		target := kept[apiIdentityKey(stale.Path, stale.Method)]
		if err := repointGroupAPI(db, stale.ID, target.ID); err != nil {
			return 0, err
		}
		if err := db.Where("id = ?", stale.ID).Delete(&model.SysApi{}).Error; err != nil {
			return 0, err
		}
	}
	return len(dropped), nil
}

// permissionAPIHolders returns roles holding a direct casbin policy for the
// given path and method.
func permissionAPIHolders(db *gorm.DB, path, method string) ([]uint, error) {
	var values []string
	if err := db.Table("casbin_rule").Where("ptype = 'p' AND v1 = ? AND v2 = ?", path, method).Pluck("v0", &values).Error; err != nil {
		return nil, err
	}
	roles := make([]uint, 0, len(values))
	for _, value := range values {
		id, err := strconv.ParseUint(value, 10, 64)
		if err != nil {
			return nil, errors.New("Casbin 策略包含非法角色ID")
		}
		roles = append(roles, uint(id))
	}
	return uniquePermissionIDs(roles), nil
}

func apiIdentityKey(path, method string) string {
	return permissionAPIKey(req.CasbinInfo{
		Path:   strings.TrimSpace(path),
		Method: strings.ToUpper(strings.TrimSpace(method)),
	})
}

func repointGroupAPI(db *gorm.DB, staleID, targetID uint) error {
	var rows []model.SysPermissionGroupAPI
	if err := db.Where("api_id = ?", staleID).Find(&rows).Error; err != nil {
		return err
	}
	for _, row := range rows {
		next := model.SysPermissionGroupAPI{PermissionGroupID: row.PermissionGroupID, APIID: targetID}
		if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&next).Error; err != nil {
			return err
		}
		if err := db.Where("permission_group_id = ? AND api_id = ?", row.PermissionGroupID, staleID).
			Delete(&model.SysPermissionGroupAPI{}).Error; err != nil {
			return err
		}
	}
	return nil
}
