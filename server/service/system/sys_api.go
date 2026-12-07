package system

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	gormadapter "github.com/casbin/gorm-adapter/v3"
	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/model/common"
	systemReq "github.com/kumo-group/koauth/model/request"
	systemRes "github.com/kumo-group/koauth/model/response"
	"github.com/kumo-group/koauth/model/system"
	"gorm.io/gorm"
)

//@author: [piexlmax](https://github.com/piexlmax)
//@function: CreateApi
//@description: 新增基础api
//@param: api model.SysApi
//@return: err error

type ApiService struct{}

var ApiServiceApp = new(ApiService)

func (apiService *ApiService) CreateApi(ctx context.Context, api system.SysApi) (system.SysApi, error) {
	if !errors.Is(global.KMA_DB.WithContext(ctx).Where("path = ? AND method = ?", api.Path, api.Method).First(&system.SysApi{}).Error, gorm.ErrRecordNotFound) {
		return system.SysApi{}, errors.New("存在相同api")
	}
	// Create 会把自增主键回写进 api,直接返回创建后的实体(含 ID),免去调用方二次回查
	err := global.KMA_DB.WithContext(ctx).Create(&api).Error
	return api, err
}

func (apiService *ApiService) GetApiGroups(ctx context.Context) (groups []string, groupApiMap map[string]string, err error) {
	var apis []system.SysApi
	err = global.KMA_DB.WithContext(ctx).Find(&apis).Error
	if err != nil {
		return
	}
	groupApiMap = make(map[string]string, 0)
	for i := range apis {
		pathArr := strings.Split(apis[i].Path, "/")
		newGroup := true
		for i2 := range groups {
			if groups[i2] == apis[i].ApiGroup {
				newGroup = false
			}
		}
		if newGroup {
			groups = append(groups, apis[i].ApiGroup)
		}
		groupApiMap[pathArr[1]] = apis[i].ApiGroup
	}
	return
}

func (apiService *ApiService) SyncApi(ctx context.Context) (newApis, deleteApis, ignoreApis []system.SysApi, err error) {
	newApis = make([]system.SysApi, 0)
	deleteApis = make([]system.SysApi, 0)
	ignoreApis = make([]system.SysApi, 0)
	var apis []system.SysApi
	err = global.KMA_DB.WithContext(ctx).Find(&apis).Error
	if err != nil {
		return
	}
	var ignores []system.SysIgnoreApi
	err = global.KMA_DB.WithContext(ctx).Find(&ignores).Error
	if err != nil {
		return
	}

	for i := range ignores {
		ignoreApis = append(ignoreApis, system.SysApi{
			Path:        ignores[i].Path,
			Description: "",
			ApiGroup:    "",
			Method:      ignores[i].Method,
		})
	}

	var cacheApis []system.SysApi
	for i := range global.KMA_ROUTERS {
		ignoresFlag := false
		for j := range ignores {
			if ignores[j].Path == global.KMA_ROUTERS[i].Path && ignores[j].Method == global.KMA_ROUTERS[i].Method {
				ignoresFlag = true
			}
		}
		if !ignoresFlag {
			cacheApis = append(cacheApis, system.SysApi{
				Path:   global.KMA_ROUTERS[i].Path,
				Method: global.KMA_ROUTERS[i].Method,
			})
		}
	}

	//对比数据库中的api和内存中的api，如果数据库中的api不存在于内存中，则把api放入删除数组，如果内存中的api不存在于数据库中，则把api放入新增数组
	for i := range cacheApis {
		var flag bool
		// 如果存在于内存不存在于api数组中
		for j := range apis {
			if cacheApis[i].Path == apis[j].Path && cacheApis[i].Method == apis[j].Method {
				flag = true
			}
		}
		if !flag {
			newApis = append(newApis, system.SysApi{
				Path:        cacheApis[i].Path,
				Description: "",
				ApiGroup:    "",
				Method:      cacheApis[i].Method,
			})
		}
	}

	for i := range apis {
		var flag bool
		// 如果存在于api数组不存在于内存
		for j := range cacheApis {
			if cacheApis[j].Path == apis[i].Path && cacheApis[j].Method == apis[i].Method {
				flag = true
			}
		}
		if !flag {
			deleteApis = append(deleteApis, apis[i])
		}
	}
	return
}

func (apiService *ApiService) IgnoreApi(ctx context.Context, ignoreApi system.SysIgnoreApi) (err error) {
	if ignoreApi.Flag {
		return global.KMA_DB.WithContext(ctx).Create(&ignoreApi).Error
	}
	return global.KMA_DB.WithContext(ctx).Unscoped().Delete(&ignoreApi, "path = ? AND method = ?", ignoreApi.Path, ignoreApi.Method).Error
}

func (apiService *ApiService) EnterSyncApi(ctx context.Context, syncApis systemRes.SysSyncApis) error {
	var ids []uint
	for _, api := range syncApis.DeleteApis {
		var current system.SysApi
		if err := global.KMA_DB.WithContext(ctx).Where("path = ? AND method = ?", api.Path, api.Method).First(&current).Error; err != nil {
			return err
		}
		ids = append(ids, current.ID)
	}
	return apiService.deleteAPIsAndCreate(ctx, ids, syncApis.NewApis)
}

//@author: [piexlmax](https://github.com/piexlmax)
//@function: DeleteApi
//@description: 删除基础api
//@param: api model.SysApi
//@return: err error

func (apiService *ApiService) DeleteApi(ctx context.Context, api system.SysApi) error {
	return apiService.deleteAPIsAndCreate(ctx, []uint{api.ID}, nil)
}

//@author: [piexlmax](https://github.com/piexlmax)
//@function: GetAPIInfoList
//@description: 分页获取数据,
//@param: api model.SysApi, info request.PageInfo, order string, desc bool
//@return: list interface{}, total int64, err error

func (apiService *ApiService) GetAPIInfoList(ctx context.Context, api system.SysApi, info common.PageInfo, order string, desc bool) (list interface{}, total int64, err error) {
	limit, offset := info.LimitOffset()
	db := global.KMA_DB.WithContext(ctx).Model(&system.SysApi{})
	var apiList []system.SysApi

	if api.Path != "" {
		db = db.Where("path LIKE ?", "%"+api.Path+"%")
	}

	if api.Description != "" {
		db = db.Where("description LIKE ?", "%"+api.Description+"%")
	}

	if api.Method != "" {
		db = db.Where("method = ?", api.Method)
	}

	if api.ApiGroup != "" {
		db = db.Where("api_group = ?", api.ApiGroup)
	}

	err = db.Count(&total).Error

	if err != nil {
		return apiList, total, err
	}

	db = db.Limit(limit).Offset(offset)
	OrderStr := "id desc"
	if order != "" {
		orderMap := make(map[string]bool, 5)
		orderMap["id"] = true
		orderMap["path"] = true
		orderMap["api_group"] = true
		orderMap["description"] = true
		orderMap["method"] = true
		if !orderMap[order] {
			err = fmt.Errorf("非法的排序字段: %v", order)
			return apiList, total, err
		}
		OrderStr = order
		if desc {
			OrderStr = order + " desc"
		}
	}
	err = db.Order(OrderStr).Find(&apiList).Error
	return apiList, total, err
}

//@author: [piexlmax](https://github.com/piexlmax)
//@function: GetAllApis
//@description: 获取所有的api
//@return:  apis []model.SysApi, err error

func (apiService *ApiService) GetAllApis(ctx context.Context, authorityID uint) (apis []system.SysApi, err error) {
	parentAuthorityID, err := AuthorityServiceApp.GetParentAuthorityID(ctx, authorityID)
	if err != nil {
		return nil, err
	}
	err = global.KMA_DB.WithContext(ctx).Order("id desc").Find(&apis).Error
	if err != nil || parentAuthorityID == 0 || !global.KMA_CONFIG.System.UseStrictAuth {
		return
	}
	// 严格模式下按角色的生效权限过滤：单独授权与权限组授予的 API 都可以继续下放。
	effective, err := loadRoleEffective(global.KMA_DB.WithContext(ctx), authorityID)
	if err != nil {
		return nil, err
	}
	allowed := make(map[string]bool, len(effective.APIs))
	for _, api := range effective.APIs {
		allowed[permissionAPIKey(api)] = true
	}
	authApis := make([]system.SysApi, 0, len(apis))
	for i := range apis {
		if allowed[permissionAPIKey(systemReq.CasbinInfo{Path: apis[i].Path, Method: apis[i].Method})] {
			authApis = append(authApis, apis[i])
		}
	}
	return authApis, nil
}

//@author: [piexlmax](https://github.com/piexlmax)
//@function: GetApiById
//@description: 根据id获取api
//@param: id float64
//@return: api model.SysApi, err error

func (apiService *ApiService) GetApiById(ctx context.Context, id int) (api system.SysApi, err error) {
	err = global.KMA_DB.WithContext(ctx).First(&api, "id = ?", id).Error
	return
}

//@author: [piexlmax](https://github.com/piexlmax)
//@function: UpdateApi
//@description: 根据id更新api
//@param: api model.SysApi
//@return: err error

func (apiService *ApiService) UpdateApi(ctx context.Context, api system.SysApi) error {
	var old system.SysApi
	if err := global.KMA_DB.WithContext(ctx).First(&old, "id = ?", api.ID).Error; err != nil {
		return err
	}
	roles, err := CasbinServiceApp.GetAuthoritiesByApi(ctx, old.Path, old.Method)
	if err != nil {
		return err
	}
	return system.WithPermissionPublication(roles, func() error {
		return global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if err := LockPermissionSourceMutation(ctx, tx); err != nil {
				return err
			}
			if err := tx.First(&old, "id = ?", api.ID).Error; err != nil {
				return err
			}
			roles, err = permissionAPIRolesTx(ctx, tx, []system.SysApi{old})
			if err != nil {
				return err
			}
			var duplicates int64
			if err := tx.Model(&system.SysApi{}).Where("id <> ? AND path = ? AND method = ?", api.ID, api.Path, api.Method).Count(&duplicates).Error; err != nil {
				return err
			}
			if duplicates != 0 {
				return errors.New("存在相同api路径")
			}
			identityChanged := old.Path != api.Path || old.Method != api.Method
			if identityChanged {
				// 单独授权以 path/method 存在 casbin_rule 中，改身份时必须同步迁移。
				if err := tx.Model(&gormadapter.CasbinRule{}).
					Where("ptype = 'p' AND v1 = ? AND v2 = ?", old.Path, old.Method).
					Updates(map[string]interface{}{"v1": api.Path, "v2": api.Method}).Error; err != nil {
					return err
				}
				if err := bumpPermissionResourceGroups(ctx, tx, []uint{api.ID}, nil, nil); err != nil {
					return err
				}
			}
			if err := tx.Model(&old).Updates(map[string]interface{}{"path": api.Path, "method": api.Method, "description": api.Description, "api_group": api.ApiGroup}).Error; err != nil {
				return err
			}
			if !identityChanged {
				return nil
			}
			return bumpPermissionAffectedRoles(ctx, tx, roles, []uint{api.ID}, nil, nil)
		})
	})
}

//@author: [piexlmax](https://github.com/piexlmax)
//@function: DeleteApisByIds
//@description: 删除选中API
//@param: apis []model.SysApi
//@return: err error

func (apiService *ApiService) DeleteApisByIds(ctx context.Context, ids common.IdsReq) error {
	apiIDs := make([]uint, 0, len(ids.Ids))
	for _, id := range ids.Ids {
		if id <= 0 {
			return errors.New("API ID不合法")
		}
		apiIDs = append(apiIDs, uint(id))
	}
	return apiService.deleteAPIsAndCreate(ctx, apiIDs, nil)
}

// deleteAPIsAndCreate is shared by single deletion, bulk deletion and route
// synchronization so none of those paths can leave group/source references.
func (apiService *ApiService) deleteAPIsAndCreate(ctx context.Context, ids []uint, create []system.SysApi) error {
	var apis []system.SysApi
	if len(ids) > 0 {
		if err := global.KMA_DB.WithContext(ctx).Find(&apis, "id in ?", ids).Error; err != nil {
			return err
		}
		if len(apis) != len(uniquePermissionIDs(ids)) {
			return errors.New("存在已删除的API")
		}
	}
	var roles []uint
	for _, api := range apis {
		affected, err := CasbinServiceApp.GetAuthoritiesByApi(ctx, api.Path, api.Method)
		if err != nil {
			return err
		}
		roles = append(roles, affected...)
	}
	roles = uniquePermissionIDs(roles)
	return system.WithPermissionPublication(roles, func() error {
		return global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if err := LockPermissionSourceMutation(ctx, tx); err != nil {
				return err
			}
			if len(ids) > 0 {
				if err := tx.Find(&apis, "id in ?", ids).Error; err != nil {
					return err
				}
				if len(apis) != len(uniquePermissionIDs(ids)) {
					return errors.New("存在已删除的API")
				}
			}
			var rolesErr error
			roles, rolesErr = permissionAPIRolesTx(ctx, tx, apis)
			if rolesErr != nil {
				return rolesErr
			}
			if err := EnsurePermissionResourcesUnreferenced(ctx, tx, "api", ids); err != nil {
				return err
			}
			for _, api := range apis {
				if err := tx.Delete(&gormadapter.CasbinRule{}, "ptype = 'p' AND v1 = ? AND v2 = ?", api.Path, api.Method).Error; err != nil {
					return err
				}
			}
			if len(ids) > 0 {
				if err := tx.Delete(&system.SysApi{}, "id in ?", ids).Error; err != nil {
					return err
				}
			}
			if len(create) > 0 {
				if err := tx.Create(&create).Error; err != nil {
					return err
				}
			}
			return bumpAuthorityRevisions(ctx, tx, roles)
		})
	})
}

func uniquePermissionIDs(ids []uint) []uint {
	seen := make(map[uint]bool)
	result := make([]uint, 0, len(ids))
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			result = append(result, id)
		}
	}
	return result
}

func permissionAPIRolesTx(ctx context.Context, tx *gorm.DB, apis []system.SysApi) ([]uint, error) {
	var roles []uint
	for _, api := range apis {
		var ids []string
		if err := tx.WithContext(ctx).Table("casbin_rule").Where("ptype = 'p' AND v1 = ? AND v2 = ?", api.Path, api.Method).Pluck("v0", &ids).Error; err != nil {
			return nil, err
		}
		for _, value := range ids {
			id, err := strconv.ParseUint(value, 10, 64)
			if err != nil {
				return nil, errors.New("API有效策略包含非法角色ID")
			}
			roles = append(roles, uint(id))
		}
	}
	return uniquePermissionIDs(roles), nil
}
