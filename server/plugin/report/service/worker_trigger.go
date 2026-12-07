package service

import (
	"context"
	"sync/atomic"
	"time"

	"github.com/kumo-group/koauth/plugin/report/plugin"
)

const reportWorkerFallbackInterval = 30 * time.Second

var (
	exportWorkerWake       = newExportWorkerWakeChannels()
	exportWorkerWakeCursor atomic.Uint64
	deliveryWorkerWake     = make(chan struct{}, 1)
)

func newExportWorkerWakeChannels() [maxExportWorkerSlots]chan struct{} {
	var wake [maxExportWorkerSlots]chan struct{}
	for index := range wake {
		wake[index] = make(chan struct{}, 1)
	}
	return wake
}

func runReportWorkerLoop(
	ctx context.Context,
	wake <-chan struct{},
	fallbackInterval time.Duration,
	poll func(),
) {
	if fallbackInterval <= 0 {
		fallbackInterval = reportWorkerFallbackInterval
	}
	ticker := time.NewTicker(fallbackInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-wake:
		case <-ticker.C:
		}
		poll()
	}
}

func wakeExportWorkers(count int) {
	activeSlots := plugin.GetConfig().MaxConcurrentExports
	if activeSlots > len(exportWorkerWake) {
		activeSlots = len(exportWorkerWake)
	}
	if activeSlots <= 0 || count <= 0 {
		return
	}
	if count > activeSlots {
		count = activeSlots
	}
	start := int(exportWorkerWakeCursor.Add(uint64(count))-uint64(count)) % activeSlots
	for offset := 0; offset < count; offset++ {
		wakeReportWorker(exportWorkerWake[(start+offset)%activeSlots], 1)
	}
}

func wakeDeliveryWorker() {
	wakeReportWorker(deliveryWorkerWake, 1)
}

func wakeReportWorker(wake chan<- struct{}, count int) {
	for index := 0; index < count; index++ {
		select {
		case wake <- struct{}{}:
		default:
			return
		}
	}
}
