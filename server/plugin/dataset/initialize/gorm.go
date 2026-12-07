package initialize

import (
	"context"

	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/core/logger"
	"github.com/kumo-group/koauth/plugin/dataset/model"
)

func Gorm(ctx context.Context) {
	if global.KMA_DB == nil {
		logger.WithCtx(ctx).Mod("dataset").Error("Dataset 表迁移失败: 数据库尚未初始化")
		return
	}
	if err := global.KMA_DB.WithContext(ctx).AutoMigrate(model.AllModels()...); err != nil {
		logger.WithCtx(ctx).Mod("dataset").Err(err).Error("Dataset 表迁移失败")
	}
}
