package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/kumo-group/koauth/internal/testutil"
	"github.com/kumo-group/koauth/model/system"
	dashboardModel "github.com/kumo-group/koauth/plugin/dashboard/model"
	dashboardReq "github.com/kumo-group/koauth/plugin/dashboard/model/request"
	dashboardPlugin "github.com/kumo-group/koauth/plugin/dashboard/plugin"
	datasetModel "github.com/kumo-group/koauth/plugin/dataset/model"
	datasetReq "github.com/kumo-group/koauth/plugin/dataset/model/request"
	datasetService "github.com/kumo-group/koauth/plugin/dataset/service"
	"github.com/kumo-group/koauth/utils/datascope"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

type dashboardTestOrder struct {
	ID         uint `gorm:"primarykey"`
	Department string
	Amount     float64
	CreatedBy  uint `gorm:"column:created_by"`
	DeptID     uint `gorm:"column:dept_id"`
}

func (dashboardTestOrder) TableName() string { return "dashboard_test_orders" }

func newDashboardServiceTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	models := append([]any{}, dashboardModel.AllModels()...)
	models = append(models, datasetModel.AllModels()...)
	models = append(models, &dashboardTestOrder{}, &system.SysAuthority{})
	db := testutil.NewMemoryDB(t, append(models, testutil.WithDataScopeCallbacks())...)
	require.NoError(t, db.Create(&[]system.SysAuthority{
		{AuthorityId: 888, AuthorityName: "管理员"},
		{AuthorityId: 999, AuthorityName: "查看者"},
	}).Error)
	return db
}

func dashboardIdentity() context.Context {
	return datascope.WithIdentity(context.Background(), &datascope.Identity{
		UserID: 1, AuthorityID: 888, DeptID: 10, DeptIDs: []uint{10}, Scope: datascope.ScopeAll,
	})
}

func createPublishedDashboardDataset(t *testing.T, db *gorm.DB, ctx context.Context) {
	t.Helper()
	require.NoError(t, db.WithContext(datascope.WithSystem(context.Background())).Create(&[]dashboardTestOrder{
		{Department: "研发", Amount: 120, CreatedBy: 1, DeptID: 10},
		{Department: "研发", Amount: 80, CreatedBy: 2, DeptID: 20},
		{Department: "销售", Amount: 50, CreatedBy: 3, DeptID: 30},
	}).Error)

	dataset, err := datasetService.Service.Dataset.Create(ctx, datasetReq.SaveDataset{
		Name: "看板订单", Code: "dashboard_orders", Type: datasetModel.DatasetTypeTable,
		Source: datasetReq.SourceConfig{TableName: "dashboard_test_orders", MaxRows: 100, Timeout: 5},
		Fields: []datasetReq.FieldConfig{
			{Name: "department", Label: "部门", Type: "string", Role: "dimension", Visible: true, Filterable: true, Sortable: true},
			{Name: "amount", Label: "金额", Type: "number", Role: "measure", Visible: true, Filterable: true, Sortable: true, Aggregatable: true, DefaultAggregation: "sum"},
			{Name: "created_by", Label: "创建人", Type: "integer", Role: "dimension", Visible: false},
			{Name: "dept_id", Label: "部门ID", Type: "integer", Role: "dimension", Visible: false},
		},
		Parameters: []datasetReq.ParameterConfig{
			{Name: "department", Label: "部门", Type: "select", Field: "department", Operator: "eq", Required: true},
		},
		Grants: []datasetReq.GrantConfig{{AuthorityID: 888, CanDescribe: true, CanExecute: true}},
	})
	require.NoError(t, err)
	_, err = datasetService.Service.Dataset.Publish(ctx, dataset.ID)
	require.NoError(t, err)
}

func dashboardSaveRequest() dashboardReq.SaveDashboard {
	return dashboardReq.SaveDashboard{
		Name: "销售概览", Code: "sales_overview", Status: dashboardModel.DashboardStatusEnabled,
		RefreshInterval: 30, Layout: dashboardReq.DashboardLayout{Columns: 24},
		Panels: []dashboardReq.PanelConfig{{
			Title: "部门销售额", ChartType: "bar", DatasetCode: "dashboard_orders", Status: dashboardModel.PanelStatusEnabled,
			Query: datasetReq.ExecuteDataset{
				Mode:       datasetModel.QueryModeAggregate,
				Dimensions: []string{"department"},
				Measures:   []datasetReq.QueryMeasure{{Field: "amount", Aggregation: "sum", Alias: "total_amount", Label: "销售总额"}},
			},
			Chart: dashboardReq.ChartConfig{
				CategoryField: "department", ValueFields: []string{"total_amount"}, ShowLegend: true,
				SeriesColors: map[string]string{"total_amount": "#2563EB"},
			},
			Layout: dashboardReq.PanelLayout{Span: 12, Height: 360},
		}},
		Variables: []dashboardReq.VariableConfig{{
			Name: "department", Label: "部门", Type: "select", DatasetCode: "dashboard_orders",
			Parameter: "department", Required: true,
		}},
	}
}

func TestNormalizePanelLayoutSupportsGridCoordinatesAndLegacySize(t *testing.T) {
	current := dashboardReq.PanelLayout{X: 18, Y: 3, W: 10, H: 6}
	normalizePanelLayout(&current)
	require.Equal(t, dashboardReq.PanelLayout{X: 14, Y: 3, W: 10, H: 6, Span: 10, Height: 432}, current)

	legacy := dashboardReq.PanelLayout{Span: 12, Height: 360}
	normalizePanelLayout(&legacy)
	require.Equal(t, dashboardReq.PanelLayout{X: 0, Y: 0, W: 12, H: 5, Span: 12, Height: 360}, legacy)
}

func TestDashboardCRUDAndDatasetExecution(t *testing.T) {
	db := newDashboardServiceTestDB(t)
	ctx := dashboardIdentity()
	createPublishedDashboardDataset(t, db, ctx)

	svc := DashboardService{}
	dashboard, err := svc.Create(ctx, dashboardSaveRequest())
	require.NoError(t, err)
	require.NotZero(t, dashboard.ID)
	require.Equal(t, uint64(1), dashboard.Version)
	require.Len(t, dashboard.Panels, 1)
	require.Contains(t, string(dashboard.Panels[0].QueryJSON), `"label":"销售总额"`)
	require.Contains(t, string(dashboard.Panels[0].ChartJSON), `"seriesColors":{"total_amount":"#2563EB"}`)
	require.Len(t, dashboard.Variables, 1)
	require.NotZero(t, dashboard.Panels[0].Revision)
	require.True(t, dashboard.CanManage)
	require.Len(t, dashboard.Grants, 1)
	require.Contains(t, string(dashboard.Panels[0].LayoutJSON), `"w":12`)
	require.Contains(t, string(dashboard.Panels[0].LayoutJSON), `"h":5`)

	result, err := svc.RunDashboard(ctx, dashboardReq.RunDashboard{
		DashboardID: dashboard.ID,
		Variables:   map[string]any{"department": "研发"},
	})
	require.NoError(t, err)
	require.Len(t, result.Results, 1)
	require.Empty(t, result.Results[0].Error)
	require.Len(t, result.Results[0].Result.Rows, 1)
	require.Equal(t, "研发", result.Results[0].Result.Rows[0]["department"])
	require.Equal(t, float64(200), result.Results[0].Result.Rows[0]["total_amount"])
	require.Equal(t, "销售总额", result.Results[0].Result.Columns[1].Label)

	list, total, err := svc.List(ctx, dashboardReq.DashboardSearch{Code: "sales_overview"})
	require.NoError(t, err)
	require.Equal(t, int64(1), total)
	require.Len(t, list, 1)
}

func TestDashboardRequiredVariableFailureIsIsolated(t *testing.T) {
	db := newDashboardServiceTestDB(t)
	ctx := dashboardIdentity()
	createPublishedDashboardDataset(t, db, ctx)
	dashboard, err := (DashboardService{}).Create(ctx, dashboardSaveRequest())
	require.NoError(t, err)

	result, err := (DashboardService{}).RunDashboard(ctx, dashboardReq.RunDashboard{DashboardID: dashboard.ID})
	require.NoError(t, err)
	require.Len(t, result.Results, 1)
	require.Contains(t, result.Results[0].Error, "缺少必填搜索条件")
}

func TestUpdateReplacesDashboardChildren(t *testing.T) {
	db := newDashboardServiceTestDB(t)
	ctx := dashboardIdentity()
	createPublishedDashboardDataset(t, db, ctx)
	svc := DashboardService{}
	input := dashboardSaveRequest()
	input.Panels = nil
	input.Variables = nil
	dashboard, err := svc.Create(ctx, input)
	require.NoError(t, err)

	input.ID = dashboard.ID
	input.Version = dashboard.Version
	input.Name = "销售概览 2"
	input.Panels = dashboardSaveRequest().Panels
	input.Variables = dashboardSaveRequest().Variables
	updated, err := svc.Update(ctx, input)
	require.NoError(t, err)
	require.Equal(t, "销售概览 2", updated.Name)
	require.Equal(t, uint64(2), updated.Version)
	require.Len(t, updated.Panels, 1)
	require.Len(t, updated.Variables, 1)

	panelID := updated.Panels[0].ID
	variableID := updated.Variables[0].ID
	input.Version = updated.Version
	input.Name = "销售概览 3"
	input.Panels[0].ID = panelID
	input.Variables[0].ID = variableID
	updatedAgain, err := svc.Update(ctx, input)
	require.NoError(t, err)
	require.Equal(t, panelID, updatedAgain.Panels[0].ID)
	require.Equal(t, variableID, updatedAgain.Variables[0].ID)

	_, err = svc.Update(ctx, input)
	require.ErrorIs(t, err, ErrDashboardConflict)

	input.Version = updatedAgain.Version
	input.Code = "changed_code"
	_, err = svc.Update(ctx, input)
	var validation *ValidationError
	require.ErrorAs(t, err, &validation)

	require.NoError(t, svc.Delete(ctx, dashboard.ID))
	_, err = svc.Get(ctx, dashboard.ID)
	require.ErrorIs(t, err, ErrDashboardNotFound)
}

func TestDashboardObjectPermissions(t *testing.T) {
	newDashboardServiceTestDB(t)
	adminCtx := dashboardIdentity()
	viewerCtx := datascope.WithIdentity(context.Background(), &datascope.Identity{
		UserID: 2, AuthorityID: 999, Scope: datascope.ScopeAll,
	})
	svc := DashboardService{}
	input := dashboardSaveRequest()
	input.Panels = nil
	input.Variables = nil
	dashboard, err := svc.Create(adminCtx, input)
	require.NoError(t, err)

	_, err = svc.Get(viewerCtx, dashboard.ID)
	require.ErrorIs(t, err, ErrDashboardForbidden)
	list, total, err := svc.List(viewerCtx, dashboardReq.DashboardSearch{})
	require.NoError(t, err)
	require.Empty(t, list)
	require.Zero(t, total)

	input.ID = dashboard.ID
	input.Version = dashboard.Version
	input.Grants = []dashboardReq.GrantConfig{{AuthorityID: 999, CanView: true}}
	dashboard, err = svc.Update(adminCtx, input)
	require.NoError(t, err)

	visible, err := svc.Get(viewerCtx, dashboard.ID)
	require.NoError(t, err)
	require.True(t, visible.CanView)
	require.False(t, visible.CanEdit)
	require.Empty(t, visible.Grants)
	list, total, err = svc.List(viewerCtx, dashboardReq.DashboardSearch{})
	require.NoError(t, err)
	require.Equal(t, int64(1), total)
	require.Len(t, list, 1)

	input.Version = dashboard.Version
	_, err = svc.Update(viewerCtx, input)
	require.ErrorIs(t, err, ErrDashboardForbidden)
	require.ErrorIs(t, svc.Delete(viewerCtx, dashboard.ID), ErrDashboardForbidden)
}

func TestDashboardRejectsUnknownGrantAuthority(t *testing.T) {
	newDashboardServiceTestDB(t)
	input := dashboardSaveRequest()
	input.Panels = nil
	input.Variables = nil
	input.Grants = []dashboardReq.GrantConfig{{AuthorityID: 1234, CanView: true}}

	_, err := (DashboardService{}).Create(dashboardIdentity(), input)
	var validation *ValidationError
	require.ErrorAs(t, err, &validation)
	require.Contains(t, validation.Message, "不存在")
}

func TestDashboardResourceLimits(t *testing.T) {
	input := dashboardSaveRequest()
	input.Panels = make([]dashboardReq.PanelConfig, 31)
	err := normalizeAndValidateDashboard(&input)
	require.Error(t, err)
	require.True(t, errors.Is(err, ErrDashboardLimit))

	input = dashboardSaveRequest()
	input.RefreshInterval = 1
	err = normalizeAndValidateDashboard(&input)
	require.Error(t, err)
	var validation *ValidationError
	require.ErrorAs(t, err, &validation)

	input = dashboardSaveRequest()
	input.Panels[0].Query.Filters = make([]datasetReq.QueryFilter, maxPanelFilters+1)
	err = normalizeAndValidateDashboard(&input)
	require.ErrorAs(t, err, &validation)

	grants := make([]dashboardReq.GrantConfig, dashboardPlugin.GetConfig().MaxGrants+1)
	err = normalizeAndValidateGrants(&grants)
	require.ErrorIs(t, err, ErrDashboardLimit)

	input = dashboardSaveRequest()
	duplicate := input.Variables[0]
	duplicate.Name = "department_copy"
	input.Variables = append(input.Variables, duplicate)
	err = normalizeAndValidateDashboard(&input)
	require.ErrorAs(t, err, &validation)
}

func TestDashboardSeriesColorsValidation(t *testing.T) {
	input := dashboardSaveRequest()
	input.Panels[0].Chart.SeriesColors = map[string]string{
		" 线上 ": " #123ABC ",
	}
	require.NoError(t, normalizeAndValidateDashboard(&input))
	require.Equal(t, map[string]string{"线上": "#123ABC"}, input.Panels[0].Chart.SeriesColors)

	input = dashboardSaveRequest()
	input.Panels[0].Chart.SeriesColors = map[string]string{"total_amount": "red"}
	err := normalizeAndValidateDashboard(&input)
	var validation *ValidationError
	require.ErrorAs(t, err, &validation)
	require.Contains(t, validation.Message, "颜色")
}

func TestDashboardTableColumnConfigValidation(t *testing.T) {
	scroll := false
	input := dashboardSaveRequest()
	input.Panels[0].ChartType = "table"
	input.Panels[0].Chart.TableHorizontalScroll = &scroll
	input.Panels[0].Chart.TableColumns = []dashboardReq.TableColumnConfig{
		{Field: "department", Fixed: "left", MinWidth: 96, MaxWidth: 180},
		{Field: "total_amount", Fixed: "", MinWidth: 120, MaxWidth: 360},
	}

	require.NoError(t, normalizeAndValidateDashboard(&input))
	require.False(t, *input.Panels[0].Chart.TableHorizontalScroll)
	require.Equal(t, "left", input.Panels[0].Chart.TableColumns[0].Fixed)

	input = dashboardSaveRequest()
	input.Panels[0].ChartType = "table"
	input.Panels[0].Chart.TableColumns = []dashboardReq.TableColumnConfig{
		{Field: "department", Fixed: "center", MinWidth: 120, MaxWidth: 360},
	}
	err := normalizeAndValidateDashboard(&input)
	var validation *ValidationError
	require.ErrorAs(t, err, &validation)
	require.Contains(t, validation.Message, "固定位置")

	input = dashboardSaveRequest()
	input.Panels[0].ChartType = "table"
	input.Panels[0].Chart.TableColumns = []dashboardReq.TableColumnConfig{
		{Field: "department", MinWidth: 320, MaxWidth: 160},
	}
	err = normalizeAndValidateDashboard(&input)
	require.ErrorAs(t, err, &validation)
	require.Contains(t, validation.Message, "最大宽度")
}

func TestDashboardRejectsTableColumnOutsideQueryOutput(t *testing.T) {
	db := newDashboardServiceTestDB(t)
	ctx := dashboardIdentity()
	createPublishedDashboardDataset(t, db, ctx)
	input := dashboardSaveRequest()
	input.Panels[0].ChartType = "table"
	input.Panels[0].Chart.TableColumns = []dashboardReq.TableColumnConfig{
		{Field: "missing_field", MinWidth: 120, MaxWidth: 360},
	}

	_, err := (DashboardService{}).Create(ctx, input)
	var validation *ValidationError
	require.ErrorAs(t, err, &validation)
	require.Contains(t, validation.Message, "不在查询结果中")
}

func TestDashboardRunLimitPerUser(t *testing.T) {
	oldConfig := dashboardPlugin.GetConfig()
	value := oldConfig
	value.MaxConcurrentRuns = 1
	dashboardPlugin.SetConfig(value)
	dashboardRunMu.Lock()
	dashboardActiveRuns = make(map[uint]int)
	dashboardRunMu.Unlock()
	t.Cleanup(func() {
		dashboardPlugin.SetConfig(oldConfig)
		dashboardRunMu.Lock()
		dashboardActiveRuns = make(map[uint]int)
		dashboardRunMu.Unlock()
	})

	ctx := dashboardIdentity()
	release, err := acquireDashboardRun(ctx)
	require.NoError(t, err)
	_, err = acquireDashboardRun(ctx)
	require.ErrorIs(t, err, ErrDashboardBusy)
	release()

	release, err = acquireDashboardRun(ctx)
	require.NoError(t, err)
	release()
}

func TestDashboardExecutionContextUsesConfiguredTimeout(t *testing.T) {
	oldConfig := dashboardPlugin.GetConfig()
	value := oldConfig
	value.DashboardTimeout = 2
	dashboardPlugin.SetConfig(value)
	t.Cleanup(func() { dashboardPlugin.SetConfig(oldConfig) })

	ctx, cancel := dashboardExecutionContext(context.Background())
	defer cancel()
	deadline, ok := ctx.Deadline()
	require.True(t, ok)
	require.WithinDuration(t, time.Now().Add(2*time.Second), deadline, 200*time.Millisecond)

	parent, parentCancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer parentCancel()
	child, childCancel := dashboardExecutionContext(parent)
	defer childCancel()
	childDeadline, ok := child.Deadline()
	require.True(t, ok)
	parentDeadline, _ := parent.Deadline()
	require.Equal(t, parentDeadline, childDeadline)
}
