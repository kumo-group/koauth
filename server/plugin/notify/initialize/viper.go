package initialize

import (
	"fmt"

	"github.com/kumo-group/koauth/core/global"
	notifyConfig "github.com/kumo-group/koauth/plugin/notify/config"
	"github.com/kumo-group/koauth/plugin/notify/plugin"
	"github.com/pkg/errors"
	"go.uber.org/zap"
)

// Viper 加载 config.yaml 中 notify 段的默认值。
// 这些值只作为 kma_notify_configs 单行记录的初始值，运行期以数据库为准。
//
// bool 无法区分"未配置"和"显式 false"，因此这里用 viper 的 IsSet 判定。
func Viper() {
	plugin.Config = notifyConfig.Default()
	if global.KMA_VP == nil {
		plugin.Config.WebhookDenyPrivateNetwork = true
		return
	}
	if err := global.KMA_VP.UnmarshalKey("notify", &plugin.Config); err != nil {
		err = errors.Wrap(err, "初始化通知中心配置失败!")
		zap.L().Error(fmt.Sprintf("%+v", err))
	}
	plugin.Config = plugin.Config.WithDefaults()
	if !global.KMA_VP.IsSet("notify.delivery-worker-enabled") {
		plugin.Config.DeliveryWorkerEnabled = true
	}
	if !global.KMA_VP.IsSet("notify.webhook-deny-private-network") {
		plugin.Config.WebhookDenyPrivateNetwork = true
	}
}
