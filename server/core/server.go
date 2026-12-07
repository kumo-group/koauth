package core

import (
	"context"
	"fmt"
	"time"

	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/initialize"
	mcpTool "github.com/kumo-group/koauth/mcp"
	model "github.com/kumo-group/koauth/model/system"
	"github.com/kumo-group/koauth/service/system"
	"go.uber.org/zap"
)

func RunServer() {
	if global.KMA_CONFIG.System.UseRedis {
		initialize.Redis()
		if global.KMA_CONFIG.System.UseMultipoint {
			initialize.RedisList()
		}
	}

	// 初始化通用缓存（必须在 Redis 之后：有 Redis 用 Redis，否则用内存）
	initialize.InitKmaCache()

	if global.KMA_CONFIG.System.UseMongo {
		if err := initialize.Mongo.Initialization(); err != nil {
			zap.L().Error(fmt.Sprintf("%+v", err))
		}
	}

	if global.KMA_DB != nil {
		system.LoadAll(context.Background())
		(&system.SecurityConfigService{}).LoadAll(context.Background())
	}

	Router := initialize.Routers()

	// 插件注册后统一清理下线接口与重复 API 目录记录。
	if err := initialize.EnsurePermissionCatalog(); err != nil {
		zap.L().Error("清理权限目录失败", zap.Error(err))
	}

	// 插件注册只登记资源定义；默认授权由框架一次性补齐，重启不会恢复管理员已撤销的授权。
	if err := initialize.EnsurePluginDefaultPermissions(); err != nil {
		zap.L().Error("初始化插件默认权限失败", zap.Error(err))
	}

	// 插件注册直接写入权限目录，注册完成后重建一次策略，避免进程内策略过期。
	if err := model.ReloadPermissionPolicy(); err != nil {
		zap.L().Error("重载权限策略失败", zap.Error(err))
	}

	address := fmt.Sprintf(":%d", global.KMA_CONFIG.System.Addr)
	mcpBaseURL := mcpTool.ResolveMCPServiceURL()

	fmt.Printf(`
	当前版本:%s
	默认自动化文档地址:http://127.0.0.1%s/swagger/index.html
	MCP 独立服务请手动启动: go run ./cmd/mcp -config ./cmd/mcp/config.yaml
	默认MCP StreamHTTP地址:%s
	默认前端文件运行地址:http://127.0.0.1:8080
`, global.Version, address, mcpBaseURL)

	initServer(address, Router, 10*time.Minute, 10*time.Minute)
}
