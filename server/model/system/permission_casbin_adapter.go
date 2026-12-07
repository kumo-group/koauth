package system

import (
	"errors"
	"strconv"

	"github.com/casbin/casbin/v3/model"
	gormadapter "github.com/casbin/gorm-adapter/v3"
	"gorm.io/gorm"
)

// permissionPolicyAdapter 在 gorm-adapter 的单独策略之上，把“角色绑定且已启用
// 的权限组”折算成内存策略一起加载。
//
// 组策略只存在于内存模型，绝不写回 casbin_rule；因此保存/重载都不会把组权限
// 固化成角色的单独授权。每次 LoadPolicy 都会重新合并，重载不会丢失组策略。
type permissionPolicyAdapter struct {
	*gormadapter.Adapter
	db *gorm.DB
}

func newPermissionPolicyAdapter(db *gorm.DB) (*permissionPolicyAdapter, error) {
	base, err := gormadapter.NewAdapterByDB(db)
	if err != nil {
		return nil, err
	}
	return &permissionPolicyAdapter{Adapter: base, db: db}, nil
}

func (a *permissionPolicyAdapter) LoadPolicy(m model.Model) error {
	if err := a.Adapter.LoadPolicy(m); err != nil {
		return err
	}
	return a.loadGroupPolicies(m)
}

// SavePolicy 会整表替换 casbin_rule，组合视图不能落库。
func (a *permissionPolicyAdapter) SavePolicy(model.Model) error {
	return errors.New("权限策略是单独授权与权限组的组合视图，不支持整表保存")
}

type permissionGroupPolicyRow struct {
	AuthorityId uint
	Path        string
	Method      string
}

func (a *permissionPolicyAdapter) loadGroupPolicies(m model.Model) error {
	for _, table := range []any{
		&SysPermissionGroup{},
		&SysPermissionGroupAPI{},
		&SysAuthorityPermissionGroup{},
		&SysApi{},
	} {
		if !a.db.Migrator().HasTable(table) {
			return nil
		}
	}
	var rows []permissionGroupPolicyRow
	err := a.db.Table("sys_authority_permission_groups AS binding").
		Select("binding.authority_id AS authority_id, api.path AS path, api.method AS method").
		Joins("JOIN sys_permission_groups AS grp ON grp.id = binding.permission_group_id AND grp.enabled = ? AND grp.deleted_at IS NULL", true).
		Joins("JOIN sys_permission_group_apis AS ga ON ga.permission_group_id = grp.id").
		Joins("JOIN sys_apis AS api ON api.id = ga.api_id AND api.deleted_at IS NULL").
		Scan(&rows).Error
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		return nil
	}
	rules := make([][]string, 0, len(rows))
	for _, row := range rows {
		rules = append(rules, []string{
			strconv.FormatUint(uint64(row.AuthorityId), 10),
			row.Path,
			row.Method,
		})
	}
	return m.AddPolicies("p", "p", rules)
}
