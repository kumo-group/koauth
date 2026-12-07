package initialize

import (
	"fmt"

	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/plugin/flow/plugin"
	"github.com/pkg/errors"
	"go.uber.org/zap"
)

func Viper() {
	if global.KMA_VP == nil {
		return
	}
	if err := global.KMA_VP.UnmarshalKey("flow", &plugin.Config); err != nil {
		zap.L().Error(fmt.Sprintf("%+v", errors.Wrap(err, "初始化 flow 配置失败")))
	}
}
