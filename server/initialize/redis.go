package initialize

import (
	"context"

	"github.com/kumo-group/koauth/core/config"
	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/core/logger"

	"github.com/redis/go-redis/v9"
)

func initRedisClient(redisCfg config.Redis) (redis.UniversalClient, error) {
	var client redis.UniversalClient
	// 使用集群模式
	if redisCfg.UseCluster {
		client = redis.NewClusterClient(&redis.ClusterOptions{
			Addrs:    redisCfg.ClusterAddrs,
			Username: redisCfg.Username,
			Password: redisCfg.Password,
		})
	} else {
		// 使用单例模式
		client = redis.NewClient(&redis.Options{
			Addr:     redisCfg.Addr,
			Username: redisCfg.Username,
			Password: redisCfg.Password,
			DB:       redisCfg.DB,
		})
	}
	pong, err := client.Ping(context.Background()).Result()
	if err != nil {
		logger.Bg().Mod("system").Field("name", redisCfg.Name).Err(err).Error("redis connect ping failed, err:")
		return nil, err
	}

	logger.Bg().Mod("system").Field("name", redisCfg.Name).Field("pong", pong).Info("redis connect ping response:")
	return client, nil
}

func Redis() {
	redisClient, err := initRedisClient(global.KMA_CONFIG.Redis)
	if err != nil {
		panic(err)
	}
	global.KMA_REDIS = redisClient
}

func RedisList() {
	redisMap := make(map[string]redis.UniversalClient)

	for _, redisCfg := range global.KMA_CONFIG.RedisList {
		client, err := initRedisClient(redisCfg)
		if err != nil {
			panic(err)
		}
		redisMap[redisCfg.Name] = client
	}

	global.KMA_REDISList = redisMap
}
