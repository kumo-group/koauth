package system

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/kumo-group/koauth/core/global"
	req "github.com/kumo-group/koauth/model/request"
	res "github.com/kumo-group/koauth/model/response"
	model "github.com/kumo-group/koauth/model/system"
	"gorm.io/gorm"
)

var permissionCodePattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]*$`)

func validatePermissionGroup(db *gorm.DB, actorID uint, draft req.PermissionGroupSave) (res.PermissionGroupDetail, error) {
	if err := validatePermissionResourceRevision(db, draft.ResourceRevision); err != nil {
		return res.PermissionGroupDetail{}, err
	}
	if err := validatePermissionResourceIDs(draft.Resources); err != nil {
		return res.PermissionGroupDetail{}, err
	}
	draft.Name = strings.TrimSpace(draft.Name)
	draft.Code = strings.TrimSpace(draft.Code)
	if draft.Name == "" || len(draft.Name) > 100 {
		return res.PermissionGroupDetail{}, errors.New("权限组名称必填且不能超过100字节")
	}
	if len(draft.Code) > 100 || !permissionCodePattern.MatchString(draft.Code) {
		return res.PermissionGroupDetail{}, errors.New("权限组编码须以字母开头，仅包含字母数字下划线和连字符")
	}
	if len(draft.Description) > 1000 {
		return res.PermissionGroupDetail{}, errors.New("说明不能超过1000字节")
	}
	if len(draft.Resources.LegacyAPIs) > 0 {
		return res.PermissionGroupDetail{}, errors.New("权限组只能引用已登记API，不能包含历史API")
	}
	r := normalizePermissionResources(draft.Resources)
	if draft.Enabled && len(r.APIIDs)+len(r.MenuIDs)+len(r.ButtonIDs) == 0 {
		return res.PermissionGroupDetail{}, errors.New("启用的权限组至少包含一个资源")
	}
	var count int64
	if err := db.Unscoped().Model(&model.SysPermissionGroup{}).Where("code = ? AND id <> ?", draft.Code, draft.ID).Count(&count).Error; err != nil {
		return res.PermissionGroupDetail{}, err
	}
	if count > 0 {
		return res.PermissionGroupDetail{}, errors.New("权限组编码已存在")
	}
	idx, err := permissionIndex(db)
	if err != nil {
		return res.PermissionGroupDetail{}, err
	}
	if err = checkPermissionResources(db, actorID, idx, r); err != nil {
		return res.PermissionGroupDetail{}, err
	}
	group := model.SysPermissionGroup{Name: draft.Name, Code: draft.Code, Description: draft.Description, Enabled: draft.Enabled, Sort: draft.Sort, Revision: 1, BindingRevision: 1}
	group.ID = draft.ID
	if draft.ID != 0 {
		old, err := permissionGroup(db, draft.ID)
		if err != nil {
			return res.PermissionGroupDetail{}, err
		}
		if old.Revision != draft.Revision || old.BindingRevision != draft.BindingRevision {
			return res.PermissionGroupDetail{}, ErrPermissionRevisionConflict
		}
		group.KMA_MODEL = old.KMA_MODEL
		group.Revision = old.Revision + 1
		group.BindingRevision = old.BindingRevision
	}
	return res.PermissionGroupDetail{SysPermissionGroup: group, Resources: r, Counts: res.PermissionCounts{APIs: len(r.APIIDs), Menus: len(r.MenuIDs), Buttons: len(r.ButtonIDs)}}, nil
}

func groupReferenceIDs(db *gorm.DB, id uint) ([]uint, error) {
	ids := []uint{}
	err := db.Model(&model.SysAuthorityPermissionGroup{}).Where("permission_group_id = ?", id).Pluck("authority_id", &ids).Error
	return permissionIDs(ids), err
}

func permissionDifference(idx permissionCatalogIndex, before, after res.EffectivePermissions) req.PermissionResources {
	r := emptyPermissionResources()
	difference := func(a, b []uint) []uint {
		set := map[uint]bool{}
		for _, id := range a {
			set[id] = true
		}
		out := []uint{}
		for _, id := range b {
			if !set[id] {
				out = append(out, id)
			}
		}
		return out
	}
	r.APIIDs = difference(before.APIIDs, after.APIIDs)
	r.MenuIDs = difference(before.MenuIDs, after.MenuIDs)
	r.ButtonIDs = difference(before.ButtonIDs, after.ButtonIDs)
	paths := map[string]bool{}
	for _, a := range before.APIs {
		paths[permissionAPIKey(a)] = true
	}
	for _, a := range after.APIs {
		if !paths[permissionAPIKey(a)] {
			registered := false
			for _, id := range after.APIIDs {
				api := idx.apis[id]
				if api.Path == a.Path && api.Method == a.Method {
					registered = true
					break
				}
			}
			if !registered {
				r.LegacyAPIs = append(r.LegacyAPIs, a)
			}
		}
	}
	return r
}

func previewPermissionGroup(db *gorm.DB, actorID uint, draft req.PermissionGroupSave) (res.PermissionGroupPreview, error) {
	if _, err := permissionRole(db, actorID); err != nil {
		return res.PermissionGroupPreview{}, err
	}
	detail, err := validatePermissionGroup(db, actorID, draft)
	if err != nil {
		return res.PermissionGroupPreview{}, err
	}
	preview := res.PermissionGroupPreview{ResourceRevision: draft.ResourceRevision, Group: detail, Roles: []res.AuthorityPermissionImpact{}, Revision: draft.Revision, BindingRevision: draft.BindingRevision}
	if draft.ID == 0 {
		if err := validatePermissionResourceRevision(db, draft.ResourceRevision); err != nil {
			return preview, err
		}
		return preview, nil
	}
	ids, err := groupReferenceIDs(db, draft.ID)
	if err != nil {
		return preview, err
	}
	preview.Group.AuthorityCount = int64(len(ids))
	idx, err := permissionIndex(db)
	if err != nil {
		return preview, err
	}
	for _, id := range ids {
		if err = permissionCheckRole(db, actorID, id); err != nil {
			return preview, fmt.Errorf("权限组存在无权管理的引用角色 %d", id)
		}
		before, err := loadAuthorityPermissionConfig(db, id, nil, nil)
		if err != nil {
			return preview, err
		}
		after, err := loadAuthorityPermissionConfig(db, id, nil, &detail)
		if err != nil {
			return preview, err
		}
		role, err := permissionRole(db, id)
		if err != nil {
			return preview, err
		}
		preview.Roles = append(preview.Roles, res.AuthorityPermissionImpact{AuthorityId: id, AuthorityName: role.AuthorityName, Revision: role.PermissionRevision, Added: permissionDifference(idx, before.Effective, after.Effective), Removed: permissionDifference(idx, after.Effective, before.Effective), DefaultRouterValid: after.DefaultRouterValid, Warnings: after.Warnings})
	}
	if err := validatePermissionResourceRevision(db, draft.ResourceRevision); err != nil {
		return preview, err
	}
	return preview, nil
}

func (s *PermissionGroupService) Get(ctx context.Context, actor, id uint) (res.PermissionGroupDetail, error) {
	permissionConfigMu.Lock()
	defer permissionConfigMu.Unlock()
	var detail res.PermissionGroupDetail
	err := permissionDB(ctx).Transaction(func(tx *gorm.DB) error {
		if _, err := permissionRole(tx, actor); err != nil {
			return err
		}
		group, err := permissionGroup(tx, id)
		if err != nil {
			return err
		}
		detail, err = groupPermissionDetail(tx, group)
		if err != nil {
			return err
		}
		idx, err := permissionIndex(tx)
		if err != nil {
			return err
		}
		return checkPermissionResources(tx, actor, idx, detail.Resources)
	})
	return detail, err
}

func (s *PermissionGroupService) List(ctx context.Context, actor uint, search req.PermissionGroupSearch) ([]res.PermissionGroupDetail, int64, error) {
	permissionConfigMu.Lock()
	defer permissionConfigMu.Unlock()
	db := permissionDB(ctx)
	if _, err := permissionRole(db, actor); err != nil {
		return nil, 0, err
	}
	query := db.Model(&model.SysPermissionGroup{})
	if search.Keyword != "" {
		query = query.Where("name LIKE ? OR code LIKE ?", "%"+search.Keyword+"%", "%"+search.Keyword+"%")
	}
	if search.Name != "" {
		query = query.Where("name LIKE ?", "%"+search.Name+"%")
	}
	if search.Code != "" {
		query = query.Where("code LIKE ?", "%"+search.Code+"%")
	}
	if search.Enabled != nil {
		query = query.Where("enabled = ?", *search.Enabled)
	}
	var groups []model.SysPermissionGroup
	if err := query.Order("sort ASC, id ASC").Find(&groups).Error; err != nil {
		return nil, 0, err
	}
	idx, err := permissionIndex(db)
	if err != nil {
		return nil, 0, err
	}
	list := []res.PermissionGroupDetail{}
	for _, group := range groups {
		detail, err := groupPermissionDetail(db, group)
		if err != nil {
			return nil, 0, err
		}
		if err = checkPermissionResources(db, actor, idx, detail.Resources); err != nil {
			if global.KMA_CONFIG.System.UseStrictAuth {
				continue
			}
			return nil, 0, err
		}
		list = append(list, detail)
	}
	total := int64(len(list))
	limit, offset := search.LimitOffset()
	if limit > 0 {
		if offset >= len(list) {
			return []res.PermissionGroupDetail{}, total, nil
		}
		end := offset + limit
		if end > len(list) {
			end = len(list)
		}
		list = list[offset:end]
	}
	return list, total, nil
}

func (s *PermissionGroupService) Create(ctx context.Context, actor uint, draft req.PermissionGroupSave) (res.PermissionGroupDetail, error) {
	permissionConfigMu.Lock()
	defer permissionConfigMu.Unlock()
	if draft.ID != 0 {
		return res.PermissionGroupDetail{}, errors.New("创建权限组不能指定ID")
	}
	var detail res.PermissionGroupDetail
	err := permissionDB(ctx).Transaction(func(tx *gorm.DB) error {
		if err := LockPermissionSourceMutation(ctx, tx); err != nil {
			return err
		}
		if _, err := permissionRole(tx, actor); err != nil {
			return err
		}
		var err error
		detail, err = validatePermissionGroup(tx, actor, draft)
		if err != nil {
			return err
		}
		if err = tx.Create(&detail.SysPermissionGroup).Error; err != nil {
			return err
		}
		return storeGroupPermissionResources(tx, detail.ID, detail.Resources)
	})
	return detail, err
}

func (s *PermissionGroupService) Preview(ctx context.Context, actor uint, draft req.PermissionGroupSave) (res.PermissionGroupPreview, error) {
	permissionConfigMu.Lock()
	defer permissionConfigMu.Unlock()
	var preview res.PermissionGroupPreview
	err := permissionDB(ctx).Transaction(func(tx *gorm.DB) error {
		var err error
		preview, err = previewPermissionGroup(tx, actor, draft)
		return err
	})
	return preview, err
}

func (s *PermissionGroupService) Update(ctx context.Context, actor uint, draft req.PermissionGroupSave) (res.PermissionGroupDetail, error) {
	permissionConfigMu.Lock()
	defer permissionConfigMu.Unlock()
	if draft.ID == 0 {
		return res.PermissionGroupDetail{}, errors.New("权限组ID不能为空")
	}
	var detail res.PermissionGroupDetail
	err := permissionPublish([]uint{}, func() error {
		return permissionDB(ctx).Transaction(func(tx *gorm.DB) error {
			if err := LockPermissionSourceMutation(ctx, tx); err != nil {
				return err
			}
			preview, err := previewPermissionGroup(tx, actor, draft)
			if err != nil {
				return err
			}
			expected := map[uint]uint64{}
			for _, version := range draft.RoleRevisions {
				if _, exists := expected[version.AuthorityId]; exists {
					return ErrPermissionRevisionConflict
				}
				expected[version.AuthorityId] = version.Revision
			}
			if len(expected) != len(preview.Roles) {
				return ErrPermissionRevisionConflict
			}
			for _, role := range preview.Roles {
				if expected[role.AuthorityId] != role.Revision {
					return ErrPermissionRevisionConflict
				}
				if !role.DefaultRouterValid {
					return fmt.Errorf("角色 %d 的默认首页将失效，请先调整角色首页", role.AuthorityId)
				}
			}
			detail = preview.Group
			update := tx.Model(&model.SysPermissionGroup{}).
				Where("id = ? AND revision = ? AND binding_revision = ?", draft.ID, draft.Revision, draft.BindingRevision).
				Updates(map[string]any{"name": detail.Name, "code": detail.Code, "description": detail.Description, "enabled": detail.Enabled, "sort": detail.Sort, "revision": detail.Revision})
			if update.Error != nil {
				return update.Error
			}
			if update.RowsAffected != 1 {
				return ErrPermissionRevisionConflict
			}
			if err = storeGroupPermissionResources(tx, draft.ID, detail.Resources); err != nil {
				return err
			}
			// 组内容变化通过引用关系自动生效：只提升绑定角色的版本，让读取与鉴权重算。
			bound, err := groupReferenceIDs(tx, draft.ID)
			if err != nil {
				return err
			}
			return bumpAuthorityRevisions(ctx, tx, bound)
		})
	})
	return detail, err
}

func (s *PermissionGroupService) Copy(ctx context.Context, actor uint, draft req.PermissionGroupCopy) (res.PermissionGroupDetail, error) {
	detail, err := s.Get(ctx, actor, draft.ID)
	if err != nil {
		return detail, err
	}
	idx, err := permissionIndex(permissionDB(ctx))
	if err != nil {
		return detail, err
	}
	return s.Create(ctx, actor, req.PermissionGroupSave{ResourceRevision: permissionResourceRevision(idx), Name: draft.Name, Code: draft.Code, Description: draft.Description, Enabled: detail.Enabled, Sort: detail.Sort, Resources: detail.Resources})
}

func (s *PermissionGroupService) References(ctx context.Context, actor, id uint) ([]res.PermissionRoleReference, error) {
	permissionConfigMu.Lock()
	defer permissionConfigMu.Unlock()
	list := []res.PermissionRoleReference{}
	err := permissionDB(ctx).Transaction(func(tx *gorm.DB) error {
		if _, err := permissionRole(tx, actor); err != nil {
			return err
		}
		if _, err := permissionGroup(tx, id); err != nil {
			return err
		}
		ids, err := groupReferenceIDs(tx, id)
		if err != nil {
			return err
		}
		for _, roleID := range ids {
			if err = permissionCheckRole(tx, actor, roleID); err != nil {
				return err
			}
			role, err := permissionRole(tx, roleID)
			if err != nil {
				return err
			}
			list = append(list, res.PermissionRoleReference{AuthorityId: roleID, AuthorityName: role.AuthorityName})
		}
		return nil
	})
	return list, err
}

func (s *PermissionGroupService) Delete(ctx context.Context, actor uint, draft req.PermissionGroupVersion) error {
	permissionConfigMu.Lock()
	defer permissionConfigMu.Unlock()
	return permissionDB(ctx).Transaction(func(tx *gorm.DB) error {
		if err := LockPermissionSourceMutation(ctx, tx); err != nil {
			return err
		}
		if _, err := permissionRole(tx, actor); err != nil {
			return err
		}
		group, err := permissionGroup(tx, draft.ID)
		if err != nil {
			return err
		}
		if group.Revision != draft.Revision || group.BindingRevision != draft.BindingRevision {
			return ErrPermissionRevisionConflict
		}
		resources, err := groupPermissionResources(tx, draft.ID)
		if err != nil {
			return err
		}
		idx, err := permissionIndex(tx)
		if err != nil {
			return err
		}
		if err = checkPermissionResources(tx, actor, idx, resources); err != nil {
			return err
		}
		ids, err := groupReferenceIDs(tx, draft.ID)
		if err != nil {
			return err
		}
		if len(ids) > 0 {
			return errors.New("权限组正被角色引用，请先解除绑定")
		}
		if err = storeGroupPermissionResources(tx, draft.ID, emptyPermissionResources()); err != nil {
			return err
		}
		return tx.Delete(&group).Error
	})
}
