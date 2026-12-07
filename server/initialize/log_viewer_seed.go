package initialize

import (
	"context"
	"fmt"

	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/model/system"
	systemService "github.com/kumo-group/koauth/service/system"
	"github.com/kumo-group/koauth/utils/datascope"
	"gorm.io/gorm"
)

var logViewerApis = []system.SysApi{
	{ApiGroup: "文件日志", Method: "GET", Path: "/logViewer/dates", Description: "获取存在日志的日期"},
	{ApiGroup: "文件日志", Method: "GET", Path: "/logViewer/files", Description: "获取日期下的日志文件"},
	{ApiGroup: "文件日志", Method: "GET", Path: "/logViewer/content", Description: "分块读取日志文件内容"},
}

// EnsureLogViewerData adds feature metadata to databases created before the log viewer existed.
func EnsureLogViewerData() error {
	if global.KMA_DB == nil {
		return nil
	}
	return system.WithPermissionPublication([]uint{888}, func() error { return ensureLogViewerData(global.KMA_DB) })
}

func ensureLogViewerData(db *gorm.DB) error {
	ctx := datascope.WithSystem(context.Background())
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if tx.Migrator().HasTable(&system.SysPermissionMutationLock{}) {
			if err := systemService.LockPermissionSourceMutation(ctx, tx); err != nil {
				return err
			}
		}

		for _, api := range logViewerApis {
			if err := tx.Where("path = ? AND method = ?", api.Path, api.Method).Attrs(api).FirstOrCreate(&system.SysApi{}).Error; err != nil {
				return fmt.Errorf("ensure log viewer API %s: %w", api.Path, err)
			}
		}

		var monitor system.SysBaseMenu
		if err := tx.Where("name = ?", "monitor").First(&monitor).Error; err != nil {
			return fmt.Errorf("find monitor menu: %w", err)
		}
		menu := system.SysBaseMenu{
			MenuLevel: 1,
			ParentId:  monitor.ID,
			Path:      "logViewer",
			Name:      "logViewer",
			Component: "view/systemTools/logViewer/index.vue",
			Sort:      8,
			Meta: system.Meta{
				Title: "文件日志",
				Icon:  "document",
			},
		}
		if err := tx.Where("name = ?", menu.Name).Attrs(menu).FirstOrCreate(&menu).Error; err != nil {
			return fmt.Errorf("ensure log viewer menu: %w", err)
		}

		var apiIDs []uint
		for _, api := range logViewerApis {
			var current system.SysApi
			if err := tx.Where("path = ? AND method = ?", api.Path, api.Method).First(&current).Error; err != nil {
				return err
			}
			apiIDs = append(apiIDs, current.ID)
		}
		return ensureMetadataDirectGrants(ctx, tx, "log-viewer-admin", 888, apiIDs, []uint{menu.ID, monitor.ID})
	})
}
