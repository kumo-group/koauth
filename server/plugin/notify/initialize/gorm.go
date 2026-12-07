package initialize

import (
	"context"

	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/core/logger"
	"github.com/kumo-group/koauth/plugin/notify/model"
	"github.com/kumo-group/koauth/plugin/notify/service"
)

func Gorm(ctx context.Context) {
	if err := global.KMA_DB.WithContext(ctx).AutoMigrate(model.AllModels()...); err != nil {
		logger.WithCtx(ctx).Mod("notify").Err(err).Error("注册通知中心数据表失败")
		return
	}
	if err := service.EnsureConfig(ctx); err != nil {
		logger.WithCtx(ctx).Mod("notify").Err(err).Error("初始化通知中心运行配置失败")
	}
	SeedTemplates(ctx)
}
