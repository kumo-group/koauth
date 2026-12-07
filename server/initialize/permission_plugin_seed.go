package initialize

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/model/system"
	pluginUtils "github.com/kumo-group/koauth/plugin/plugin-tool/utils"
	systemService "github.com/kumo-group/koauth/service/system"
	"github.com/kumo-group/koauth/utils/datascope"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	// pluginDefaultAuthorityID 是系统内置的超级管理员角色。
	pluginDefaultAuthorityID uint = 888
	// pluginDefaultSeedPrefix 标记每个插件资源首次登记时写入的默认授权。
	pluginDefaultSeedPrefix = "plugin-default:"
)

// EnsurePluginDefaultPermissions 在插件注册完成后，为已登记但尚未补权的插件资源
// 向超级管理员写入默认授权（API、菜单、按钮）。
//
// 默认授权只在资源首次出现时写入一次，并以持久 seed 标记记录；管理员之后撤销的
// 默认权限不会在下一次启动时被恢复。插件注册流程只登记资源定义，不直接写授权表。
func EnsurePluginDefaultPermissions() error {
	if global.KMA_DB == nil {
		return nil
	}
	resources := pluginUtils.RegisteredResources()
	if len(resources) == 0 {
		return nil
	}
	ctx := datascope.WithSystem(context.Background())
	return system.WithPermissionPublication([]uint{pluginDefaultAuthorityID}, func() error {
		return global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			return seedPluginDefaultPermissions(ctx, tx, resources)
		})
	})
}

// seedPluginDefaultPermissions 在一个事务内补齐默认授权并写入 seed 标记。
// 函数只依赖传入的插件资源快照，便于测试。
func seedPluginDefaultPermissions(ctx context.Context, db *gorm.DB, plugins []pluginUtils.PluginResources) error {
	if len(plugins) == 0 {
		return nil
	}
	if db.Migrator().HasTable(&system.SysPermissionMutationLock{}) {
		if err := systemService.LockPermissionSourceMutation(ctx, db); err != nil {
			return err
		}
	}

	var roleCount int64
	if err := db.Model(&system.SysAuthority{}).
		Where("authority_id = ?", pluginDefaultAuthorityID).
		Count(&roleCount).Error; err != nil {
		return err
	}
	if roleCount == 0 {
		return nil
	}

	seeded, err := loadPluginDefaultSeeds(db)
	if err != nil {
		return err
	}
	targets := collectPluginDefaultTargets(plugins, seeded)
	if len(targets) == 0 {
		return nil
	}
	grants, err := resolvePluginDefaultGrants(db, targets)
	if err != nil {
		return err
	}
	if len(grants.keys) == 0 {
		return nil
	}

	changed, err := systemService.EnsureRoleIndividualGrants(
		ctx,
		db,
		pluginDefaultAuthorityID,
		grants.apiIDs,
		grants.menuIDs,
		grants.buttonIDs,
	)
	if err != nil {
		return err
	}
	if err := markPluginDefaultSeeds(db, grants.keys); err != nil {
		return err
	}
	if !changed {
		return nil
	}
	return systemService.BumpAuthorityPermissionRevisions(ctx, db, []uint{pluginDefaultAuthorityID})
}

// pluginDefaultTarget 是待补权的插件资源，记录自然标识与解析所需字段。
type pluginDefaultTarget struct {
	kind       string
	key        string
	api        system.SysApi
	menuName   string
	buttonName string
}

type pluginDefaultGrants struct {
	apiIDs    []uint
	menuIDs   []uint
	buttonIDs []uint
	keys      []string
}

// pluginDefaultSeedKey 用资源自然标识生成 seed 标记键：API 用 method+path，
// 菜单与按钮用名称。目录整理可能重建记录并改变自增 ID，用自然标识才能保证
// 同一资源只补权一次。
func pluginDefaultSeedKey(kind string, parts ...string) string {
	return pluginDefaultSeedPrefix + kind + ":" + strings.Join(parts, ":")
}

func loadPluginDefaultSeeds(db *gorm.DB) (map[string]bool, error) {
	var markers []system.SysPermissionMetadataSeed
	// 标记表只承载内置种子，直接读取后按前缀筛选，避免对保留字列 key 拼 SQL。
	if err := db.Find(&markers).Error; err != nil {
		return nil, err
	}
	seeded := make(map[string]bool, len(markers))
	for _, marker := range markers {
		if strings.HasPrefix(marker.Key, pluginDefaultSeedPrefix) {
			seeded[marker.Key] = true
		}
	}
	return seeded, nil
}

// collectPluginDefaultTargets 按资源自然标识去重，并跳过已写入 seed 标记的资源。
// 该步骤不查库，全部资源都已补权时直接返回空列表。
func collectPluginDefaultTargets(plugins []pluginUtils.PluginResources, seeded map[string]bool) []pluginDefaultTarget {
	targets := make([]pluginDefaultTarget, 0)
	seen := make(map[string]bool)

	add := func(target pluginDefaultTarget) {
		if seeded[target.key] || seen[target.key] {
			return
		}
		seen[target.key] = true
		targets = append(targets, target)
	}

	for _, plugin := range plugins {
		for _, api := range plugin.APIs {
			add(pluginDefaultTarget{
				kind: "api",
				key:  pluginDefaultSeedKey("api", api.Method, api.Path),
				api:  api,
			})
		}
		for _, menu := range plugin.Menus {
			add(pluginDefaultTarget{
				kind:     "menu",
				key:      pluginDefaultSeedKey("menu", menu.Name),
				menuName: menu.Name,
			})
			for _, button := range menu.MenuBtn {
				add(pluginDefaultTarget{
					kind:       "button",
					key:        pluginDefaultSeedKey("button", menu.Name, button.Name),
					menuName:   menu.Name,
					buttonName: button.Name,
				})
			}
		}
	}
	return targets
}

// resolvePluginDefaultGrants 把待补权目标解析成当前目录中的记录 ID。
// 目录中不存在的资源直接跳过，不写标记，等插件下次登记成功后再补权。
func resolvePluginDefaultGrants(db *gorm.DB, targets []pluginDefaultTarget) (pluginDefaultGrants, error) {
	grants := pluginDefaultGrants{}
	menuIDs := make(map[string]uint)

	menuID := func(name string) (uint, bool, error) {
		if id, ok := menuIDs[name]; ok {
			return id, true, nil
		}
		var record system.SysBaseMenu
		err := db.Where("name = ?", name).First(&record).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, false, nil
		}
		if err != nil {
			return 0, false, fmt.Errorf("解析插件菜单 %s 失败: %w", name, err)
		}
		menuIDs[name] = record.ID
		return record.ID, true, nil
	}

	for _, target := range targets {
		switch target.kind {
		case "api":
			var record system.SysApi
			err := db.Where("path = ? AND method = ?", target.api.Path, target.api.Method).
				First(&record).Error
			if errors.Is(err, gorm.ErrRecordNotFound) {
				continue
			}
			if err != nil {
				return grants, fmt.Errorf("解析插件 API %s %s 失败: %w", target.api.Method, target.api.Path, err)
			}
			grants.apiIDs = append(grants.apiIDs, record.ID)
		case "menu":
			id, ok, err := menuID(target.menuName)
			if err != nil {
				return grants, err
			}
			if !ok {
				continue
			}
			grants.menuIDs = append(grants.menuIDs, id)
		case "button":
			id, ok, err := menuID(target.menuName)
			if err != nil {
				return grants, err
			}
			if !ok {
				continue
			}
			var button system.SysBaseMenuBtn
			err = db.Where("sys_base_menu_id = ? AND name = ?", id, target.buttonName).
				First(&button).Error
			if errors.Is(err, gorm.ErrRecordNotFound) {
				continue
			}
			if err != nil {
				return grants, fmt.Errorf("解析插件按钮 %s 失败: %w", target.buttonName, err)
			}
			grants.buttonIDs = append(grants.buttonIDs, button.ID)
		}
		grants.keys = append(grants.keys, target.key)
	}
	return grants, nil
}

func markPluginDefaultSeeds(db *gorm.DB, keys []string) error {
	now := time.Now()
	markers := make([]system.SysPermissionMetadataSeed, 0, len(keys))
	for _, key := range keys {
		if strings.TrimSpace(key) == "" {
			continue
		}
		markers = append(markers, system.SysPermissionMetadataSeed{
			Key:         key,
			AuthorityId: pluginDefaultAuthorityID,
			SeededAt:    now,
		})
	}
	if len(markers) == 0 {
		return nil
	}
	return db.Clauses(clause.OnConflict{DoNothing: true}).Create(&markers).Error
}
