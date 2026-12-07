// 假设这是初始化逻辑的一部分

package initialize

import (
	"github.com/kumo-group/koauth/pkg/eventutil"
)

// 初始化全局函数
func SetupHandlers() {
	// 注册系统重载处理函数
	eventutil.GlobalSystemEvents.RegisterReloadHandler(func() error {
		return Reload()
	})
}
