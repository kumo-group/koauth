package system

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/kumo-group/koauth/core/global"
	systemReq "github.com/kumo-group/koauth/model/request"
	"github.com/kumo-group/koauth/model/response"
	"github.com/kumo-group/koauth/model/system"
	"github.com/kumo-group/koauth/utils/datascope"
	"gorm.io/gorm"
)

var ErrRoleExistence = errors.New("存在相同角色id")

//@author: [piexlmax](https://github.com/piexlmax)
//@function: CreateAuthority
//@description: 创建一个角色
//@param: auth model.SysAuthority
//@return: authority system.SysAuthority, err error

type AuthorityService struct{}

var AuthorityServiceApp = new(AuthorityService)

func (authorityService *AuthorityService) CreateAuthority(ctx context.Context, actorID uint, auth system.SysAuthority) (authority system.SysAuthority, err error) {
	if err = authorityService.checkNewAuthorityParent(ctx, actorID, auth.AuthorityId, auth.ParentId); err != nil {
		return auth, err
	}
	auth.PermissionRevision = 0
	auth.SysBaseMenus = nil
	auth.Users = nil
	auth.Children = nil
	err = system.WithPermissionPublication([]uint{auth.AuthorityId}, func() error {
		return global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if err := LockPermissionSourceMutation(ctx, tx); err != nil {
				return err
			}
			if err := checkNewAuthorityParentDB(ctx, tx, actorID, auth.AuthorityId, auth.ParentId); err != nil {
				return err
			}
			var count int64
			if err := tx.Model(&system.SysAuthority{}).Where("authority_id = ?", auth.AuthorityId).Count(&count).Error; err != nil {
				return err
			}
			if count != 0 {
				return ErrRoleExistence
			}
			if err := tx.Create(&auth).Error; err != nil {
				return err
			}
			var menus []system.SysBaseMenu
			if err := tx.Where("name = ?", "dashboard").Find(&menus).Error; err != nil {
				return err
			}
			if err := tx.Model(&auth).Association("SysBaseMenus").Replace(&menus); err != nil {
				return err
			}
			rules := make([][]string, 0)
			for _, api := range systemReq.DefaultCasbin() {
				rules = append(rules, []string{strconv.FormatUint(uint64(auth.AuthorityId), 10), api.Path, api.Method})
			}
			if err := CasbinServiceApp.AddPolicies(tx, rules); err != nil {
				return err
			}
			return ValidateRolePermissionSources(ctx, tx, actorID, auth.AuthorityId)
		})
	})
	return auth, err
}

//@author: [piexlmax](https://github.com/piexlmax)
//@function: CopyAuthority
//@description: 复制一个角色
//@param: copyInfo response.SysAuthorityCopyResponse
//@return: authority system.SysAuthority, err error

func (authorityService *AuthorityService) CopyAuthority(ctx context.Context, actorID uint, copyInfo response.SysAuthorityCopyResponse) (authority system.SysAuthority, err error) {
	if err = authorityService.CheckAuthorityIDAuth(ctx, actorID, copyInfo.OldAuthorityId); err != nil {
		return authority, err
	}
	if err = authorityService.checkNewAuthorityParent(ctx, actorID, copyInfo.Authority.AuthorityId, copyInfo.Authority.ParentId); err != nil {
		return authority, err
	}
	auth := copyInfo.Authority
	auth.SysBaseMenus = nil
	auth.Users = nil
	auth.Children = nil
	auth.PermissionRevision = 0
	err = system.WithPermissionPublication([]uint{auth.AuthorityId}, func() error {
		return global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if err := LockPermissionSourceMutation(ctx, tx); err != nil {
				return err
			}
			if err := checkAuthorityIDAuthDB(ctx, tx, actorID, copyInfo.OldAuthorityId); err != nil {
				return err
			}
			if auth.DefaultRouter == "" {
				var sourceRole system.SysAuthority
				if err := tx.First(&sourceRole, "authority_id = ?", copyInfo.OldAuthorityId).Error; err != nil {
					return err
				}
				auth.DefaultRouter = sourceRole.DefaultRouter
			}
			if err := checkNewAuthorityParentDB(ctx, tx, actorID, auth.AuthorityId, auth.ParentId); err != nil {
				return err
			}
			var count int64
			if err := tx.Model(&system.SysAuthority{}).Where("authority_id = ?", auth.AuthorityId).Count(&count).Error; err != nil {
				return err
			}
			if count != 0 {
				return ErrRoleExistence
			}
			if err := tx.Create(&auth).Error; err != nil {
				return err
			}
			if err := CopyRolePermissionSources(ctx, tx, copyInfo.OldAuthorityId, auth.AuthorityId); err != nil {
				return err
			}
			return ValidateRolePermissionSources(ctx, tx, actorID, auth.AuthorityId)
		})
	})
	return auth, err
}

//@author: [piexlmax](https://github.com/piexlmax)
//@function: UpdateAuthority
//@description: 更改一个角色
//@param: auth model.SysAuthority
//@return: authority system.SysAuthority, err error

func (authorityService *AuthorityService) UpdateAuthority(ctx context.Context, actorID uint, auth system.SysAuthority) (authority system.SysAuthority, err error) {
	if err = authorityService.CheckAuthorityIDAuth(ctx, actorID, auth.AuthorityId); err != nil {
		return authority, err
	}
	if auth.ParentId != nil {
		if err = authorityService.checkNewAuthorityParent(ctx, actorID, auth.AuthorityId, auth.ParentId); err != nil {
			return authority, err
		}
	}
	err = system.WithPermissionPublication([]uint{auth.AuthorityId}, func() error {
		return global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if err := LockPermissionSourceMutation(ctx, tx); err != nil {
				return err
			}
			if err := checkAuthorityIDAuthDB(ctx, tx, actorID, auth.AuthorityId); err != nil {
				return err
			}
			if auth.ParentId != nil {
				if err := checkNewAuthorityParentDB(ctx, tx, actorID, auth.AuthorityId, auth.ParentId); err != nil {
					return err
				}
			}
			if err := tx.Where("authority_id = ?", auth.AuthorityId).First(&authority).Error; err != nil {
				return err
			}
			updates := map[string]interface{}{"authority_name": auth.AuthorityName}
			if auth.ParentId != nil {
				updates["parent_id"] = *auth.ParentId
			}
			if auth.DefaultRouter != "" {
				// 生效菜单包含单独授权与权限组，默认首页两者都算已授权。
				effective, err := loadRoleEffective(tx, auth.AuthorityId)
				if err != nil {
					return err
				}
				var count int64
				err = tx.Table("sys_base_menus AS m").
					Where("m.id IN ? AND m.name = ? AND m.deleted_at IS NULL", effective.MenuIDs, auth.DefaultRouter).
					Where("NOT EXISTS (SELECT 1 FROM sys_base_menus child WHERE child.parent_id = m.id AND child.deleted_at IS NULL)").Count(&count).Error
				if err != nil {
					return err
				}
				if count == 0 || strings.HasPrefix(auth.DefaultRouter, "http://") || strings.HasPrefix(auth.DefaultRouter, "https://") {
					return errors.New("默认首页必须是已授权的可进入菜单")
				}
				updates["default_router"] = auth.DefaultRouter
			}
			updates["permission_revision"] = gorm.Expr("permission_revision + 1")
			if err := tx.Model(&authority).Updates(updates).Error; err != nil {
				return err
			}
			return tx.First(&authority, "authority_id = ?", auth.AuthorityId).Error
		})
	})
	return authority, err
}

//@author: [piexlmax](https://github.com/piexlmax)
//@function: DeleteAuthority
//@description: 删除角色
//@param: auth *model.SysAuthority
//@return: err error

func (authorityService *AuthorityService) DeleteAuthority(ctx context.Context, actorID uint, auth *system.SysAuthority) error {
	if err := authorityService.CheckAuthorityIDAuth(ctx, actorID, auth.AuthorityId); err != nil {
		return err
	}
	return system.WithPermissionPublication([]uint{auth.AuthorityId}, func() error {
		return global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if err := LockPermissionSourceMutation(ctx, tx); err != nil {
				return err
			}
			if err := checkAuthorityIDAuthDB(ctx, tx, actorID, auth.AuthorityId); err != nil {
				return err
			}
			if err := tx.Preload("Users").First(auth, "authority_id = ?", auth.AuthorityId).Error; err != nil {
				return err
			}
			if len(auth.Users) != 0 {
				return errors.New("此角色有用户正在使用禁止删除")
			}
			var count int64
			if err := tx.Model(&system.SysUser{}).Where("authority_id = ?", auth.AuthorityId).Count(&count).Error; err != nil {
				return err
			}
			if count != 0 {
				return errors.New("此角色有用户正在使用禁止删除")
			}
			if err := tx.Model(&system.SysAuthority{}).Where("parent_id = ?", auth.AuthorityId).Count(&count).Error; err != nil {
				return err
			}
			if count != 0 {
				return errors.New("此角色存在子角色不允许删除")
			}
			if err := DeleteRolePermissionSources(ctx, tx, auth.AuthorityId); err != nil {
				return err
			}
			if err := tx.Delete(&system.SysAuthorityMenu{}, "sys_authority_authority_id = ?", auth.AuthorityId).Error; err != nil {
				return err
			}
			if err := tx.Delete(&system.SysAuthorityBtn{}, "authority_id = ?", auth.AuthorityId).Error; err != nil {
				return err
			}
			if err := tx.Delete(&system.SysUserAuthority{}, "sys_authority_authority_id = ?", auth.AuthorityId).Error; err != nil {
				return err
			}
			if err := CasbinServiceApp.RemoveFilteredPolicy(tx, strconv.FormatUint(uint64(auth.AuthorityId), 10)); err != nil {
				return err
			}
			return tx.Unscoped().Delete(auth, "authority_id = ?", auth.AuthorityId).Error
		})
	})
}

//@author: [piexlmax](https://github.com/piexlmax)
//@function: GetAuthorityInfoList
//@description: 分页获取数据
//@param: info request.PageInfo
//@return: list interface{}, total int64, err error

func (authorityService *AuthorityService) GetAuthorityInfoList(ctx context.Context, authorityID uint) (list []system.SysAuthority, err error) {
	var authority system.SysAuthority
	err = global.KMA_DB.WithContext(ctx).Where("authority_id = ?", authorityID).First(&authority).Error
	if err != nil {
		return nil, err
	}
	var authorities []system.SysAuthority
	db := global.KMA_DB.WithContext(ctx).Model(&system.SysAuthority{})
	if global.KMA_CONFIG.System.UseStrictAuth {
		// 当开启了严格树形结构后
		if *authority.ParentId == 0 {
			// 只有顶级角色可以修改自己的权限和以下权限
			err = db.Where("authority_id = ?", authorityID).Find(&authorities).Error
		} else {
			// 非顶级角色只能修改以下权限
			err = db.Where("parent_id = ?", authorityID).Find(&authorities).Error
		}
	} else {
		err = db.Where("parent_id = ?", "0").Find(&authorities).Error
	}

	for k := range authorities {
		err = authorityService.findChildrenAuthority(ctx, &authorities[k])
	}
	return authorities, err
}

//@author: [piexlmax](https://github.com/piexlmax)
//@function: GetAuthorityInfoList
//@description: 分页获取数据
//@param: info request.PageInfo
//@return: list interface{}, total int64, err error

func (authorityService *AuthorityService) GetStructAuthorityList(ctx context.Context, authorityID uint) (list []uint, err error) {
	var auth system.SysAuthority
	_ = global.KMA_DB.WithContext(ctx).First(&auth, "authority_id = ?", authorityID).Error
	var authorities []system.SysAuthority
	err = global.KMA_DB.WithContext(ctx).Where("parent_id = ?", authorityID).Find(&authorities).Error
	if len(authorities) > 0 {
		for k := range authorities {
			list = append(list, authorities[k].AuthorityId)
			childrenList, err := authorityService.GetStructAuthorityList(ctx, authorities[k].AuthorityId)
			if err == nil {
				list = append(list, childrenList...)
			}
		}
	}
	if *auth.ParentId == 0 {
		list = append(list, authorityID)
	}
	return list, err
}

func (authorityService *AuthorityService) CheckAuthorityIDAuth(ctx context.Context, authorityID, targetID uint) error {
	return checkAuthorityIDAuthDB(ctx, global.KMA_DB, authorityID, targetID)
}

//@author: [piexlmax](https://github.com/piexlmax)
//@function: GetAuthorityInfo
//@description: 获取所有角色信息
//@param: auth model.SysAuthority
//@return: sa system.SysAuthority, err error

func (authorityService *AuthorityService) GetAuthorityInfo(ctx context.Context, auth system.SysAuthority) (sa system.SysAuthority, err error) {
	err = global.KMA_DB.WithContext(ctx).Where("authority_id = ?", auth.AuthorityId).First(&sa).Error
	return sa, err
}

// SetDataScope 设置角色数据权限。data_scope 取值见 datascope 包常量;
// 档位为"自定义部门集"(5)时以 deptIds 全量覆盖角色的部门集, 其余档位清空部门集避免残留。
func (authorityService *AuthorityService) SetDataScope(ctx context.Context, authorityID uint, dataScope int, deptIds []uint) error {
	return global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&system.SysAuthority{}).
			Where("authority_id = ?", authorityID).
			Update("data_scope", dataScope).Error; err != nil {
			return err
		}
		if err := tx.Delete(&[]system.SysAuthorityDepartment{}, "sys_authority_authority_id = ?", authorityID).Error; err != nil {
			return err
		}
		if dataScope == datascope.ScopeCustom && len(deptIds) > 0 {
			records := make([]system.SysAuthorityDepartment, 0, len(deptIds))
			for _, d := range deptIds {
				records = append(records, system.SysAuthorityDepartment{
					SysAuthorityAuthorityId: authorityID, SysDepartmentId: d,
				})
			}
			if err := tx.Create(&records).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// GetDataScopeDepts 获取角色"自定义部门集"配置的部门ID列表
func (authorityService *AuthorityService) GetDataScopeDepts(ctx context.Context, authorityID uint) (ids []uint, err error) {
	err = global.KMA_DB.WithContext(ctx).Model(&system.SysAuthorityDepartment{}).
		Where("sys_authority_authority_id = ?", authorityID).Pluck("sys_department_id", &ids).Error
	return
}

//@author: [piexlmax](https://github.com/piexlmax)
//@function: SetMenuAuthority
//@description: 菜单与角色绑定
//@param: auth *model.SysAuthority
//@return: error

func (authorityService *AuthorityService) SetMenuAuthority(ctx context.Context, actorID uint, auth *system.SysAuthority) error {
	ids := make([]uint, 0, len(auth.SysBaseMenus))
	for _, menu := range auth.SysBaseMenus {
		ids = append(ids, menu.ID)
	}
	return AuthorityPermissionServiceApp.SetDirectMenus(ctx, actorID, auth.AuthorityId, ids)
}

//@author: [piexlmax](https://github.com/piexlmax)
//@function: findChildrenAuthority
//@description: 查询子角色
//@param: authority *model.SysAuthority
//@return: err error

func (authorityService *AuthorityService) findChildrenAuthority(ctx context.Context, authority *system.SysAuthority) (err error) {
	err = global.KMA_DB.WithContext(ctx).Where("parent_id = ?", authority.AuthorityId).Find(&authority.Children).Error
	if len(authority.Children) > 0 {
		for k := range authority.Children {
			err = authorityService.findChildrenAuthority(ctx, &authority.Children[k])
		}
	}
	return err
}

func (authorityService *AuthorityService) GetParentAuthorityID(ctx context.Context, authorityID uint) (parentID uint, err error) {
	var authority system.SysAuthority
	err = global.KMA_DB.WithContext(ctx).Where("authority_id = ?", authorityID).First(&authority).Error
	if err != nil {
		return
	}
	return *authority.ParentId, nil
}

// GetUserIdsByAuthorityId 获取拥有指定角色的所有用户ID
func (authorityService *AuthorityService) GetUserIdsByAuthorityId(ctx context.Context, authorityId uint) (userIds []uint, err error) {
	var records []system.SysUserAuthority
	err = global.KMA_DB.WithContext(ctx).Where("sys_authority_authority_id = ?", authorityId).Find(&records).Error
	if err != nil {
		return nil, err
	}
	for _, r := range records {
		userIds = append(userIds, r.SysUserId)
	}
	return userIds, nil
}

// SetRoleUsers 全量覆盖某角色关联的用户列表
// 入参：角色ID + 目标用户ID列表，保存时将该角色的关联关系完全替换为传入列表
func (authorityService *AuthorityService) SetRoleUsers(ctx context.Context, authorityId uint, userIds []uint) error {
	return global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. 查出当前拥有该角色的所有用户ID
		var existingRecords []system.SysUserAuthority
		if err := tx.Where("sys_authority_authority_id = ?", authorityId).Find(&existingRecords).Error; err != nil {
			return err
		}

		currentSet := make(map[uint]struct{})
		for _, r := range existingRecords {
			currentSet[r.SysUserId] = struct{}{}
		}

		targetSet := make(map[uint]struct{})
		for _, id := range userIds {
			targetSet[id] = struct{}{}
		}

		// 2. 删除该角色所有已有的用户关联
		if err := tx.Delete(&system.SysUserAuthority{}, "sys_authority_authority_id = ?", authorityId).Error; err != nil {
			return err
		}

		// 3. 对被移除的用户：若该角色是其主角色，则将主角色切换为其剩余的其他角色
		for userId := range currentSet {
			if _, ok := targetSet[userId]; ok {
				continue // 仍在目标列表中，不处理
			}
			var user system.SysUser
			if err := tx.First(&user, "id = ?", userId).Error; err != nil {
				continue
			}
			if user.AuthorityId == authorityId {
				// 从剩余关联（已删除当前角色后）中找另一个角色作为主角色
				var another system.SysUserAuthority
				if err := tx.Where("sys_user_id = ?", userId).First(&another).Error; err != nil {
					// 没有其他角色，主角色保持不变，不做处理
					continue
				}
				if err := tx.Model(&system.SysUser{}).Where("id = ?", userId).
					Update("authority_id", another.SysAuthorityAuthorityId).Error; err != nil {
					return err
				}
			}
		}

		// 4. 批量插入新的关联记录
		if len(userIds) > 0 {
			newRecords := make([]system.SysUserAuthority, 0, len(userIds))
			for _, userId := range userIds {
				newRecords = append(newRecords, system.SysUserAuthority{
					SysUserId:               userId,
					SysAuthorityAuthorityId: authorityId,
				})
			}
			if err := tx.Create(&newRecords).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

// checkNewAuthorityParent preserves the existing strict delegation boundary and
// rejects cycles without introducing runtime role inheritance.
func (authorityService *AuthorityService) checkNewAuthorityParent(ctx context.Context, actorID, targetID uint, parent *uint) error {
	return checkNewAuthorityParentDB(ctx, global.KMA_DB, actorID, targetID, parent)
}

func checkNewAuthorityParentDB(ctx context.Context, db *gorm.DB, actorID, targetID uint, parent *uint) error {
	if parent == nil {
		return errors.New("父角色不能为空")
	}
	if *parent == targetID {
		return errors.New("不能把角色设为自身的父角色")
	}
	if global.KMA_CONFIG.System.UseStrictAuth && *parent == 0 && actorID == targetID {
		var existing system.SysAuthority
		if err := db.WithContext(ctx).First(&existing, "authority_id = ?", targetID).Error; err != nil {
			return err
		}
		if existing.ParentId != nil && *existing.ParentId == 0 {
			return nil
		}
	}
	if global.KMA_CONFIG.System.UseStrictAuth && *parent != actorID {
		if err := checkAuthorityIDAuthDB(ctx, db, actorID, *parent); err != nil {
			return err
		}
	}
	seen := make(map[uint]bool)
	for id := *parent; id != 0; {
		if id == targetID || seen[id] {
			return errors.New("父角色关系形成循环")
		}
		seen[id] = true
		var role system.SysAuthority
		if err := db.WithContext(ctx).First(&role, "authority_id = ?", id).Error; err != nil {
			return err
		}
		if role.ParentId == nil {
			return errors.New("父角色关系不完整")
		}
		id = *role.ParentId
	}
	return nil
}

func checkAuthorityIDAuthDB(ctx context.Context, db *gorm.DB, actorID, targetID uint) error {
	if !global.KMA_CONFIG.System.UseStrictAuth {
		return nil
	}
	var actor system.SysAuthority
	if err := db.WithContext(ctx).First(&actor, "authority_id = ?", actorID).Error; err != nil {
		return err
	}
	if actor.ParentId == nil {
		return errors.New("角色父级关系不完整")
	}
	if actorID == targetID {
		if *actor.ParentId == 0 {
			return nil
		}
		return errors.New("您提交的角色ID不合法")
	}
	seen := map[uint]bool{}
	for id := targetID; id != 0; {
		if seen[id] {
			return errors.New("角色父子关系形成循环")
		}
		seen[id] = true
		var role system.SysAuthority
		if err := db.WithContext(ctx).First(&role, "authority_id = ?", id).Error; err != nil {
			return err
		}
		if role.ParentId == nil {
			return errors.New("角色父级关系不完整")
		}
		if *role.ParentId == actorID {
			return nil
		}
		id = *role.ParentId
	}
	return errors.New("您提交的角色ID不合法")
}
