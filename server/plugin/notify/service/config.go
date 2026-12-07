package service

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"time"

	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/core/logger"
	pgorm "github.com/kumo-group/koauth/pkg/gorm"
	notifyConfig "github.com/kumo-group/koauth/plugin/notify/config"
	"github.com/kumo-group/koauth/plugin/notify/model"
	"github.com/kumo-group/koauth/plugin/notify/plugin"
	"github.com/kumo-group/koauth/utils/datascope"
	"gorm.io/gorm"
)

const notifyConfigID uint = 1

var (
	runtimeConfig     atomic.Value // notifyConfig.Config
	runtimeVersion    atomic.Uint64
	configReloadeOnce sync.Once
)

type configService struct{}

// RuntimeConfig 返回当前生效的运行配置，未初始化时回落到默认值。
func RuntimeConfig() notifyConfig.Config {
	if value, ok := runtimeConfig.Load().(notifyConfig.Config); ok {
		return value
	}
	return plugin.Config.WithDefaults()
}

func defaultConfigRecord() model.NotifyConfig {
	value := plugin.Config.WithDefaults()
	return model.NotifyConfig{
		KMA_MODEL:                 pgorm.KMA_MODEL{ID: notifyConfigID},
		Version:                   1,
		MaxReceiversPerMessage:    value.MaxReceiversPerMessage,
		MaxAttempts:               value.MaxAttempts,
		LeaseSeconds:              value.LeaseSeconds,
		DeliveryTimeout:           value.DeliveryTimeout,
		WorkerConcurrency:         value.WorkerConcurrency,
		DeliveryWorkerEnabled:     value.DeliveryWorkerEnabled,
		InboxRetentionDays:        value.InboxRetentionDays,
		SuppressWindowMinutes:     value.SuppressWindowMinutes,
		DefaultQuietStart:         value.DefaultQuietStart,
		DefaultQuietEnd:           value.DefaultQuietEnd,
		DefaultTimezone:           value.DefaultTimezone,
		WebhookHostWhitelist:      value.WebhookHostWhitelist,
		WebhookDenyPrivateNetwork: value.WebhookDenyPrivateNetwork,
	}
}

func toRuntime(record model.NotifyConfig) notifyConfig.Config {
	return notifyConfig.Config{
		MaxReceiversPerMessage:    record.MaxReceiversPerMessage,
		MaxAttempts:               record.MaxAttempts,
		LeaseSeconds:              record.LeaseSeconds,
		DeliveryTimeout:           record.DeliveryTimeout,
		WorkerConcurrency:         record.WorkerConcurrency,
		DeliveryWorkerEnabled:     record.DeliveryWorkerEnabled,
		InboxRetentionDays:        record.InboxRetentionDays,
		SuppressWindowMinutes:     record.SuppressWindowMinutes,
		DefaultQuietStart:         record.DefaultQuietStart,
		DefaultQuietEnd:           record.DefaultQuietEnd,
		DefaultTimezone:           record.DefaultTimezone,
		WebhookHostWhitelist:      record.WebhookHostWhitelist,
		WebhookDenyPrivateNetwork: record.WebhookDenyPrivateNetwork,
	}.WithDefaults()
}

func findNotifyConfig(db *gorm.DB) (record model.NotifyConfig, exists bool, err error) {
	query := db.Model(new(model.NotifyConfig)).Where("id = ?", notifyConfigID)
	var count int64
	if err = query.Count(&count).Error; err != nil || count == 0 {
		return record, false, err
	}
	result := query.Limit(1).Find(&record)
	if result.Error != nil {
		return record, false, result.Error
	}
	return record, result.RowsAffected > 0, nil
}

// EnsureConfig 保证单行配置存在并载入内存，插件启动时调用。
func EnsureConfig(ctx context.Context) error {
	systemCtx := datascope.WithSystem(ctx)
	db := global.KMA_DB.WithContext(systemCtx)
	record, exists, err := findNotifyConfig(db)
	if err != nil {
		return err
	}
	if !exists {
		record = defaultConfigRecord()
		if err = db.Create(&record).Error; err != nil {
			return err
		}
	}
	applyRuntimeConfig(record)
	return nil
}

func applyRuntimeConfig(record model.NotifyConfig) {
	previous := RuntimeConfig()
	current := toRuntime(record)
	runtimeConfig.Store(current)
	runtimeVersion.Store(record.Version)
	if current.DeliveryWorkerEnabled &&
		(!previous.DeliveryWorkerEnabled || current.WorkerConcurrency > previous.WorkerConcurrency) {
		wakeDeliveryWorkers(current.WorkerConcurrency)
	}
}

// StartConfigReloader 按版本号轮询同步其他实例的配置改动。
func StartConfigReloader(ctx context.Context) {
	configReloadeOnce.Do(func() {
		go func() {
			ticker := time.NewTicker(30 * time.Second)
			defer ticker.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					if global.KMA_DB == nil {
						continue
					}
					record, exists, err := findNotifyConfig(global.KMA_DB.WithContext(datascope.WithSystem(ctx)))
					if err != nil || !exists {
						continue
					}
					if record.Version != runtimeVersion.Load() {
						applyRuntimeConfig(record)
					}
				}
			}
		}()
	})
}

// GetConfig 读取运行配置
func (s *configService) GetConfig(ctx context.Context) (record model.NotifyConfig, err error) {
	record, exists, err := findNotifyConfig(global.KMA_DB.WithContext(ctx))
	if err != nil {
		return record, err
	}
	if !exists {
		record = defaultConfigRecord()
	}
	return record, nil
}

// UpdateConfig 更新运行配置。保存后本实例立即生效，其他实例按版本轮询同步。
func (s *configService) UpdateConfig(ctx context.Context, input model.ConfigInput) (model.NotifyConfig, error) {
	value := notifyConfig.Config{
		MaxReceiversPerMessage:    input.MaxReceiversPerMessage,
		MaxAttempts:               input.MaxAttempts,
		LeaseSeconds:              input.LeaseSeconds,
		DeliveryTimeout:           input.DeliveryTimeout,
		WorkerConcurrency:         input.WorkerConcurrency,
		DeliveryWorkerEnabled:     input.DeliveryWorkerEnabled,
		InboxRetentionDays:        input.InboxRetentionDays,
		SuppressWindowMinutes:     input.SuppressWindowMinutes,
		DefaultQuietStart:         input.DefaultQuietStart,
		DefaultQuietEnd:           input.DefaultQuietEnd,
		DefaultTimezone:           input.DefaultTimezone,
		WebhookHostWhitelist:      input.WebhookHostWhitelist,
		WebhookDenyPrivateNetwork: input.WebhookDenyPrivateNetwork,
	}.WithDefaults()

	db := global.KMA_DB.WithContext(ctx)
	record, exists, err := findNotifyConfig(db)
	if err != nil {
		return record, err
	}
	if !exists {
		record = defaultConfigRecord()
		if err := db.Create(&record).Error; err != nil {
			return record, err
		}
	}
	updates := map[string]any{
		"version":                      gorm.Expr("version + 1"),
		"max_receivers_per_message":    value.MaxReceiversPerMessage,
		"max_attempts":                 value.MaxAttempts,
		"lease_seconds":                value.LeaseSeconds,
		"delivery_timeout":             value.DeliveryTimeout,
		"worker_concurrency":           value.WorkerConcurrency,
		"delivery_worker_enabled":      value.DeliveryWorkerEnabled,
		"inbox_retention_days":         value.InboxRetentionDays,
		"suppress_window_minutes":      value.SuppressWindowMinutes,
		"default_quiet_start":          value.DefaultQuietStart,
		"default_quiet_end":            value.DefaultQuietEnd,
		"default_timezone":             value.DefaultTimezone,
		"webhook_host_whitelist":       value.WebhookHostWhitelist,
		"webhook_deny_private_network": value.WebhookDenyPrivateNetwork,
	}
	if err := db.Model(&model.NotifyConfig{}).Where("id = ?", notifyConfigID).Updates(updates).Error; err != nil {
		return record, err
	}
	record, exists, err = findNotifyConfig(db)
	if err != nil {
		return record, err
	}
	if !exists {
		return record, errors.New("通知运行配置更新后不存在")
	}
	applyRuntimeConfig(record)
	logger.WithCtx(ctx).Mod("notify").Info("通知运行配置已更新")
	return record, nil
}
