package system

import (
	"context"

	model "github.com/kumo-group/koauth/model/system"
	"gorm.io/gorm"
)

// permissionGroupIDsForResources returns groups that reference any of the
// given resources.
func permissionGroupIDsForResources(ctx context.Context, tx *gorm.DB, apiIDs, menuIDs, buttonIDs []uint) ([]uint, error) {
	var groups []uint
	resources := []struct {
		table  any
		column string
		ids    []uint
	}{
		{&model.SysPermissionGroupAPI{}, "api_id", apiIDs},
		{&model.SysPermissionGroupMenu{}, "menu_id", menuIDs},
		{&model.SysPermissionGroupButton{}, "button_id", buttonIDs},
	}
	for _, resource := range resources {
		if len(resource.ids) == 0 {
			continue
		}
		var ids []uint
		if err := tx.WithContext(ctx).Model(resource.table).Where(resource.column+" IN ?", resource.ids).Pluck("permission_group_id", &ids).Error; err != nil {
			return nil, err
		}
		groups = append(groups, ids...)
	}
	return uniquePermissionIDs(groups), nil
}

// groupBoundAuthorityIDs returns roles bound to groups that reference the given
// resources. Their effective permissions change when the resource does.
func groupBoundAuthorityIDs(ctx context.Context, tx *gorm.DB, apiIDs, menuIDs, buttonIDs []uint) ([]uint, error) {
	groups, err := permissionGroupIDsForResources(ctx, tx, apiIDs, menuIDs, buttonIDs)
	if err != nil || len(groups) == 0 {
		return nil, err
	}
	var roles []uint
	if err = tx.WithContext(ctx).Model(&model.SysAuthorityPermissionGroup{}).
		Where("permission_group_id IN ?", groups).Pluck("authority_id", &roles).Error; err != nil {
		return nil, err
	}
	return uniquePermissionIDs(roles), nil
}

// Stable resource IDs do not freeze their meaning. Bump groups which reference
// an altered identity/dependency so even an unbound role's old preview expires.
func bumpPermissionResourceGroups(ctx context.Context, tx *gorm.DB, apiIDs, menuIDs, buttonIDs []uint) error {
	groups, err := permissionGroupIDsForResources(ctx, tx, apiIDs, menuIDs, buttonIDs)
	if err != nil || len(groups) == 0 {
		return err
	}
	return tx.WithContext(ctx).Model(&model.SysPermissionGroup{}).Where("id IN ?", groups).
		Update("revision", gorm.Expr("revision + 1")).Error
}

// bumpPermissionAffectedRoles bumps the roles whose effective permissions are
// affected by a resource change: direct holders plus roles bound to a group
// that references the resource.
func bumpPermissionAffectedRoles(ctx context.Context, tx *gorm.DB, directRoles, apiIDs, menuIDs, buttonIDs []uint) error {
	bound, err := groupBoundAuthorityIDs(ctx, tx, apiIDs, menuIDs, buttonIDs)
	if err != nil {
		return err
	}
	return bumpAuthorityRevisions(ctx, tx, append(directRoles, bound...))
}

func permissionMenuSubtree(tx *gorm.DB, root uint) ([]uint, error) {
	var menus []model.SysBaseMenu
	if err := tx.Select("id", "parent_id").Find(&menus).Error; err != nil {
		return nil, err
	}
	children := make(map[uint][]uint)
	for _, menu := range menus {
		children[menu.ParentId] = append(children[menu.ParentId], menu.ID)
	}
	ids := []uint{root}
	seen := map[uint]bool{root: true}
	for next := 0; next < len(ids); next++ {
		for _, child := range children[ids[next]] {
			if !seen[child] {
				seen[child] = true
				ids = append(ids, child)
			}
		}
	}
	return ids, nil
}
