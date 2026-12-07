package initialize

import (
	"context"
	"errors"
	"fmt"

	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/model/system"
	"github.com/kumo-group/koauth/utils/datascope"
	"gorm.io/gorm"
)

const legacyFlowMenuName = "flowGroup"

func upsertFlowMenus(ctx context.Context, entities []system.SysBaseMenu) error {
	if global.KMA_DB == nil {
		return errors.New("flow 菜单初始化失败: 数据库未初始化")
	}
	if len(entities) == 0 {
		return nil
	}

	db := global.KMA_DB.WithContext(datascope.WithSystem(ctx))
	return db.Transaction(func(tx *gorm.DB) error {
		parent, err := upsertFlowMenu(tx, entities[0], entities[0].ParentId, 0)
		if err != nil {
			return err
		}
		if err = upsertFlowMenuButtons(tx, parent.ID, entities[0].MenuBtn); err != nil {
			return err
		}

		for _, entity := range entities[1:] {
			menu, menuErr := upsertFlowMenu(tx, entity, parent.ID, 1)
			if menuErr != nil {
				return menuErr
			}
			if menuErr = upsertFlowMenuButtons(tx, menu.ID, entity.MenuBtn); menuErr != nil {
				return menuErr
			}
		}

		return hideLegacyFlowMenu(tx)
	})
}

func upsertFlowMenu(tx *gorm.DB, desired system.SysBaseMenu, parentID, menuLevel uint) (system.SysBaseMenu, error) {
	query := tx.Model(new(system.SysBaseMenu)).Where("name = ?", desired.Name)
	var count int64
	if err := query.Count(&count).Error; err != nil {
		return system.SysBaseMenu{}, fmt.Errorf("统计 Flow 菜单 %s 失败: %w", desired.Name, err)
	}

	desired.ParentId = parentID
	desired.MenuLevel = menuLevel
	desired.MenuBtn = nil
	if count == 0 {
		if err := tx.Create(&desired).Error; err != nil {
			return system.SysBaseMenu{}, fmt.Errorf("创建 Flow 菜单 %s 失败: %w", desired.Name, err)
		}
		return desired, nil
	}

	var existing system.SysBaseMenu
	result := query.Limit(1).Find(&existing)
	if result.Error != nil {
		return system.SysBaseMenu{}, fmt.Errorf("读取 Flow 菜单 %s 失败: %w", desired.Name, result.Error)
	}
	if result.RowsAffected == 0 {
		return system.SysBaseMenu{}, fmt.Errorf("Flow 菜单 %s 在初始化期间被删除", desired.Name)
	}

	updates := map[string]any{
		"menu_level": menuLevel, "parent_id": parentID, "path": desired.Path,
		"hidden": desired.Hidden, "component": desired.Component, "sort": desired.Sort,
		"active_name": desired.Meta.ActiveName, "keep_alive": desired.Meta.KeepAlive,
		"default_menu": desired.Meta.DefaultMenu, "title": desired.Meta.Title,
		"icon": desired.Meta.Icon, "close_tab": desired.Meta.CloseTab,
		"transition_type": desired.Meta.TransitionType, "badge": desired.Meta.Badge,
		"badge_type": desired.Meta.BadgeType, "badge_dot": desired.Meta.BadgeDot,
	}
	if err := tx.Model(&system.SysBaseMenu{}).Where("id = ?", existing.ID).Updates(updates).Error; err != nil {
		return system.SysBaseMenu{}, fmt.Errorf("更新 Flow 菜单 %s 失败: %w", desired.Name, err)
	}
	desired.ID = existing.ID
	desired.CreatedAt = existing.CreatedAt
	return desired, nil
}

func upsertFlowMenuButtons(tx *gorm.DB, menuID uint, buttons []system.SysBaseMenuBtn) error {
	for _, desired := range buttons {
		query := tx.Model(new(system.SysBaseMenuBtn)).
			Where("sys_base_menu_id = ? AND name = ?", menuID, desired.Name)
		var count int64
		if err := query.Count(&count).Error; err != nil {
			return fmt.Errorf("统计 Flow 按钮 %s 失败: %w", desired.Name, err)
		}

		desired.SysBaseMenuID = menuID
		var button system.SysBaseMenuBtn
		if count == 0 {
			button = desired
			if err := tx.Create(&button).Error; err != nil {
				return fmt.Errorf("创建 Flow 按钮 %s 失败: %w", desired.Name, err)
			}
		} else {
			result := query.Limit(1).Find(&button)
			if result.Error != nil {
				return fmt.Errorf("读取 Flow 按钮 %s 失败: %w", desired.Name, result.Error)
			}
			if result.RowsAffected == 0 {
				return fmt.Errorf("Flow 按钮 %s 在初始化期间被删除", desired.Name)
			}
			if err := tx.Model(&system.SysBaseMenuBtn{}).Where("id = ?", button.ID).
				Updates(map[string]any{"desc": desired.Desc}).Error; err != nil {
				return fmt.Errorf("更新 Flow 按钮 %s 失败: %w", desired.Name, err)
			}
		}
	}
	return nil
}

func hideLegacyFlowMenu(tx *gorm.DB) error {
	query := tx.Model(new(system.SysBaseMenu)).Where("name = ?", legacyFlowMenuName)
	var count int64
	if err := query.Count(&count).Error; err != nil {
		return fmt.Errorf("统计旧 Flow 菜单失败: %w", err)
	}
	if count == 0 {
		return nil
	}
	var legacy system.SysBaseMenu
	result := query.Limit(1).Find(&legacy)
	if result.Error != nil {
		return fmt.Errorf("读取旧 Flow 菜单失败: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil
	}
	if err := tx.Model(&system.SysBaseMenu{}).Where("id = ?", legacy.ID).
		Update("hidden", true).Error; err != nil {
		return fmt.Errorf("隐藏旧 Flow 菜单失败: %w", err)
	}
	return nil
}

func upsertFlowAPIs(ctx context.Context, entities []system.SysApi) error {
	if global.KMA_DB == nil {
		return errors.New("flow API 初始化失败: 数据库未初始化")
	}
	db := global.KMA_DB.WithContext(datascope.WithSystem(ctx))
	// 默认授权由框架在插件注册完成后统一补齐；插件只维护资源定义，
	// 避免每次重启复活管理员已撤销的授权。
	return db.Transaction(func(tx *gorm.DB) error {
		for _, desired := range entities {
			// 只按 path+method 判重：API 分组只是权限目录的展示分类，
			// 不应让同一接口因历史分组不同再插入一条重复记录。
			query := tx.Model(new(system.SysApi)).Where(
				"path = ? AND method = ?", desired.Path, desired.Method,
			)
			var count int64
			if err := query.Count(&count).Error; err != nil {
				return fmt.Errorf("统计 Flow API %s %s 失败: %w", desired.Method, desired.Path, err)
			}
			if count == 0 {
				if err := tx.Create(&desired).Error; err != nil {
					return fmt.Errorf("创建 Flow API %s %s 失败: %w", desired.Method, desired.Path, err)
				}
			} else {
				var existing system.SysApi
				result := query.Limit(1).Find(&existing)
				if result.Error != nil {
					return fmt.Errorf("读取 Flow API %s %s 失败: %w", desired.Method, desired.Path, result.Error)
				}
				if result.RowsAffected == 0 {
					return fmt.Errorf("Flow API %s %s 在初始化期间被删除", desired.Method, desired.Path)
				}
				if err := tx.Model(&system.SysApi{}).Where("id = ?", existing.ID).
					Updates(map[string]any{
						"description": desired.Description,
						"api_group":   desired.ApiGroup,
					}).Error; err != nil {
					return fmt.Errorf("更新 Flow API %s %s 失败: %w", desired.Method, desired.Path, err)
				}
			}
		}
		return nil
	})
}

func upsertFlowDictionaries(ctx context.Context, entities []system.SysDictionary) error {
	if global.KMA_DB == nil {
		return errors.New("flow 字典初始化失败: 数据库未初始化")
	}
	db := global.KMA_DB.WithContext(datascope.WithSystem(ctx))
	return db.Transaction(func(tx *gorm.DB) error {
		for _, desired := range entities {
			details := desired.SysDictionaryDetails
			desired.SysDictionaryDetails = nil
			query := tx.Model(new(system.SysDictionary)).Where("type = ?", desired.Type)
			var count int64
			if err := query.Count(&count).Error; err != nil {
				return fmt.Errorf("统计 Flow 字典 %s 失败: %w", desired.Type, err)
			}

			var dictionary system.SysDictionary
			if count == 0 {
				dictionary = desired
				if err := tx.Create(&dictionary).Error; err != nil {
					return fmt.Errorf("创建 Flow 字典 %s 失败: %w", desired.Type, err)
				}
			} else {
				result := query.Limit(1).Find(&dictionary)
				if result.Error != nil {
					return fmt.Errorf("读取 Flow 字典 %s 失败: %w", desired.Type, result.Error)
				}
				if result.RowsAffected == 0 {
					return fmt.Errorf("Flow 字典 %s 在初始化期间被删除", desired.Type)
				}
				updates := map[string]any{
					"name": desired.Name, "status": desired.Status, "desc": desired.Desc,
					"parent_id": desired.ParentID,
				}
				if err := tx.Model(&system.SysDictionary{}).Where("id = ?", dictionary.ID).Updates(updates).Error; err != nil {
					return fmt.Errorf("更新 Flow 字典 %s 失败: %w", desired.Type, err)
				}
			}

			if err := upsertFlowDictionaryDetails(tx, dictionary.ID, details); err != nil {
				return err
			}
		}
		return nil
	})
}

func upsertFlowDictionaryDetails(tx *gorm.DB, dictionaryID uint, details []system.SysDictionaryDetail) error {
	for _, desired := range details {
		query := tx.Model(new(system.SysDictionaryDetail)).
			Where("sys_dictionary_id = ? AND value = ?", dictionaryID, desired.Value)
		var count int64
		if err := query.Count(&count).Error; err != nil {
			return fmt.Errorf("统计 Flow 字典项 %s 失败: %w", desired.Value, err)
		}
		desired.SysDictionaryID = int(dictionaryID)
		if count == 0 {
			if err := tx.Create(&desired).Error; err != nil {
				return fmt.Errorf("创建 Flow 字典项 %s 失败: %w", desired.Value, err)
			}
			continue
		}

		var existing system.SysDictionaryDetail
		result := query.Limit(1).Find(&existing)
		if result.Error != nil {
			return fmt.Errorf("读取 Flow 字典项 %s 失败: %w", desired.Value, result.Error)
		}
		if result.RowsAffected == 0 {
			return fmt.Errorf("Flow 字典项 %s 在初始化期间被删除", desired.Value)
		}
		updates := map[string]any{
			"label": desired.Label, "extend": desired.Extend, "status": desired.Status,
			"sort": desired.Sort, "parent_id": desired.ParentID, "level": desired.Level,
			"path": desired.Path,
		}
		if err := tx.Model(&system.SysDictionaryDetail{}).Where("id = ?", existing.ID).Updates(updates).Error; err != nil {
			return fmt.Errorf("更新 Flow 字典项 %s 失败: %w", desired.Value, err)
		}
	}
	return nil
}
