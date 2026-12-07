package service

import (
	"context"
	"time"

	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/core/logger"
	"github.com/kumo-group/koauth/utils/datascope"
)

var Service = new(serviceGroup)

type serviceGroup struct {
	Inbox      inboxService
	Template   templateService
	Channel    channelService
	Preference preferenceService
	Delivery   deliveryService
	Config     configService
}

// StartBackgroundJobs 启动插件的后台任务：投递 Worker、配置热更新、站内信清理。
func StartBackgroundJobs(ctx context.Context) {
	StartDeliveryWorker(ctx)
	StartConfigReloader(ctx)
	startInboxPurger(ctx)
}

func startInboxPurger(ctx context.Context) {
	go func() {
		ticker := time.NewTicker(6 * time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if global.KMA_DB == nil {
					continue
				}
				removed, err := PurgeExpiredInbox(datascope.WithSystem(ctx))
				if err != nil {
					logger.WithCtx(ctx).Mod("notify").Err(err).Error("清理过期站内信失败")
					continue
				}
				if removed > 0 {
					logger.Bg().Mod("notify").Info("已清理过期站内信")
				}
			}
		}
	}()
}
