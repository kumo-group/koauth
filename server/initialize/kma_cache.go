package initialize

import (
	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/core/logger"
	"github.com/kumo-group/koauth/pkg/kma_cache"
	"github.com/kumo-group/koauth/pkg/timeutil"
)

// InitKmaCache 初始化通用缓存句柄 global.KMA_CACHE。
// 必须在 Redis 初始化之后调用：有 Redis 用 Redis 后端，否则用内存后端。
func InitKmaCache() {
	if global.KMA_REDIS != nil {
		global.KMA_CACHE = kma_cache.NewRedisCache(global.KMA_REDIS)
		logger.Bg().Mod("system").Info("KMA_CACHE 使用 Redis 后端")
		return
	}
	dr, err := timeutil.ParseDuration(global.KMA_CONFIG.JWT.ExpiresTime)
	if err != nil {
		// JWT 过期配置非法应在启动期暴露
		panic(err)
	}
	global.KMA_CACHE = kma_cache.NewMemoryCache(dr)
	logger.Bg().Mod("system").Field("defaultExpire", dr).Info("KMA_CACHE 使用内存后端")
}
