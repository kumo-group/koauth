package initialize

import (
	"fmt"

	"github.com/kumo-group/koauth/core/global"
	koplugin "github.com/kumo-group/koauth/plugin/koauth/plugin"
	"github.com/pkg/errors"
	"go.uber.org/zap"
)

func Viper() {
	if global.KMA_VP == nil {
		return
	}
	if err := global.KMA_VP.UnmarshalKey("koauth", &koplugin.Config); err != nil {
		zap.L().Error(fmt.Sprintf("%+v", errors.Wrap(err, "初始化 koauth 配置失败")))
	}
}
