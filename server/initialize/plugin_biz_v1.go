package initialize

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/pkg/plugin"
	"github.com/kumo-group/koauth/plugin/email"
)

func PluginInit(group *gin.RouterGroup, Plugin ...plugin.Plugin) {
	for i := range Plugin {
		fmt.Println(Plugin[i].RouterPath(), "注册开始!")
		PluginGroup := group.Group(Plugin[i].RouterPath())
		Plugin[i].Register(PluginGroup)
		fmt.Println(Plugin[i].RouterPath(), "注册成功!")
	}
}

func bizPluginV1(group ...*gin.RouterGroup) {
	private := group[0]
	public := group[1]
	//  添加跟角色挂钩权限的插件 示例 本地示例模式于在线仓库模式注意上方的import 可以自行切换 效果相同
	PluginInit(private, email.CreateEmailPlug(
		global.KMA_CONFIG.Email.To,
		global.KMA_CONFIG.Email.From,
		global.KMA_CONFIG.Email.Host,
		global.KMA_CONFIG.Email.Secret,
		global.KMA_CONFIG.Email.Nickname,
		global.KMA_CONFIG.Email.Port,
		global.KMA_CONFIG.Email.IsSSL,
		global.KMA_CONFIG.Email.IsLoginAuth,
	))
	holder(public, private)
}
