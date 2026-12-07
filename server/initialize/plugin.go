package initialize

import (
	"github.com/gin-gonic/gin"
	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/core/logger"
)

func InstallPlugin(PrivateGroup *gin.RouterGroup, PublicRouter *gin.RouterGroup, engine *gin.Engine) {
	notifier := GetDBReadyNotifier()

	// 保存插件初始化参数
	notifier.SetPluginParams(&PluginParams{
		PrivateGroup: PrivateGroup,
		PublicRouter: PublicRouter,
		Engine:       engine,
	})

	if global.KMA_DB == nil {
		logger.Bg().Mod("system").Info("项目暂未初始化，插件将在数据库初始化完成后自动注册")
		// 订阅数据库就绪事件
		notifier.Subscribe(func() {
			logger.Bg().Mod("system").Info("数据库已就绪，开始注册插件")
			params := notifier.GetPluginParams()
			if params != nil {
				bizPluginV1(params.PrivateGroup, params.PublicRouter)
				bizPluginV2(params.Engine)
				// 重新同步全局路由表，包含插件注册的路由
				global.KMA_ROUTERS = params.Engine.Routes()
				if err := EnsurePermissionCatalog(); err != nil {
					logger.Bg().Mod("permission").Err(err).Error("清理权限目录失败")
				}
				if err := EnsurePluginDefaultPermissions(); err != nil {
					logger.Bg().Mod("permission").Err(err).Error("初始化插件默认权限失败")
				}
				logger.Bg().Mod("system").Info("插件注册完成")
			}
		})
		return
	}

	// 数据库已存在，直接注册
	bizPluginV1(PrivateGroup, PublicRouter)
	bizPluginV2(engine)
}
