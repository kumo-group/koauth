package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"

	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/core/logger"
	pgorm "github.com/kumo-group/koauth/pkg/gorm"
	"github.com/kumo-group/koauth/plugin/flow/model"
	"github.com/kumo-group/koauth/utils/datascope"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

const (
	flowConfigID           uint = 1
	flowConfigPollInterval      = 30 * time.Second
)

var (
	flowRuntimeConfig     atomic.Value
	flowConfigPollerOnce  sync.Once
	ErrFlowConfigConflict = errors.New("flow 配置已被其他管理员更新")
)

type ConfigService struct{}

func DefaultFlowConfig() model.FlowConfig {
	return model.FlowConfig{
		KMA_MODEL:                 pgorm.KMA_MODEL{ID: flowConfigID},
		Version:                   1,
		MaxNodesPerGraph:          200,
		MaxParallelBranches:       20,
		MaxActiveWorksPerUser:     50,
		ScriptNodeEnabled:         false,
		ScriptRunnerWhitelist:     datatypes.JSON(`[]`),
		ScriptTimeout:             10,
		HTTPNodeTimeout:           10,
		HTTPHostWhitelist:         datatypes.JSON(`[]`),
		HTTPDenyPrivateNetwork:    true,
		RemindIntervalMinutes:     240,
		TaskExpireAction:          "remind",
		TimeoutWorkerEnabled:      true,
		NotifyCompensationEnabled: true,
		NotifyScanIntervalSeconds: 30,
		NotifyBatchSize:           100,
		NotifyMaxAttempts:         10,
		NotifyLeaseSeconds:        60,
		SerialPrefix:              "FLOW",
		SerialDateFormat:          "yyyyMMdd",
		SerialDigits:              5,
		PreventDuplicateBiz:       true,
		MaxGrantsPerFlow:          100,
	}
}

func RuntimeFlowConfig() model.FlowConfig {
	if value, ok := flowRuntimeConfig.Load().(model.FlowConfig); ok {
		return value
	}
	return DefaultFlowConfig()
}

func EnsureFlowConfig(ctx context.Context) error {
	db := global.KMA_DB.WithContext(datascope.WithSystem(ctx))
	record, exists, err := findFlowConfig(db)
	if err != nil {
		return err
	}
	if !exists {
		record = DefaultFlowConfig()
		if err = db.Create(&record).Error; err != nil {
			if concurrent, found, lookupErr := findFlowConfig(db); lookupErr == nil && found {
				record = concurrent
			} else {
				return err
			}
		}
	}
	flowRuntimeConfig.Store(record)
	return nil
}

// RefreshRuntimeFlowConfig loads a newer config version written by another instance.
func RefreshRuntimeFlowConfig(ctx context.Context) (bool, error) {
	record, exists, err := findFlowConfig(global.KMA_DB.WithContext(datascope.WithSystem(ctx)))
	if err != nil || !exists {
		return false, err
	}
	current := RuntimeFlowConfig()
	if record.Version <= current.Version {
		return false, nil
	}
	flowRuntimeConfig.Store(record)
	return true, nil
}

// StartFlowConfigPolling keeps the in-memory runtime limits synchronized across instances.
func StartFlowConfigPolling(ctx context.Context) {
	flowConfigPollerOnce.Do(func() {
		go func() {
			ticker := time.NewTicker(flowConfigPollInterval)
			defer ticker.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					if global.KMA_DB == nil {
						continue
					}
					if _, err := RefreshRuntimeFlowConfig(ctx); err != nil {
						logger.WithCtx(ctx).Mod("flow").Err(err).Error("同步流程运行配置失败")
					}
				}
			}
		}()
	})
}

func (s *ConfigService) Get(ctx context.Context) (model.FlowConfig, error) {
	record, exists, err := findFlowConfig(global.KMA_DB.WithContext(ctx))
	if err != nil {
		return record, err
	}
	if !exists {
		return DefaultFlowConfig(), nil
	}
	return record, nil
}

func (s *ConfigService) Update(ctx context.Context, input model.FlowConfig) (model.FlowConfig, error) {
	if err := validateFlowConfig(input); err != nil {
		return model.FlowConfig{}, err
	}
	updates := map[string]any{
		"version":                      gorm.Expr("version + 1"),
		"max_nodes_per_graph":          input.MaxNodesPerGraph,
		"max_parallel_branches":        input.MaxParallelBranches,
		"max_active_works_per_user":    input.MaxActiveWorksPerUser,
		"script_node_enabled":          input.ScriptNodeEnabled,
		"script_runner_whitelist":      input.ScriptRunnerWhitelist,
		"script_timeout":               input.ScriptTimeout,
		"http_node_timeout":            input.HTTPNodeTimeout,
		"http_host_whitelist":          input.HTTPHostWhitelist,
		"http_deny_private_network":    input.HTTPDenyPrivateNetwork,
		"remind_interval_minutes":      input.RemindIntervalMinutes,
		"task_expire_action":           input.TaskExpireAction,
		"timeout_worker_enabled":       input.TimeoutWorkerEnabled,
		"notify_compensation_enabled":  input.NotifyCompensationEnabled,
		"notify_scan_interval_seconds": input.NotifyScanIntervalSeconds,
		"notify_batch_size":            input.NotifyBatchSize,
		"notify_max_attempts":          input.NotifyMaxAttempts,
		"notify_lease_seconds":         input.NotifyLeaseSeconds,
		"serial_prefix":                strings.TrimSpace(input.SerialPrefix),
		"serial_date_format":           input.SerialDateFormat,
		"serial_digits":                input.SerialDigits,
		"prevent_duplicate_biz":        input.PreventDuplicateBiz,
		"max_grants_per_flow":          input.MaxGrantsPerFlow,
	}
	db := global.KMA_DB.WithContext(ctx)
	result := db.Model(new(model.FlowConfig)).
		Where("id = ? AND version = ?", flowConfigID, input.Version).
		Updates(updates)
	if result.Error != nil {
		return model.FlowConfig{}, result.Error
	}
	if result.RowsAffected != 1 {
		return model.FlowConfig{}, ErrFlowConfigConflict
	}
	record, exists, err := findFlowConfig(db)
	if err != nil {
		return model.FlowConfig{}, err
	}
	if !exists {
		return model.FlowConfig{}, errors.New("flow 配置更新后不存在")
	}
	flowRuntimeConfig.Store(record)
	return record, nil
}

func findFlowConfig(db *gorm.DB) (record model.FlowConfig, exists bool, err error) {
	query := db.Model(new(model.FlowConfig)).Where("id = ?", flowConfigID)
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

func validateFlowConfig(value model.FlowConfig) error {
	checks := []struct {
		name       string
		value, min int
		max        int
	}{
		{"maxNodesPerGraph", value.MaxNodesPerGraph, 2, 2000},
		{"maxParallelBranches", value.MaxParallelBranches, 2, 100},
		{"maxActiveWorksPerUser", value.MaxActiveWorksPerUser, 1, 10000},
		{"scriptTimeout", value.ScriptTimeout, 1, 300},
		{"httpNodeTimeout", value.HTTPNodeTimeout, 1, 120},
		{"remindIntervalMinutes", value.RemindIntervalMinutes, 1, 10080},
		{"notifyScanIntervalSeconds", value.NotifyScanIntervalSeconds, 30, 3600},
		{"notifyBatchSize", value.NotifyBatchSize, 1, 1000},
		{"notifyMaxAttempts", value.NotifyMaxAttempts, 1, 100},
		{"notifyLeaseSeconds", value.NotifyLeaseSeconds, 5, 3600},
		{"serialDigits", value.SerialDigits, 3, 12},
		{"maxGrantsPerFlow", value.MaxGrantsPerFlow, 1, 1000},
	}
	for _, check := range checks {
		if check.value < check.min || check.value > check.max {
			return fmt.Errorf("%s 必须在 %d 到 %d 之间", check.name, check.min, check.max)
		}
	}
	switch value.TaskExpireAction {
	case "remind", "auto_approve", "auto_reject":
	default:
		return errors.New("taskExpireAction 必须为 remind、auto_approve 或 auto_reject")
	}
	if prefix := strings.TrimSpace(value.SerialPrefix); prefix == "" || len(prefix) > 32 {
		return errors.New("serialPrefix 长度必须在 1 到 32 之间")
	}
	switch value.SerialDateFormat {
	case "yyyyMMdd", "yyyyMM", "yyyy":
	default:
		return errors.New("serialDateFormat 仅支持 yyyyMMdd、yyyyMM 或 yyyy")
	}
	runners, err := parseWhitelist(value.ScriptRunnerWhitelist, "scriptRunnerWhitelist")
	if err != nil {
		return err
	}
	if value.ScriptNodeEnabled && len(runners) == 0 {
		return errors.New("启用脚本节点时至少配置一个 Runner 绝对路径")
	}
	for _, runner := range runners {
		if runner == "" || strings.TrimSpace(runner) != runner || strings.IndexFunc(runner, unicode.IsSpace) >= 0 {
			return errors.New("Runner 白名单不能包含空值或空白字符")
		}
		if !filepath.IsAbs(runner) {
			return fmt.Errorf("Runner 白名单必须使用绝对路径: %s", runner)
		}
	}
	hosts, err := parseWhitelist(value.HTTPHostWhitelist, "httpHostWhitelist")
	if err != nil {
		return err
	}
	for _, host := range hosts {
		if !validHostWhitelistEntry(host) {
			return fmt.Errorf("HTTP Host 白名单项格式无效: %s", host)
		}
	}
	return nil
}

func parseWhitelist(raw datatypes.JSON, name string) ([]string, error) {
	var values []string
	if err := json.Unmarshal(raw, &values); err != nil || values == nil {
		return nil, fmt.Errorf("%s 必须是字符串数组", name)
	}
	return values, nil
}

func validHostWhitelistEntry(value string) bool {
	if value == "" || strings.TrimSpace(value) != value || strings.IndexFunc(value, unicode.IsSpace) >= 0 {
		return false
	}
	if net.ParseIP(value) != nil {
		return true
	}
	if strings.ContainsAny(value, "/\\:@?#[]") || value == "*" {
		return false
	}
	if strings.HasPrefix(value, "*.") {
		base := strings.TrimPrefix(value, "*.")
		return strings.Contains(base, ".") && validDNSName(base)
	}
	return !strings.Contains(value, "*") && validDNSName(value)
}

func validDNSName(value string) bool {
	if len(value) == 0 || len(value) > 253 || strings.HasPrefix(value, ".") || strings.HasSuffix(value, ".") {
		return false
	}
	for _, label := range strings.Split(value, ".") {
		if len(label) == 0 || len(label) > 63 || !isASCIIAlphaNumeric(label[0]) || !isASCIIAlphaNumeric(label[len(label)-1]) {
			return false
		}
		for index := 1; index < len(label)-1; index++ {
			if !isASCIIAlphaNumeric(label[index]) && label[index] != '-' {
				return false
			}
		}
	}
	return true
}

func isASCIIAlphaNumeric(value byte) bool {
	return value >= 'a' && value <= 'z' || value >= 'A' && value <= 'Z' || value >= '0' && value <= '9'
}
