package service

import (
	"time"

	"github.com/kumo-group/koauth/plugin/flow/model"
)

const flowWorkerFallbackMinimumInterval = 30 * time.Second

func flowWorkerFallbackInterval(config model.FlowConfig) time.Duration {
	interval := time.Duration(config.NotifyScanIntervalSeconds) * time.Second
	if interval < flowWorkerFallbackMinimumInterval {
		return flowWorkerFallbackMinimumInterval
	}
	return interval
}
