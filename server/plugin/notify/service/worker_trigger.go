package service

import (
	"context"
	"sync/atomic"
	"time"
)

const notifyWorkerFallbackInterval = 30 * time.Second

var (
	deliveryWorkerWake       = newDeliveryWorkerWakeChannels()
	deliveryWorkerWakeCursor atomic.Uint64
)

func newDeliveryWorkerWakeChannels() [maxDeliveryWorkerSlots]chan struct{} {
	var wake [maxDeliveryWorkerSlots]chan struct{}
	for index := range wake {
		wake[index] = make(chan struct{}, 1)
	}
	return wake
}

func runNotifyDeliveryWorkerLoop(
	ctx context.Context,
	wake <-chan struct{},
	fallbackInterval time.Duration,
	poll func(),
) {
	if fallbackInterval <= 0 {
		fallbackInterval = notifyWorkerFallbackInterval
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

func wakeDeliveryWorkers(count int) {
	runtime := RuntimeConfig()
	activeSlots := runtime.WorkerConcurrency
	if !runtime.DeliveryWorkerEnabled || activeSlots <= 0 || count <= 0 {
		return
	}
	if activeSlots > len(deliveryWorkerWake) {
		activeSlots = len(deliveryWorkerWake)
	}
	if count > activeSlots {
		count = activeSlots
	}
	start := int(deliveryWorkerWakeCursor.Add(uint64(count))-uint64(count)) % activeSlots
	for offset := 0; offset < count; offset++ {
		select {
		case deliveryWorkerWake[(start+offset)%activeSlots] <- struct{}{}:
		default:
		}
	}
}
