package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/core/logger"
	"github.com/kumo-group/koauth/model/system"
	pgorm "github.com/kumo-group/koauth/pkg/gorm"
	"github.com/kumo-group/koauth/plugin/dashboard/model"
	dashboardPlugin "github.com/kumo-group/koauth/plugin/dashboard/plugin"
	datasetModel "github.com/kumo-group/koauth/plugin/dataset/model"
	datasetReq "github.com/kumo-group/koauth/plugin/dataset/model"
	datasetRes "github.com/kumo-group/koauth/plugin/dataset/model"
	datasetService "github.com/kumo-group/koauth/plugin/dataset/service"
	"github.com/kumo-group/koauth/utils/datascope"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

var dashboardCodePattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]{1,63}$`)
var variableNamePattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]{0,63}$`)
var queryAliasPattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]{0,127}$`)
var chartColorPattern = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)

const (
	dashboardGridColumns    = 24
	dashboardGridCellHeight = 72
	dashboardPanelMinWidth  = 4
	dashboardPanelMinHeight = 3
	dashboardPanelMaxHeight = 12
)

var supportedChartTypes = map[string]struct{}{
	"table": {}, "stat": {}, "line": {}, "area": {}, "bar": {},
	"pie": {}, "donut": {}, "scatter": {},
}

var supportedFilterOperators = map[string]struct{}{
	"eq": {}, "ne": {}, "gt": {}, "gte": {}, "lt": {}, "lte": {},
	"like": {}, "in": {}, "between": {}, "isnull": {}, "notnull": {},
}

var supportedAggregations = map[string]struct{}{
	"sum": {}, "count": {}, "countdistinct": {}, "avg": {}, "min": {}, "max": {},
}

const (
	maxPanelFields         = 100
	maxPanelFilters        = 50
	maxPanelSorts          = 10
	maxPanelDimensions     = 20
	maxPanelMeasures       = 20
	maxPanelParameters     = 50
	maxChartValueFields    = 20
	maxChartSeriesColors   = 64
	minTableColumnWidth    = 60
	maxTableColumnMinWidth = 800
	maxTableColumnWidth    = 1200
	maxVariableOptions     = 200
)

const dashboardAdminAuthorityID uint = 888

var (
	dashboardQueryMu       sync.Mutex
	dashboardActiveQueries int
	dashboardRunMu         sync.Mutex
	dashboardActiveRuns    = make(map[uint]int)
)

type DashboardService struct{}

func (s DashboardService) Create(ctx context.Context, input model.SaveDashboard) (model.Dashboard, error) {
	if global.KMA_DB == nil {
		return model.Dashboard{}, fmt.Errorf("数据库尚未初始化")
	}
	input.ID = 0
	input.Version = 1
	for index := range input.Panels {
		input.Panels[index].ID = 0
	}
	for index := range input.Variables {
		input.Variables[index].ID = 0
	}
	if err := normalizeAndValidateDashboard(&input); err != nil {
		return model.Dashboard{}, err
	}
	if err := s.validateContracts(ctx, &input); err != nil {
		return model.Dashboard{}, err
	}
	input.Grants = createGrants(ctx, input.Grants)
	if err := normalizeAndValidateGrants(&input.Grants); err != nil {
		return model.Dashboard{}, err
	}
	dashboard, panels, variables, grants, err := dashboardEntities(input)
	if err != nil {
		return model.Dashboard{}, err
	}
	err = global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := validateGrantAuthorities(tx, grants); err != nil {
			return err
		}
		if err := tx.Create(&dashboard).Error; err != nil {
			return err
		}
		if err := syncChildren(tx, dashboard.ID, panels, variables); err != nil {
			return err
		}
		return replaceGrants(tx, dashboard.ID, grants)
	})
	if err != nil {
		return model.Dashboard{}, err
	}
	return s.Get(ctx, dashboard.ID)
}

func (s DashboardService) Update(ctx context.Context, input model.SaveDashboard) (model.Dashboard, error) {
	if global.KMA_DB == nil {
		return model.Dashboard{}, fmt.Errorf("数据库尚未初始化")
	}
	if input.ID == 0 {
		return model.Dashboard{}, validationError("看板 ID 不合法")
	}
	permission, err := dashboardPermissionFor(ctx, global.KMA_DB, input.ID)
	if err != nil {
		return model.Dashboard{}, err
	}
	if !permission.CanEdit {
		return model.Dashboard{}, ErrDashboardForbidden
	}
	if input.Grants != nil && !permission.CanManage {
		return model.Dashboard{}, ErrDashboardForbidden
	}
	if err := normalizeAndValidateDashboard(&input); err != nil {
		return model.Dashboard{}, err
	}
	if err := s.validateContracts(ctx, &input); err != nil {
		return model.Dashboard{}, err
	}
	if input.Grants != nil {
		input.Grants = createGrants(ctx, input.Grants)
		if err := normalizeAndValidateGrants(&input.Grants); err != nil {
			return model.Dashboard{}, err
		}
	}
	dashboard, panels, variables, grants, err := dashboardEntities(input)
	if err != nil {
		return model.Dashboard{}, err
	}
	err = global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var current model.Dashboard
		if err := tx.First(&current, input.ID).Error; err != nil {
			return normalizeNotFound(err)
		}
		permission, permissionErr := dashboardPermissionFor(ctx, tx, current.ID)
		if permissionErr != nil {
			return permissionErr
		}
		if !permission.CanEdit || (input.Grants != nil && !permission.CanManage) {
			return ErrDashboardForbidden
		}
		if input.Version == 0 || input.Version != current.Version {
			return ErrDashboardConflict
		}
		if input.Code != current.Code {
			return validationError("看板 Code 创建后不可修改")
		}
		updates := map[string]any{
			"name": dashboard.Name, "code": dashboard.Code, "description": dashboard.Description,
			"status": dashboard.Status, "refresh_interval": dashboard.RefreshInterval,
			"layout_json": dashboard.LayoutJSON, "version": gorm.Expr("version + 1"),
		}
		updated := tx.Model(&model.Dashboard{}).Where("id = ? AND version = ?", current.ID, input.Version).Updates(updates)
		if updated.Error != nil {
			return updated.Error
		}
		if updated.RowsAffected != 1 {
			return ErrDashboardConflict
		}
		if err := syncChildren(tx, current.ID, panels, variables); err != nil {
			return err
		}
		if input.Grants != nil {
			if err := validateGrantAuthorities(tx, grants); err != nil {
				return err
			}
			return replaceGrants(tx, current.ID, grants)
		}
		return nil
	})
	if err != nil {
		return model.Dashboard{}, err
	}
	return s.Get(ctx, input.ID)
}

func (s DashboardService) Delete(ctx context.Context, id uint) error {
	if id == 0 {
		return validationError("看板 ID 不合法")
	}
	return global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var dashboard model.Dashboard
		if err := tx.First(&dashboard, id).Error; err != nil {
			return normalizeNotFound(err)
		}
		permission, err := dashboardPermissionFor(ctx, tx, id)
		if err != nil {
			return err
		}
		if !permission.CanManage {
			return ErrDashboardForbidden
		}
		if err := tx.Where("dashboard_id = ?", id).Delete(&model.DashboardPanel{}).Error; err != nil {
			return err
		}
		if err := tx.Where("dashboard_id = ?", id).Delete(&model.DashboardVariable{}).Error; err != nil {
			return err
		}
		if err := tx.Where("dashboard_id = ?", id).Delete(&model.DashboardGrant{}).Error; err != nil {
			return err
		}
		return tx.Delete(&dashboard).Error
	})
}

func (s DashboardService) Get(ctx context.Context, id uint) (dashboard model.Dashboard, err error) {
	if id == 0 {
		return dashboard, validationError("看板 ID 不合法")
	}
	permission, err := dashboardPermissionFor(ctx, global.KMA_DB, id)
	if err != nil {
		return dashboard, err
	}
	if !permission.CanView {
		return dashboard, ErrDashboardForbidden
	}
	db := global.KMA_DB.WithContext(ctx).
		Preload("Panels", func(db *gorm.DB) *gorm.DB { return db.Order("sort ASC, id ASC") }).
		Preload("Variables", func(db *gorm.DB) *gorm.DB { return db.Order("sort ASC, id ASC") })
	if permission.CanManage {
		db = db.Preload("Grants", func(db *gorm.DB) *gorm.DB { return db.Order("authority_id ASC") })
	}
	err = normalizeNotFound(db.First(&dashboard, id).Error)
	if err == nil {
		applyPermission(&dashboard, permission)
	}
	return dashboard, err
}

func (s DashboardService) List(ctx context.Context, input model.DashboardSearch) (list []model.Dashboard, total int64, err error) {
	input.NormalizePagination()
	limit, offset := input.LimitOffset()
	db := global.KMA_DB.WithContext(ctx).Model(&model.Dashboard{})
	identity, ok := datascope.FromContext(ctx)
	if !ok || identity == nil {
		return nil, 0, ErrDashboardForbidden
	}
	admin := identity.IsSystem || identity.AuthorityID == dashboardAdminAuthorityID
	if !admin {
		db = db.Joins("JOIN kma_dashboard_grants dashboard_grant ON dashboard_grant.dashboard_id = kma_dashboards.id AND dashboard_grant.deleted_at IS NULL").
			Where("dashboard_grant.authority_id = ? AND (dashboard_grant.can_view = ? OR dashboard_grant.can_edit = ? OR dashboard_grant.can_manage = ?)", identity.AuthorityID, true, true, true)
	}
	if name := strings.TrimSpace(input.Name); name != "" {
		db = db.Where("name LIKE ?", "%"+name+"%")
	}
	if code := strings.TrimSpace(input.Code); code != "" {
		db = db.Where("code LIKE ?", "%"+code+"%")
	}
	if input.Status != "" {
		db = db.Where("status = ?", input.Status)
	}
	if err = db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if limit > 0 {
		db = db.Limit(limit).Offset(offset)
	}
	err = db.Order("kma_dashboards.updated_at DESC, kma_dashboards.id DESC").Find(&list).Error
	if err != nil {
		return nil, 0, err
	}
	if admin {
		for index := range list {
			applyPermission(&list[index], dashboardPermission{CanView: true, CanEdit: true, CanManage: true})
		}
		return list, total, nil
	}
	ids := make([]uint, 0, len(list))
	for _, item := range list {
		ids = append(ids, item.ID)
	}
	var grants []model.DashboardGrant
	if len(ids) > 0 {
		err = global.KMA_DB.WithContext(ctx).Where("dashboard_id IN ? AND authority_id = ?", ids, identity.AuthorityID).Find(&grants).Error
		if err != nil {
			return nil, 0, err
		}
	}
	permissions := make(map[uint]dashboardPermission, len(grants))
	for _, grant := range grants {
		permissions[grant.DashboardID] = permissionFromGrant(grant)
	}
	for index := range list {
		applyPermission(&list[index], permissions[list[index].ID])
	}
	return list, total, err
}

func (s DashboardService) RunDashboard(ctx context.Context, input model.RunDashboard) (model.DashboardResult, error) {
	release, err := acquireDashboardRun(ctx)
	if err != nil {
		return model.DashboardResult{}, err
	}
	defer release()
	started := time.Now()
	dashboard, err := s.Get(ctx, input.DashboardID)
	if err != nil {
		return model.DashboardResult{}, err
	}
	if dashboard.Status != model.DashboardStatusEnabled {
		return model.DashboardResult{}, validationError("看板已停用")
	}
	limits := dashboardPlugin.GetConfig()
	enabled := make([]model.DashboardPanel, 0, len(dashboard.Panels))
	for _, panel := range dashboard.Panels {
		if panel.Status == model.PanelStatusEnabled {
			enabled = append(enabled, panel)
		}
	}
	if len(enabled) > limits.MaxPanels {
		return model.DashboardResult{}, ErrDashboardLimit
	}
	runCtx, cancel := context.WithTimeout(ctx, time.Duration(limits.DashboardTimeout)*time.Second)
	defer cancel()
	results := make([]model.PanelResult, len(enabled))
	workers := limits.MaxPanelConcurrency
	if workers > len(enabled) {
		workers = len(enabled)
	}
	jobs := make(chan int)
	var wait sync.WaitGroup
	for worker := 0; worker < workers; worker++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			for index := range jobs {
				panelResult, runErr := s.executePanelWithSlot(runCtx, enabled[index], dashboard.Variables, input.Variables)
				if runErr != nil {
					panelResult.Error = safePanelError(runErr)
				}
				results[index] = panelResult
			}
		}()
	}
	for index := range enabled {
		select {
		case jobs <- index:
		case <-runCtx.Done():
			for remaining := index; remaining < len(enabled); remaining++ {
				results[remaining] = model.PanelResult{PanelID: enabled[remaining].ID, ChartType: enabled[remaining].ChartType, Error: safePanelError(runCtx.Err())}
			}
			close(jobs)
			wait.Wait()
			logDashboardRun(ctx, dashboard.ID, results, time.Since(started), runCtx.Err())
			return model.DashboardResult{DashboardID: dashboard.ID, Results: results}, nil
		}
	}
	close(jobs)
	wait.Wait()
	logDashboardRun(ctx, dashboard.ID, results, time.Since(started), runCtx.Err())
	return model.DashboardResult{DashboardID: dashboard.ID, Results: results}, nil
}

func (s DashboardService) RunPanel(ctx context.Context, input model.RunPanel) (model.PanelResult, error) {
	release, err := acquireDashboardRun(ctx)
	if err != nil {
		return model.PanelResult{}, err
	}
	defer release()
	started := time.Now()
	var panel model.DashboardPanel
	err = global.KMA_DB.WithContext(ctx).First(&panel, input.PanelID).Error
	if err != nil {
		return model.PanelResult{}, normalizeNotFound(err)
	}
	var dashboard model.Dashboard
	if err = global.KMA_DB.WithContext(ctx).
		Preload("Variables", func(db *gorm.DB) *gorm.DB { return db.Order("sort ASC, id ASC") }).
		First(&dashboard, panel.DashboardID).Error; err != nil {
		return model.PanelResult{}, normalizeNotFound(err)
	}
	permission, err := dashboardPermissionFor(ctx, global.KMA_DB, dashboard.ID)
	if err != nil {
		return model.PanelResult{}, err
	}
	if !permission.CanView {
		return model.PanelResult{}, ErrDashboardForbidden
	}
	if dashboard.Status != model.DashboardStatusEnabled || panel.Status != model.PanelStatusEnabled {
		return model.PanelResult{}, validationError("看板或图表已停用")
	}
	runCtx, cancel := dashboardExecutionContext(ctx)
	defer cancel()
	result, executeErr := s.executePanelWithSlot(runCtx, panel, dashboard.Variables, input.Variables)
	logDashboardRun(ctx, dashboard.ID, []model.PanelResult{result}, time.Since(started), executeErr)
	return result, executeErr
}

func (s DashboardService) PreviewPanel(ctx context.Context, input model.PreviewPanel) (model.PanelResult, error) {
	release, err := acquireDashboardRun(ctx)
	if err != nil {
		return model.PanelResult{}, err
	}
	defer release()
	panel := input.Panel
	if err := normalizeAndValidatePanel(&panel); err != nil {
		return model.PanelResult{}, err
	}
	if err := s.validatePanelContract(ctx, &panel, nil); err != nil {
		return model.PanelResult{}, err
	}
	query := panel.Query
	query.DatasetCode = panel.DatasetCode
	query.Revision = panel.Revision
	var result datasetRes.DatasetResult
	runCtx, cancel := dashboardExecutionContext(ctx)
	defer cancel()
	err = withDashboardQuerySlot(runCtx, func() error {
		var executeErr error
		result, executeErr = datasetService.Service.Dataset.Execute(runCtx, query)
		return executeErr
	})
	truncatePanelResult(&result, dashboardPlugin.GetConfig().MaxPanelResultRows)
	return model.PanelResult{PanelID: panel.ID, ChartType: panel.ChartType, Chart: panel.Chart, Result: result}, err
}

func (s DashboardService) executePanelWithSlot(ctx context.Context, panel model.DashboardPanel, variables []model.DashboardVariable, values map[string]any) (model.PanelResult, error) {
	var result model.PanelResult
	err := withDashboardQuerySlot(ctx, func() error {
		var executeErr error
		result, executeErr = s.executePanel(ctx, panel, variables, values)
		return executeErr
	})
	truncatePanelResult(&result.Result, dashboardPlugin.GetConfig().MaxPanelResultRows)
	return result, err
}

func (s DashboardService) executePanel(ctx context.Context, panel model.DashboardPanel, variables []model.DashboardVariable, values map[string]any) (model.PanelResult, error) {
	var query datasetReq.ExecuteDataset
	var chart model.ChartConfig
	if err := json.Unmarshal(panel.QueryJSON, &query); err != nil {
		return model.PanelResult{PanelID: panel.ID, ChartType: panel.ChartType}, fmt.Errorf("图表查询配置无效: %w", err)
	}
	if len(panel.ChartJSON) > 0 {
		if err := json.Unmarshal(panel.ChartJSON, &chart); err != nil {
			return model.PanelResult{PanelID: panel.ID, ChartType: panel.ChartType}, fmt.Errorf("图表显示配置无效: %w", err)
		}
	}
	query.DatasetCode = panel.DatasetCode
	query.Revision = panel.Revision
	if query.Parameters == nil {
		query.Parameters = make(map[string]any)
	}
	for _, variable := range variables {
		if variable.DatasetCode != panel.DatasetCode {
			continue
		}
		value, supplied := values[variable.Name]
		if !supplied {
			value, supplied = jsonValue(variable.DefaultValueJSON)
		}
		if !supplied || emptyValue(value) {
			if variable.Required {
				return model.PanelResult{PanelID: panel.ID, ChartType: panel.ChartType, Chart: chart}, validationError(fmt.Sprintf("缺少必填搜索条件 %s", variable.Label))
			}
			continue
		}
		query.Parameters[variable.Parameter] = value
	}
	result, err := datasetService.Service.Dataset.Execute(ctx, query)
	return model.PanelResult{PanelID: panel.ID, ChartType: panel.ChartType, Chart: chart, Result: result}, err
}

type dashboardPermission struct {
	CanView   bool
	CanEdit   bool
	CanManage bool
}

func permissionFromGrant(grant model.DashboardGrant) dashboardPermission {
	permission := dashboardPermission{
		CanView: grant.CanView, CanEdit: grant.CanEdit, CanManage: grant.CanManage,
	}
	if permission.CanManage {
		permission.CanEdit = true
	}
	if permission.CanEdit {
		permission.CanView = true
	}
	return permission
}

func applyPermission(dashboard *model.Dashboard, permission dashboardPermission) {
	dashboard.CanView = permission.CanView
	dashboard.CanEdit = permission.CanEdit
	dashboard.CanManage = permission.CanManage
}

func dashboardPermissionFor(ctx context.Context, db *gorm.DB, dashboardID uint) (dashboardPermission, error) {
	identity, ok := datascope.FromContext(ctx)
	if !ok || identity == nil {
		return dashboardPermission{}, ErrDashboardForbidden
	}
	if identity.IsSystem || identity.AuthorityID == dashboardAdminAuthorityID {
		return dashboardPermission{CanView: true, CanEdit: true, CanManage: true}, nil
	}
	var grant model.DashboardGrant
	err := db.WithContext(ctx).
		Where("dashboard_id = ? AND authority_id = ?", dashboardID, identity.AuthorityID).
		First(&grant).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return dashboardPermission{}, ErrDashboardForbidden
	}
	if err != nil {
		return dashboardPermission{}, err
	}
	return permissionFromGrant(grant), nil
}

func createGrants(ctx context.Context, grants []model.GrantConfig) []model.GrantConfig {
	identity, ok := datascope.FromContext(ctx)
	if !ok || identity == nil || identity.IsSystem || identity.AuthorityID == 0 {
		return grants
	}
	for index := range grants {
		if grants[index].AuthorityID == identity.AuthorityID {
			grants[index].CanView = true
			grants[index].CanEdit = true
			grants[index].CanManage = true
			return grants
		}
	}
	return append(grants, model.GrantConfig{
		AuthorityID: identity.AuthorityID, CanView: true, CanEdit: true, CanManage: true,
	})
}

func normalizeAndValidateGrants(grants *[]model.GrantConfig) error {
	limits := dashboardPlugin.GetConfig()
	if len(*grants) > limits.MaxGrants {
		return fmt.Errorf("%w: 授权角色最多 %d 个", ErrDashboardLimit, limits.MaxGrants)
	}
	seen := make(map[uint]struct{}, len(*grants))
	normalized := make([]model.GrantConfig, 0, len(*grants))
	for _, grant := range *grants {
		if grant.AuthorityID == 0 {
			return validationError("看板授权角色 ID 不合法")
		}
		if _, exists := seen[grant.AuthorityID]; exists {
			return validationError(fmt.Sprintf("角色 %d 的看板授权重复", grant.AuthorityID))
		}
		seen[grant.AuthorityID] = struct{}{}
		if grant.CanManage {
			grant.CanEdit = true
		}
		if grant.CanEdit {
			grant.CanView = true
		}
		if !grant.CanView {
			continue
		}
		normalized = append(normalized, grant)
	}
	*grants = normalized
	return nil
}

func validateGrantAuthorities(tx *gorm.DB, grants []model.DashboardGrant) error {
	if len(grants) == 0 {
		return nil
	}
	authorityIDs := make([]uint, 0, len(grants))
	for _, grant := range grants {
		authorityIDs = append(authorityIDs, grant.AuthorityID)
	}
	var count int64
	if err := tx.Model(&system.SysAuthority{}).Where("authority_id IN ?", authorityIDs).Count(&count).Error; err != nil {
		return err
	}
	if count != int64(len(authorityIDs)) {
		return validationError("看板授权包含不存在或已删除的角色")
	}
	return nil
}

func normalizeNotFound(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrDashboardNotFound
	}
	return err
}

func withDashboardQuerySlot(ctx context.Context, execute func() error) error {
	for {
		dashboardQueryMu.Lock()
		if dashboardActiveQueries < dashboardPlugin.GetConfig().MaxConcurrentQueries {
			dashboardActiveQueries++
			dashboardQueryMu.Unlock()
			defer func() {
				dashboardQueryMu.Lock()
				dashboardActiveQueries--
				dashboardQueryMu.Unlock()
			}()
			return execute()
		}
		dashboardQueryMu.Unlock()
		timer := time.NewTimer(10 * time.Millisecond)
		select {
		case <-ctx.Done():
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			return ctx.Err()
		case <-timer.C:
		}
	}
}

func dashboardExecutionContext(ctx context.Context) (context.Context, context.CancelFunc) {
	timeout := time.Duration(dashboardPlugin.GetConfig().DashboardTimeout) * time.Second
	return context.WithTimeout(ctx, timeout)
}

func acquireDashboardRun(ctx context.Context) (func(), error) {
	identity, ok := datascope.FromContext(ctx)
	if !ok || identity == nil {
		return nil, ErrDashboardForbidden
	}
	if identity.IsSystem {
		return func() {}, nil
	}
	key := identity.UserID
	if key == 0 {
		key = identity.AuthorityID
	}
	limit := dashboardPlugin.GetConfig().MaxConcurrentRuns
	dashboardRunMu.Lock()
	if dashboardActiveRuns[key] >= limit {
		dashboardRunMu.Unlock()
		return nil, ErrDashboardBusy
	}
	dashboardActiveRuns[key]++
	dashboardRunMu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			dashboardRunMu.Lock()
			dashboardActiveRuns[key]--
			if dashboardActiveRuns[key] <= 0 {
				delete(dashboardActiveRuns, key)
			}
			dashboardRunMu.Unlock()
		})
	}, nil
}

func logDashboardRun(ctx context.Context, dashboardID uint, results []model.PanelResult, duration time.Duration, runErr error) {
	failed := 0
	rows := 0
	cacheHits := 0
	for _, result := range results {
		rows += len(result.Result.Rows)
		if result.Error != "" {
			failed++
		}
		if hit, _ := result.Result.Metadata["cacheHit"].(bool); hit {
			cacheHits++
		}
	}
	identity, _ := datascope.FromContext(ctx)
	entry := logger.WithCtx(ctx).Mod("dashboard").
		Field("dashboard_id", dashboardID).
		Field("panel_count", len(results)).
		Field("failed_panels", failed).
		Field("rows", rows).
		Field("cache_hits", cacheHits).
		Field("duration_ms", duration.Milliseconds())
	if identity != nil {
		entry = entry.Field("user_id", identity.UserID).Field("authority_id", identity.AuthorityID)
	}
	if runErr != nil {
		entry.Err(runErr).Error("看板执行完成")
		return
	}
	entry.Info("看板执行完成")
}

func truncatePanelResult(result *datasetRes.DatasetResult, maxRows int) {
	if maxRows <= 0 || len(result.Rows) <= maxRows {
		return
	}
	result.Rows = result.Rows[:maxRows]
	result.PageSize = len(result.Rows)
	result.Truncated = true
	if result.Metadata == nil {
		result.Metadata = make(map[string]any)
	}
	result.Metadata["dashboardRowLimit"] = maxRows
}

func safePanelError(err error) string {
	switch {
	case err == nil:
		return ""
	case errors.Is(err, context.DeadlineExceeded):
		return "图表查询超时"
	case errors.Is(err, context.Canceled):
		return "图表查询已取消"
	case errors.Is(err, datasetService.ErrDatasetForbidden):
		return "无数据集执行权限"
	case errors.Is(err, datasetService.ErrDatasetNotFound):
		return "数据集不存在"
	case errors.Is(err, datasetService.ErrDatasetDisabled):
		return "数据集已停用"
	case errors.Is(err, datasetService.ErrDatasetNotPublished):
		return "数据集版本不可用"
	}
	var validation *ValidationError
	if errors.As(err, &validation) {
		return validation.Message
	}
	return "图表查询失败"
}

func (s DashboardService) validateContracts(ctx context.Context, input *model.SaveDashboard) error {
	panelDescriptions := make([]datasetRes.DatasetDescription, len(input.Panels))
	descriptionsByCode := make(map[string][]datasetRes.DatasetDescription, len(input.Panels))
	for index := range input.Panels {
		panel := &input.Panels[index]
		description, err := s.describePanelDataset(ctx, panel)
		if err != nil {
			return validationError(fmt.Sprintf("第 %d 个图表的数据集不可用", index+1))
		}
		if err = validatePanelDescription(panel, description); err != nil {
			return fmt.Errorf("第 %d 个图表: %w", index+1, err)
		}
		panel.Revision = description.Revision
		panel.Query.Revision = description.Revision
		panelDescriptions[index] = description
		descriptionsByCode[panel.DatasetCode] = appendDescriptionOnce(descriptionsByCode[panel.DatasetCode], description)
	}
	for index := range input.Variables {
		variable := &input.Variables[index]
		descriptions, exists := descriptionsByCode[variable.DatasetCode]
		if !exists {
			return validationError(fmt.Sprintf("搜索条件 %s 未关联任何图表数据集", variable.Label))
		}
		for _, description := range descriptions {
			parameter, parameterExists := parameterByName(description.Parameters, variable.Parameter)
			if !parameterExists {
				return validationError(fmt.Sprintf("搜索条件 %s 绑定的参数在数据集版本 %d 中不存在", variable.Label, description.Revision))
			}
			if variable.Type != parameter.Type {
				return validationError(fmt.Sprintf("搜索条件 %s 的类型与数据集版本 %d 不一致", variable.Label, description.Revision))
			}
			if parameter.Required {
				variable.Required = true
			}
		}
	}
	bindings := make(map[string]struct{}, len(input.Variables))
	for _, variable := range input.Variables {
		bindings[variable.DatasetCode+"\x00"+variable.Parameter] = struct{}{}
	}
	for index, panel := range input.Panels {
		description := panelDescriptions[index]
		for _, parameter := range description.Parameters {
			if !parameter.Required {
				continue
			}
			if value, exists := panel.Query.Parameters[parameter.Name]; exists && !emptyValue(value) {
				continue
			}
			if _, exists := bindings[panel.DatasetCode+"\x00"+parameter.Name]; !exists {
				return validationError(fmt.Sprintf("第 %d 个图表缺少必填参数 %s 的固定值或搜索条件", index+1, parameter.Label))
			}
		}
	}
	return nil
}

func appendDescriptionOnce(descriptions []datasetRes.DatasetDescription, candidate datasetRes.DatasetDescription) []datasetRes.DatasetDescription {
	for _, description := range descriptions {
		if description.Revision == candidate.Revision {
			return descriptions
		}
	}
	return append(descriptions, candidate)
}

func (s DashboardService) validatePanelContract(ctx context.Context, panel *model.PanelConfig, description *datasetRes.DatasetDescription) error {
	if description == nil {
		loaded, err := s.describePanelDataset(ctx, panel)
		if err != nil {
			return err
		}
		description = &loaded
	}
	if err := validatePanelDescription(panel, *description); err != nil {
		return err
	}
	panel.Revision = description.Revision
	panel.Query.Revision = description.Revision
	return nil
}

func (s DashboardService) describePanelDataset(ctx context.Context, panel *model.PanelConfig) (datasetRes.DatasetDescription, error) {
	description, err := datasetService.Service.Dataset.Describe(ctx, panel.DatasetCode, panel.Revision)
	if err != nil {
		return datasetRes.DatasetDescription{}, err
	}
	return description, nil
}

func validatePanelDescription(panel *model.PanelConfig, description datasetRes.DatasetDescription) error {
	if panel.Query.Mode == datasetModel.QueryModeAggregate && !description.Capabilities.Aggregate {
		return validationError("当前数据集不支持聚合查询")
	}
	columns := make(map[string]datasetRes.Column, len(description.Columns))
	for _, column := range description.Columns {
		columns[column.Name] = column
	}
	parameters := make(map[string]struct{}, len(description.Parameters))
	for _, parameter := range description.Parameters {
		parameters[parameter.Name] = struct{}{}
	}
	for name := range panel.Query.Parameters {
		if _, exists := parameters[name]; !exists {
			return validationError(fmt.Sprintf("数据集参数 %s 不存在", name))
		}
	}
	for _, name := range panel.Query.Fields {
		if _, exists := columns[name]; !exists {
			return validationError(fmt.Sprintf("字段 %s 不存在", name))
		}
	}
	for _, name := range panel.Query.Dimensions {
		column, exists := columns[name]
		if !exists || (column.Role != "dimension" && column.Role != "time") {
			return validationError(fmt.Sprintf("维度 %s 不存在或不可用", name))
		}
	}
	output := make(map[string]struct{})
	if panel.Query.Mode == datasetModel.QueryModeAggregate {
		for _, name := range panel.Query.Dimensions {
			output[name] = struct{}{}
		}
		aliases := make(map[string]struct{}, len(panel.Query.Measures))
		for index := range panel.Query.Measures {
			measure := &panel.Query.Measures[index]
			measure.Alias = strings.TrimSpace(measure.Alias)
			measure.Label = strings.TrimSpace(measure.Label)
			column, exists := columns[measure.Field]
			if !exists || !column.Aggregatable {
				return validationError(fmt.Sprintf("指标 %s 不存在或不可聚合", measure.Field))
			}
			aggregation := strings.ToLower(strings.TrimSpace(measure.Aggregation))
			if aggregation == "" {
				aggregation = strings.ToLower(column.DefaultAggregation)
			}
			if _, exists = supportedAggregations[aggregation]; !exists {
				return validationError(fmt.Sprintf("聚合函数 %s 不受支持", measure.Aggregation))
			}
			if !queryAliasPattern.MatchString(measure.Alias) {
				return validationError("聚合指标别名不合法")
			}
			if utf8.RuneCountInString(measure.Label) > 128 {
				return validationError("聚合指标显示名称不能超过 128 个字符")
			}
			if _, exists = aliases[measure.Alias]; exists {
				return validationError(fmt.Sprintf("聚合指标别名 %s 重复", measure.Alias))
			}
			aliases[measure.Alias] = struct{}{}
			output[measure.Alias] = struct{}{}
		}
	} else if len(panel.Query.Fields) > 0 {
		for _, name := range panel.Query.Fields {
			output[name] = struct{}{}
		}
	} else {
		for name := range columns {
			output[name] = struct{}{}
		}
	}
	for _, filter := range panel.Query.Filters {
		if _, exists := supportedFilterOperators[strings.ToLower(filter.Operator)]; !exists {
			return validationError(fmt.Sprintf("过滤操作符 %s 不受支持", filter.Operator))
		}
		column, exists := columns[filter.Field]
		if !exists || !column.Filterable {
			return validationError(fmt.Sprintf("过滤字段 %s 不存在或不可过滤", filter.Field))
		}
	}
	for _, sortItem := range panel.Query.Sort {
		direction := strings.ToLower(sortItem.Direction)
		if direction != "" && direction != "asc" && direction != "desc" {
			return validationError(fmt.Sprintf("排序方向 %s 不合法", sortItem.Direction))
		}
		if panel.Query.Mode == datasetModel.QueryModeAggregate {
			if _, exists := output[sortItem.Field]; !exists {
				return validationError(fmt.Sprintf("排序字段 %s 不在聚合结果中", sortItem.Field))
			}
		} else if column, exists := columns[sortItem.Field]; !exists || !column.Sortable {
			return validationError(fmt.Sprintf("排序字段 %s 不存在或不可排序", sortItem.Field))
		}
	}
	if panel.ChartType == "table" {
		for _, column := range panel.Chart.TableColumns {
			if _, exists := output[column.Field]; !exists {
				return validationError(fmt.Sprintf("表格列 %s 不在查询结果中", column.Field))
			}
		}
	}
	if panel.ChartType != "table" {
		if panel.ChartType != "stat" {
			if _, exists := output[panel.Chart.CategoryField]; !exists {
				return validationError(fmt.Sprintf("图表分类字段 %s 不在查询结果中", panel.Chart.CategoryField))
			}
		}
		if len(panel.Chart.ValueFields) == 0 {
			return validationError("图表至少需要一个数值字段")
		}
		for _, field := range panel.Chart.ValueFields {
			if _, exists := output[field]; !exists {
				return validationError(fmt.Sprintf("图表数值字段 %s 不在查询结果中", field))
			}
		}
		if panel.Chart.SeriesField != "" {
			if _, exists := output[panel.Chart.SeriesField]; !exists {
				return validationError(fmt.Sprintf("图表系列字段 %s 不在查询结果中", panel.Chart.SeriesField))
			}
		}
	}
	return nil
}

func parameterByName(parameters []datasetRes.Parameter, name string) (datasetRes.Parameter, bool) {
	for _, parameter := range parameters {
		if parameter.Name == name {
			return parameter, true
		}
	}
	return datasetRes.Parameter{}, false
}

func syncChildren(tx *gorm.DB, dashboardID uint, panels []model.DashboardPanel, variables []model.DashboardVariable) error {
	if err := syncPanels(tx, dashboardID, panels); err != nil {
		return err
	}
	return syncVariables(tx, dashboardID, variables)
}

func syncPanels(tx *gorm.DB, dashboardID uint, panels []model.DashboardPanel) error {
	var existing []model.DashboardPanel
	if err := tx.Where("dashboard_id = ?", dashboardID).Find(&existing).Error; err != nil {
		return err
	}
	existingIDs := make(map[uint]struct{}, len(existing))
	for _, panel := range existing {
		existingIDs[panel.ID] = struct{}{}
	}
	keptIDs := make([]uint, 0, len(panels))
	for index := range panels {
		panel := &panels[index]
		panel.DashboardID = dashboardID
		if panel.ID == 0 {
			if err := tx.Create(panel).Error; err != nil {
				return err
			}
			keptIDs = append(keptIDs, panel.ID)
			continue
		}
		if _, exists := existingIDs[panel.ID]; !exists {
			return validationError(fmt.Sprintf("图表 ID %d 不属于当前看板", panel.ID))
		}
		result := tx.Model(&model.DashboardPanel{}).
			Where("id = ? AND dashboard_id = ?", panel.ID, dashboardID).
			Select("title", "description", "chart_type", "dataset_code", "revision", "query_json", "chart_json", "layout_json", "sort", "status").
			Updates(panel)
		if result.Error != nil {
			return result.Error
		}
		keptIDs = append(keptIDs, panel.ID)
	}
	remove := tx.Where("dashboard_id = ?", dashboardID)
	if len(keptIDs) > 0 {
		remove = remove.Where("id NOT IN ?", keptIDs)
	}
	return remove.Delete(&model.DashboardPanel{}).Error
}

func syncVariables(tx *gorm.DB, dashboardID uint, variables []model.DashboardVariable) error {
	var existing []model.DashboardVariable
	if err := tx.Where("dashboard_id = ?", dashboardID).Find(&existing).Error; err != nil {
		return err
	}
	existingIDs := make(map[uint]struct{}, len(existing))
	for _, variable := range existing {
		existingIDs[variable.ID] = struct{}{}
	}
	keptIDs := make([]uint, 0, len(variables))
	for index := range variables {
		variable := &variables[index]
		variable.DashboardID = dashboardID
		if variable.ID == 0 {
			if err := tx.Create(variable).Error; err != nil {
				return err
			}
			keptIDs = append(keptIDs, variable.ID)
			continue
		}
		if _, exists := existingIDs[variable.ID]; !exists {
			return validationError(fmt.Sprintf("搜索条件 ID %d 不属于当前看板", variable.ID))
		}
		result := tx.Model(&model.DashboardVariable{}).
			Where("id = ? AND dashboard_id = ?", variable.ID, dashboardID).
			Select("name", "label", "type", "dataset_code", "parameter", "default_value_json", "options_json", "required", "sort").
			Updates(variable)
		if result.Error != nil {
			return result.Error
		}
		keptIDs = append(keptIDs, variable.ID)
	}
	remove := tx.Where("dashboard_id = ?", dashboardID)
	if len(keptIDs) > 0 {
		remove = remove.Where("id NOT IN ?", keptIDs)
	}
	return remove.Delete(&model.DashboardVariable{}).Error
}

func replaceGrants(tx *gorm.DB, dashboardID uint, grants []model.DashboardGrant) error {
	if err := tx.Unscoped().Where("dashboard_id = ?", dashboardID).Delete(&model.DashboardGrant{}).Error; err != nil {
		return err
	}
	for index := range grants {
		grants[index].ID = 0
		grants[index].DashboardID = dashboardID
	}
	if len(grants) == 0 {
		return nil
	}
	return tx.Create(&grants).Error
}

func dashboardEntities(input model.SaveDashboard) (model.Dashboard, []model.DashboardPanel, []model.DashboardVariable, []model.DashboardGrant, error) {
	layout, err := jsonBytes(input.Layout)
	if err != nil {
		return model.Dashboard{}, nil, nil, nil, err
	}
	dashboard := model.Dashboard{
		Name: input.Name, Code: input.Code, Description: input.Description, Status: input.Status,
		RefreshInterval: input.RefreshInterval, Version: input.Version, LayoutJSON: layout,
	}
	panels := make([]model.DashboardPanel, 0, len(input.Panels))
	for _, item := range input.Panels {
		query, marshalErr := jsonBytes(item.Query)
		if marshalErr != nil {
			return model.Dashboard{}, nil, nil, nil, marshalErr
		}
		chart, marshalErr := jsonBytes(item.Chart)
		if marshalErr != nil {
			return model.Dashboard{}, nil, nil, nil, marshalErr
		}
		panelLayout, marshalErr := jsonBytes(item.Layout)
		if marshalErr != nil {
			return model.Dashboard{}, nil, nil, nil, marshalErr
		}
		panels = append(panels, model.DashboardPanel{
			KMA_MODEL: pgorm.KMA_MODEL{ID: item.ID},
			Title:     item.Title, Description: item.Description, ChartType: item.ChartType,
			DatasetCode: item.DatasetCode, Revision: item.Revision, QueryJSON: query,
			ChartJSON: chart, LayoutJSON: panelLayout, Sort: item.Sort, Status: item.Status,
		})
	}
	variables := make([]model.DashboardVariable, 0, len(input.Variables))
	for _, item := range input.Variables {
		defaultValue, marshalErr := jsonBytes(item.DefaultValue)
		if marshalErr != nil {
			return model.Dashboard{}, nil, nil, nil, marshalErr
		}
		options, marshalErr := jsonBytes(item.Options)
		if marshalErr != nil {
			return model.Dashboard{}, nil, nil, nil, marshalErr
		}
		variables = append(variables, model.DashboardVariable{
			KMA_MODEL: pgorm.KMA_MODEL{ID: item.ID},
			Name:      item.Name, Label: item.Label, Type: item.Type, DatasetCode: item.DatasetCode,
			Parameter: item.Parameter, DefaultValueJSON: defaultValue, OptionsJSON: options,
			Required: item.Required, Sort: item.Sort,
		})
	}
	grants := make([]model.DashboardGrant, 0, len(input.Grants))
	for _, item := range input.Grants {
		grants = append(grants, model.DashboardGrant{
			AuthorityID: item.AuthorityID, CanView: item.CanView, CanEdit: item.CanEdit, CanManage: item.CanManage,
		})
	}
	return dashboard, panels, variables, grants, nil
}

func normalizeAndValidateDashboard(input *model.SaveDashboard) error {
	limits := dashboardPlugin.GetConfig()
	input.Name = strings.TrimSpace(input.Name)
	input.Code = strings.TrimSpace(input.Code)
	input.Description = strings.TrimSpace(input.Description)
	if input.Name == "" {
		return validationError("看板名称不能为空")
	}
	if utf8.RuneCountInString(input.Name) > 128 {
		return validationError("看板名称不能超过 128 个字符")
	}
	if utf8.RuneCountInString(input.Description) > 1024 {
		return validationError("看板描述不能超过 1024 个字符")
	}
	if !dashboardCodePattern.MatchString(input.Code) {
		return validationError("看板 Code 必须以字母开头，只能包含字母、数字、下划线和连字符")
	}
	if input.Status == "" {
		input.Status = model.DashboardStatusEnabled
	}
	if input.Status != model.DashboardStatusEnabled && input.Status != model.DashboardStatusDisabled {
		return validationError(fmt.Sprintf("不支持的看板状态 %s", input.Status))
	}
	if input.RefreshInterval < 0 || input.RefreshInterval > 3600 || (input.RefreshInterval > 0 && input.RefreshInterval < limits.MinRefreshInterval) {
		return validationError(fmt.Sprintf("自动刷新间隔必须为 0 或 %d 到 3600 秒", limits.MinRefreshInterval))
	}
	if len(input.Panels) > limits.MaxPanels {
		return fmt.Errorf("%w: 图表最多 %d 个", ErrDashboardLimit, limits.MaxPanels)
	}
	if len(input.Variables) > limits.MaxVariables {
		return fmt.Errorf("%w: 搜索条件最多 %d 个", ErrDashboardLimit, limits.MaxVariables)
	}
	if input.Layout.Columns != dashboardGridColumns {
		input.Layout.Columns = dashboardGridColumns
	}
	variableNames := make(map[string]struct{}, len(input.Variables))
	variableBindings := make(map[string]struct{}, len(input.Variables))
	for index := range input.Variables {
		item := &input.Variables[index]
		item.Name = strings.TrimSpace(item.Name)
		item.Label = strings.TrimSpace(item.Label)
		item.DatasetCode = strings.TrimSpace(item.DatasetCode)
		item.Parameter = strings.TrimSpace(item.Parameter)
		if item.Name == "" || item.Label == "" || item.DatasetCode == "" || item.Parameter == "" || item.Type == "" {
			return validationError("搜索条件的名称、标签、类型、数据集和参数不能为空")
		}
		if !variableNamePattern.MatchString(item.Name) {
			return validationError(fmt.Sprintf("搜索条件名称 %s 不合法", item.Name))
		}
		if utf8.RuneCountInString(item.Label) > 128 {
			return validationError(fmt.Sprintf("搜索条件 %s 的标签不能超过 128 个字符", item.Name))
		}
		if len(item.Options) > maxVariableOptions {
			return validationError(fmt.Sprintf("搜索条件 %s 的选项不能超过 %d 个", item.Name, maxVariableOptions))
		}
		if _, exists := variableNames[item.Name]; exists {
			return validationError(fmt.Sprintf("搜索条件名称 %s 重复", item.Name))
		}
		binding := item.DatasetCode + "\x00" + item.Parameter
		if _, exists := variableBindings[binding]; exists {
			return validationError(fmt.Sprintf("数据集参数 %s.%s 不能重复绑定", item.DatasetCode, item.Parameter))
		}
		variableNames[item.Name] = struct{}{}
		variableBindings[binding] = struct{}{}
		item.Sort = index
	}
	for index := range input.Panels {
		if err := normalizeAndValidatePanel(&input.Panels[index]); err != nil {
			return fmt.Errorf("第 %d 个图表: %w", index+1, err)
		}
		input.Panels[index].Sort = index
	}
	return nil
}

func normalizeAndValidatePanel(panel *model.PanelConfig) error {
	panel.Title = strings.TrimSpace(panel.Title)
	panel.DatasetCode = strings.TrimSpace(panel.DatasetCode)
	panel.ChartType = strings.ToLower(strings.TrimSpace(panel.ChartType))
	if panel.Title == "" || panel.DatasetCode == "" {
		return validationError("标题和数据集不能为空")
	}
	if utf8.RuneCountInString(panel.Title) > 128 || utf8.RuneCountInString(panel.Description) > 512 {
		return validationError("图表标题或描述超过长度限制")
	}
	if _, exists := supportedChartTypes[panel.ChartType]; !exists {
		return validationError(fmt.Sprintf("不支持的图表类型 %s", panel.ChartType))
	}
	if panel.Status == "" {
		panel.Status = model.PanelStatusEnabled
	}
	if panel.Status != model.PanelStatusEnabled && panel.Status != model.PanelStatusDisabled {
		return validationError(fmt.Sprintf("不支持的图表状态 %s", panel.Status))
	}
	normalizePanelLayout(&panel.Layout)
	if panel.Query.Mode == "" {
		if len(panel.Query.Measures) > 0 {
			panel.Query.Mode = "aggregate"
		} else {
			panel.Query.Mode = "detail"
		}
	}
	if panel.Query.Mode != "detail" && panel.Query.Mode != "aggregate" {
		return validationError(fmt.Sprintf("不支持的查询模式 %s", panel.Query.Mode))
	}
	if len(panel.Query.Fields) > maxPanelFields || len(panel.Query.Filters) > maxPanelFilters ||
		len(panel.Query.Sort) > maxPanelSorts || len(panel.Query.Dimensions) > maxPanelDimensions ||
		len(panel.Query.Measures) > maxPanelMeasures || len(panel.Query.Parameters) > maxPanelParameters ||
		len(panel.Chart.ValueFields) > maxChartValueFields {
		return validationError("图表查询配置超过系统数量限制")
	}
	seriesColors, err := normalizeChartSeriesColors(panel.Chart.SeriesColors)
	if err != nil {
		return err
	}
	panel.Chart.SeriesColors = seriesColors
	if err := normalizeTableColumnConfigs(&panel.Chart); err != nil {
		return err
	}
	if panel.Query.Page <= 0 {
		panel.Query.Page = 1
	}
	if panel.Query.PageSize <= 0 {
		panel.Query.PageSize = 100
	}
	if maximum := dashboardPlugin.GetConfig().MaxPanelResultRows; panel.Query.PageSize > maximum {
		panel.Query.PageSize = maximum
	}
	panel.Query.DatasetCode = panel.DatasetCode
	panel.Query.Revision = panel.Revision
	return nil
}

func normalizeTableColumnConfigs(chart *model.ChartConfig) error {
	if chart.TableHorizontalScroll == nil {
		enabled := true
		chart.TableHorizontalScroll = &enabled
	}
	if len(chart.TableColumns) > maxPanelFields {
		return validationError(fmt.Sprintf("表格列最多配置 %d 个", maxPanelFields))
	}
	fields := make(map[string]struct{}, len(chart.TableColumns))
	for index := range chart.TableColumns {
		column := &chart.TableColumns[index]
		column.Field = strings.TrimSpace(column.Field)
		column.Fixed = strings.ToLower(strings.TrimSpace(column.Fixed))
		if column.Field == "" || utf8.RuneCountInString(column.Field) > 128 {
			return validationError("表格列字段不能为空且不能超过 128 个字符")
		}
		if _, exists := fields[column.Field]; exists {
			return validationError(fmt.Sprintf("表格列字段 %s 重复", column.Field))
		}
		fields[column.Field] = struct{}{}
		if column.Fixed != "" && column.Fixed != "left" && column.Fixed != "right" {
			return validationError(fmt.Sprintf("表格列 %s 的固定位置只能是左侧或右侧", column.Field))
		}
		if column.MinWidth == 0 {
			column.MinWidth = 120
		}
		if column.MaxWidth == 0 {
			column.MaxWidth = 360
		}
		if column.MinWidth < minTableColumnWidth || column.MinWidth > maxTableColumnMinWidth {
			return validationError(fmt.Sprintf("表格列 %s 的最小宽度必须在 %d 到 %d 之间", column.Field, minTableColumnWidth, maxTableColumnMinWidth))
		}
		if column.MaxWidth < minTableColumnWidth || column.MaxWidth > maxTableColumnWidth {
			return validationError(fmt.Sprintf("表格列 %s 的最大宽度必须在 %d 到 %d 之间", column.Field, minTableColumnWidth, maxTableColumnWidth))
		}
		if column.MaxWidth < column.MinWidth {
			return validationError(fmt.Sprintf("表格列 %s 的最大宽度不能小于最小宽度", column.Field))
		}
	}
	return nil
}

func normalizeChartSeriesColors(colors map[string]string) (map[string]string, error) {
	if len(colors) > maxChartSeriesColors {
		return nil, validationError(fmt.Sprintf("系列颜色最多配置 %d 个", maxChartSeriesColors))
	}
	if colors == nil {
		return nil, nil
	}
	normalized := make(map[string]string, len(colors))
	for key, value := range colors {
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if key == "" || utf8.RuneCountInString(key) > 128 {
			return nil, validationError("系列颜色键不能为空且不能超过 128 个字符")
		}
		if !chartColorPattern.MatchString(value) {
			return nil, validationError(fmt.Sprintf("系列 %s 的颜色必须使用 #RRGGBB 格式", key))
		}
		if _, exists := normalized[key]; exists {
			return nil, validationError(fmt.Sprintf("系列颜色键 %s 重复", key))
		}
		normalized[key] = value
	}
	return normalized, nil
}

func normalizePanelLayout(layout *model.PanelLayout) {
	if layout.W <= 0 {
		layout.W = layout.Span
	}
	if layout.W <= 0 {
		layout.W = 12
	}
	if layout.W < dashboardPanelMinWidth {
		layout.W = dashboardPanelMinWidth
	}
	if layout.W > dashboardGridColumns {
		layout.W = dashboardGridColumns
	}

	if layout.H <= 0 && layout.Height > 0 {
		layout.H = (layout.Height + dashboardGridCellHeight - 1) / dashboardGridCellHeight
	}
	if layout.H <= 0 {
		layout.H = 5
	}
	if layout.H < dashboardPanelMinHeight {
		layout.H = dashboardPanelMinHeight
	}
	if layout.H > dashboardPanelMaxHeight {
		layout.H = dashboardPanelMaxHeight
	}

	if layout.X < 0 {
		layout.X = 0
	}
	if layout.X+layout.W > dashboardGridColumns {
		layout.X = dashboardGridColumns - layout.W
	}
	if layout.Y < 0 {
		layout.Y = 0
	}

	layout.Span = layout.W
	layout.Height = layout.H * dashboardGridCellHeight
}

func jsonBytes(value any) (datatypes.JSON, error) {
	payload, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("配置序列化失败: %w", err)
	}
	return datatypes.JSON(payload), nil
}

func jsonValue(payload datatypes.JSON) (any, bool) {
	if len(payload) == 0 || string(payload) == "null" {
		return nil, false
	}
	var value any
	if err := json.Unmarshal(payload, &value); err != nil {
		return nil, false
	}
	return value, true
}

func emptyValue(value any) bool {
	if value == nil {
		return true
	}
	switch typed := value.(type) {
	case string:
		return strings.TrimSpace(typed) == ""
	case []any:
		return len(typed) == 0
	case []string:
		return len(typed) == 0
	default:
		return false
	}
}
