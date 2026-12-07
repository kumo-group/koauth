package initialize

import (
	"context"

	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/core/logger"
	"github.com/kumo-group/koauth/plugin/customform/model"
)

func Gorm(ctx context.Context) {
	if err := global.KMA_DB.WithContext(ctx).AutoMigrate(
		new(model.Definition),
		new(model.Version),
		new(model.Submission),
	); err != nil {
		logger.WithCtx(ctx).Mod("custom-form").Err(err).Error("注册自定义表单数据表失败")
	}
}
