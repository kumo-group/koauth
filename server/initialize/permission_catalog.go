package initialize

import (
	"context"

	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/core/logger"
	"github.com/kumo-group/koauth/model/system"
	systemService "github.com/kumo-group/koauth/service/system"
	"github.com/kumo-group/koauth/utils/datascope"
	"gorm.io/gorm"
)

// removedFlowAPIs 是已经下线的流程兼容接口。对应处理器与路由已删除，
// 启动时一并清理历史库里的目录记录、授权和策略，避免留下永远无法命中的权限。
var removedFlowAPIs = []systemService.APIIdentity{
	{Path: "/flow/startTransitionExample", Method: "POST"},
	{Path: "/flow/getTransitionExampleStep", Method: "GET"},
	{Path: "/flow/getTransitionExampleList", Method: "GET"},
	{Path: "/flow/transitionExampleNext", Method: "POST"},
	{Path: "/flow/transitionExampleRollback", Method: "POST"},
}

// EnsurePermissionCatalog 清理下线接口、按 path+method 合并重复的 API 目录记录，
// 并递增受影响角色的权限版本。该步骤必须在 initialize.Routers() 之后执行，
// 此时插件接口才已登记进目录。
func EnsurePermissionCatalog() error {
	if global.KMA_DB == nil {
		return nil
	}
	ctx := datascope.WithSystem(context.Background())
	removed, deduped := 0, 0
	err := global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := systemService.LockPermissionSourceMutation(ctx, tx); err != nil {
			return err
		}
		var err error
		removed, err = systemService.RemoveSysAPIs(ctx, tx, removedFlowAPIs)
		if err != nil {
			return err
		}
		deduped, err = systemService.DedupeSysAPIs(ctx, tx)
		return err
	})
	if err != nil {
		return err
	}
	if removed > 0 || deduped > 0 {
		logger.Bg().Mod("permission").InfoDetail("权限目录清理完成", map[string]int{
			"removed": removed,
			"deduped": deduped,
		})
		if err := system.ReloadPermissionPolicy(); err != nil {
			return err
		}
	}
	return nil
}
