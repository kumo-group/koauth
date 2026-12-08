package initialize

import (
	"context"

	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/core/logger"
	"github.com/kumo-group/koauth/plugin/koauth/model"
)

func Gorm(ctx context.Context) {
	if global.KMA_DB == nil {
		return
	}
	if err := global.KMA_DB.WithContext(ctx).AutoMigrate(
		new(model.User),
		new(model.EmailCode),
		new(model.UserAudit),
		new(model.Session),
		new(model.App),
		new(model.OAuthClient),
		new(model.Permission),
		new(model.Grant),
		new(model.GrantAudit),
		new(model.AuthorizationCode),
		new(model.RefreshToken),
		new(model.RevokedJTI),
	); err != nil {
		logger.WithCtx(ctx).Mod("koauth").Err(err).Error("koauth 迁移失败")
	}
}
