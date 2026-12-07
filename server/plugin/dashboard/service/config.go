package service

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/core/logger"
	pgorm "github.com/kumo-group/koauth/pkg/gorm"
	dashboardConfig "github.com/kumo-group/koauth/plugin/dashboard/config"
	"github.com/kumo-group/koauth/plugin/dashboard/model"
	"github.com/kumo-group/koauth/plugin/dashboard/plugin"
	"gorm.io/gorm"
)

const dashboardConfigID uint = 1

var dashboardConfigReloaderOnce sync.Once

type ConfigService struct{}

func defaultDashboardConfig() model.DashboardConfig {
	value := dashboardConfig.Config{}.WithDefaults()
	return model.DashboardConfig{
		KMA_MODEL:            pgorm.KMA_MODEL{ID: dashboardConfigID},
		Version:              1,
		MaxPanels:            value.MaxPanels,
		MaxVariables:         value.MaxVariables,
		MaxGrants:            value.MaxGrants,
		MinRefreshInterval:   value.MinRefreshInterval,
		DashboardTimeout:     value.DashboardTimeout,
		MaxPanelConcurrency:  value.MaxPanelConcurrency,
		MaxConcurrentQueries: value.MaxConcurrentQueries,
		MaxConcurrentRuns:    value.MaxConcurrentRuns,
		MaxPanelResultRows:   value.MaxPanelResultRows,
	}
}

func dashboardRuntimeConfig(value model.DashboardConfig) dashboardConfig.Config {
	return dashboardConfig.Config{
		MaxPanels:            value.MaxPanels,
		MaxVariables:         value.MaxVariables,
		MaxGrants:            value.MaxGrants,
		MinRefreshInterval:   value.MinRefreshInterval,
		DashboardTimeout:     value.DashboardTimeout,
		MaxPanelConcurrency:  value.MaxPanelConcurrency,
		MaxConcurrentQueries: value.MaxConcurrentQueries,
		MaxConcurrentRuns:    value.MaxConcurrentRuns,
		MaxPanelResultRows:   value.MaxPanelResultRows,
	}.WithDefaults()
}

func dashboardConfigInput(value model.DashboardConfig) model.UpdateDashboardConfig {
	return model.UpdateDashboardConfig{
		Version:                  value.Version,
		MaxPanels:                value.MaxPanels,
		MaxVariables:             value.MaxVariables,
		MaxGrants:                value.MaxGrants,
		MinRefreshInterval:       value.MinRefreshInterval,
		DashboardTimeout:         value.DashboardTimeout,
		MaxPanelConcurrency:      value.MaxPanelConcurrency,
		MaxConcurrentQueries:     value.MaxConcurrentQueries,
		MaxConcurrentRunsPerUser: value.MaxConcurrentRuns,
		MaxPanelResultRows:       value.MaxPanelResultRows,
	}
}

func (s ConfigService) Get(ctx context.Context) (model.DashboardConfig, error) {
	if global.KMA_DB == nil {
		return model.DashboardConfig{}, errors.New("数据库尚未初始化")
	}
	value := defaultDashboardConfig()
	if err := global.KMA_DB.WithContext(ctx).Where("id = ?", dashboardConfigID).FirstOrCreate(&value).Error; err != nil {
		return model.DashboardConfig{}, err
	}
	if err := validateDashboardConfig(dashboardConfigInput(value)); err != nil {
		return model.DashboardConfig{}, fmt.Errorf("数据库中的看板运行配置不合法: %w", err)
	}
	plugin.SetConfig(dashboardRuntimeConfig(value))
	return value, nil
}

func (s ConfigService) Update(ctx context.Context, input model.UpdateDashboardConfig) (model.DashboardConfig, error) {
	if global.KMA_DB == nil {
		return model.DashboardConfig{}, errors.New("数据库尚未初始化")
	}
	if err := validateDashboardConfig(input); err != nil {
		return model.DashboardConfig{}, err
	}
	updates := map[string]any{
		"max_panels":                   input.MaxPanels,
		"max_variables":                input.MaxVariables,
		"max_grants":                   input.MaxGrants,
		"min_refresh_interval":         input.MinRefreshInterval,
		"dashboard_timeout":            input.DashboardTimeout,
		"max_panel_concurrency":        input.MaxPanelConcurrency,
		"max_concurrent_queries":       input.MaxConcurrentQueries,
		"max_concurrent_runs_per_user": input.MaxConcurrentRunsPerUser,
		"max_panel_result_rows":        input.MaxPanelResultRows,
		"version":                      gorm.Expr("version + 1"),
	}
	result := global.KMA_DB.WithContext(ctx).Model(&model.DashboardConfig{}).
		Where("id = ? AND version = ?", dashboardConfigID, input.Version).
		Updates(updates)
	if result.Error != nil {
		return model.DashboardConfig{}, result.Error
	}
	if result.RowsAffected != 1 {
		return model.DashboardConfig{}, ErrDashboardConfigConflict
	}
	return s.Get(ctx)
}

func (s ConfigService) Load(ctx context.Context) error {
	_, err := s.Get(ctx)
	return err
}

func (s ConfigService) StartReloader(ctx context.Context) {
	dashboardConfigReloaderOnce.Do(func() {
		go func() {
			ticker := time.NewTicker(5 * time.Second)
			defer ticker.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					if _, err := s.Get(ctx); err != nil {
						logger.WithCtx(ctx).Mod("dashboard").Err(err).Error("同步看板运行配置失败")
					}
				}
			}
		}()
	})
}

func validateDashboardConfig(input model.UpdateDashboardConfig) error {
	checks := []struct {
		value int
		min   int
		max   int
		name  string
	}{
		{input.MaxPanels, 1, 100, "单个看板图表数"},
		{input.MaxVariables, 1, 100, "单个看板变量数"},
		{input.MaxGrants, 1, 500, "单个看板授权角色数"},
		{input.MinRefreshInterval, 1, 3600, "最小刷新间隔"},
		{input.DashboardTimeout, 1, 600, "看板执行超时"},
		{input.MaxPanelConcurrency, 1, 32, "单次看板图表并发数"},
		{input.MaxConcurrentQueries, 1, 256, "全局查询并发数"},
		{input.MaxConcurrentRunsPerUser, 1, 20, "单用户并发执行数"},
		{input.MaxPanelResultRows, 1, 10000, "单图表结果行数"},
	}
	for _, check := range checks {
		if check.value < check.min || check.value > check.max {
			return validationError(check.name + "超出允许范围")
		}
	}
	if input.MaxPanelConcurrency > input.MaxConcurrentQueries {
		return validationError("单次看板图表并发数不能超过全局查询并发数")
	}
	return nil
}
