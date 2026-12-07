package global

import (
	"fmt"
	"sync"

	"github.com/kumo-group/koauth/pkg/kma_cache"
	"github.com/mark3labs/mcp-go/server"

	"github.com/gin-gonic/gin"
	"github.com/qiniu/qmgo"

	"github.com/kumo-group/koauth/pkg/timer"

	"golang.org/x/sync/singleflight"

	"go.uber.org/zap"

	"github.com/kumo-group/koauth/core/config"

	"github.com/redis/go-redis/v9"
	"github.com/spf13/viper"
	"gorm.io/gorm"
)

var (
	KMA_DB        *gorm.DB
	KMA_DBList    map[string]*gorm.DB
	KMA_REDIS     redis.UniversalClient
	KMA_REDISList map[string]redis.UniversalClient
	KMA_MONGO     *qmgo.QmgoClient
	KMA_CONFIG    config.Server
	KMA_VP        *viper.Viper
	// KMA_LOG    *oplogging.Logger
	KMA_LOG                 *zap.Logger
	KMA_Timer               timer.Timer = timer.NewTimerTask()
	KMA_Concurrency_Control             = &singleflight.Group{}
	KMA_ROUTERS             gin.RoutesInfo
	KMA_ACTIVE_DBNAME       *string
	KMA_MCP_SERVER          *server.MCPServer
	KMA_CACHE               kma_cache.Cache
	lock                    sync.RWMutex
)

// GetGlobalDBByDBName 通过名称获取db list中的db
func GetGlobalDBByDBName(dbname string) *gorm.DB {
	lock.RLock()
	defer lock.RUnlock()
	return KMA_DBList[dbname]
}

// MustGetGlobalDBByDBName 通过名称获取db 如果不存在则panic
func MustGetGlobalDBByDBName(dbname string) *gorm.DB {
	lock.RLock()
	defer lock.RUnlock()
	db, ok := KMA_DBList[dbname]
	if !ok || db == nil {
		panic("db no init")
	}
	return db
}

func GetRedis(name string) redis.UniversalClient {
	redis, ok := KMA_REDISList[name]
	if !ok || redis == nil {
		panic(fmt.Sprintf("redis `%s` no init", name))
	}
	return redis
}
