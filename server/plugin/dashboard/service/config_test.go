package service

import (
	"context"
	"testing"

	"github.com/kumo-group/koauth/internal/testutil"
	"github.com/kumo-group/koauth/plugin/dashboard/model"
	dashboardReq "github.com/kumo-group/koauth/plugin/dashboard/model/request"
	"github.com/kumo-group/koauth/plugin/dashboard/plugin"
	"github.com/stretchr/testify/require"
)

func dashboardConfigRequest(value model.DashboardConfig) dashboardReq.UpdateDashboardConfig {
	return dashboardReq.UpdateDashboardConfig{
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

func TestDashboardConfigPersistsAndRejectsStaleUpdates(t *testing.T) {
	testutil.NewMemoryDB(t, &model.DashboardConfig{})
	oldRuntime := plugin.GetConfig()
	t.Cleanup(func() { plugin.SetConfig(oldRuntime) })

	service := ConfigService{}
	value, err := service.Get(context.Background())
	require.NoError(t, err)
	require.Equal(t, uint64(1), value.Version)
	require.Equal(t, 30, value.MaxPanels)
	require.Equal(t, value.MaxConcurrentQueries, plugin.GetConfig().MaxConcurrentQueries)

	input := dashboardConfigRequest(value)
	input.MaxPanels = 40
	updated, err := service.Update(context.Background(), input)
	require.NoError(t, err)
	require.Equal(t, uint64(2), updated.Version)
	require.Equal(t, 40, updated.MaxPanels)
	require.Equal(t, 40, plugin.GetConfig().MaxPanels)

	_, err = service.Update(context.Background(), input)
	require.ErrorIs(t, err, ErrDashboardConfigConflict)
}

func TestDashboardConfigValidatesConcurrency(t *testing.T) {
	input := dashboardConfigRequest(defaultDashboardConfig())
	input.MaxPanelConcurrency = input.MaxConcurrentQueries + 1
	var validation *ValidationError
	require.ErrorAs(t, validateDashboardConfig(input), &validation)
}
