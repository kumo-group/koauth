package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/kumo-group/koauth/internal/testutil"
	"github.com/kumo-group/koauth/plugin/dataset/model"
	datasetReq "github.com/kumo-group/koauth/plugin/dataset/model/request"
	"github.com/kumo-group/koauth/utils/datascope"
	"gorm.io/gorm"
)

type datasetTestOrder struct {
	ID         uint `gorm:"primarykey"`
	GroupID    uint
	Department string
	Amount     float64
	Status     int
	CreatedBy  uint `gorm:"column:created_by"`
	DeptID     uint `gorm:"column:dept_id"`
}

func (datasetTestOrder) TableName() string { return "dataset_test_orders" }

type datasetTestGroup struct {
	ID        uint `gorm:"primarykey"`
	Name      string
	CreatedBy uint `gorm:"column:created_by"`
	DeptID    uint `gorm:"column:dept_id"`
}

func (datasetTestGroup) TableName() string { return "dataset_test_groups" }

func newDatasetServiceTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	models := append(model.AllModels(), &datasetTestOrder{}, &datasetTestGroup{})
	return testutil.NewMemoryDB(t, append(models, testutil.WithDataScopeCallbacks())...)
}

func datasetIdentity(userID uint, scope int) context.Context {
	return datascope.WithIdentity(context.Background(), &datascope.Identity{
		UserID:      userID,
		AuthorityID: 888,
		DeptID:      10,
		DeptIDs:     []uint{10},
		Scope:       scope,
	})
}

func tableDatasetRequest(code string) datasetReq.SaveDataset {
	return datasetReq.SaveDataset{
		Name: "订单数据",
		Code: code,
		Type: model.DatasetTypeTable,
		Source: datasetReq.SourceConfig{
			TableName: "dataset_test_orders",
			MaxRows:   100,
			Timeout:   5,
		},
		Fields: []datasetReq.FieldConfig{
			{Name: "id", Label: "ID", Type: "integer", Role: "dimension", Visible: true, Filterable: true, Sortable: true},
			{Name: "department", Label: "部门", Type: "string", Role: "dimension", Visible: true, Filterable: true, Sortable: true},
			{Name: "amount", Label: "金额", Type: "number", Role: "measure", Visible: true, Filterable: true, Sortable: true, Aggregatable: true},
			{Name: "status", Label: "状态", Type: "integer", Role: "dimension", Visible: true, Filterable: true, Sortable: true},
			{Name: "created_by", Label: "创建人", Type: "integer", Role: "dimension", Visible: false, Filterable: false, Sortable: false},
			{Name: "dept_id", Label: "部门ID", Type: "integer", Role: "dimension", Visible: false, Filterable: false, Sortable: false},
		},
		Grants: []datasetReq.GrantConfig{{AuthorityID: 888, CanDescribe: true, CanExecute: true}},
	}
}

func TestDatasetLifecycleAndTableExecution(t *testing.T) {
	db := newDatasetServiceTestDB(t)
	ctx := datasetIdentity(1, datascope.ScopeAll)

	rows := []datasetTestOrder{
		{Department: "研发", Amount: 120, Status: 1, CreatedBy: 1, DeptID: 10},
		{Department: "销售", Amount: 80, Status: 0, CreatedBy: 2, DeptID: 20},
	}
	if err := db.WithContext(datascope.WithSystem(context.Background())).Create(&rows).Error; err != nil {
		t.Fatalf("seed orders: %v", err)
	}

	svc := DatasetService{}
	dataset, err := svc.Create(ctx, tableDatasetRequest("orders_detail"))
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if dataset.PublishedRevisionID != nil {
		t.Fatal("new dataset must not be published")
	}
	if _, err = svc.Execute(ctx, datasetReq.ExecuteDataset{DatasetCode: dataset.Code}); !errors.Is(err, ErrDatasetNotPublished) {
		t.Fatalf("Execute() before publish error = %v, want ErrDatasetNotPublished", err)
	}

	if _, err = svc.Publish(ctx, dataset.ID); err != nil {
		t.Fatalf("Publish() error = %v", err)
	}
	result, err := svc.Execute(ctx, datasetReq.ExecuteDataset{
		DatasetCode: dataset.Code,
		Mode:        model.QueryModeDetail,
		Fields:      []string{"department", "amount"},
		Filters:     []datasetReq.QueryFilter{{Field: "status", Operator: "eq", Value: 1}},
		Sort:        []datasetReq.QuerySort{{Field: "amount", Direction: "desc"}},
		Page:        1,
		PageSize:    20,
	})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if result.Total != 1 || len(result.Rows) != 1 || result.Rows[0]["department"] != "研发" {
		t.Fatalf("unexpected result: %#v", result)
	}
}

func TestTableDatasetParameterFiltersMatchingFieldByName(t *testing.T) {
	db := newDatasetServiceTestDB(t)
	ctx := datasetIdentity(1, datascope.ScopeAll)
	rows := []datasetTestOrder{
		{Department: "admin", Amount: 120, Status: 1, CreatedBy: 1, DeptID: 10},
		{Department: "sales", Amount: 80, Status: 1, CreatedBy: 2, DeptID: 20},
	}
	if err := db.WithContext(datascope.WithSystem(context.Background())).Create(&rows).Error; err != nil {
		t.Fatalf("seed orders: %v", err)
	}

	req := tableDatasetRequest("orders_parameter_filter")
	req.Parameters = []datasetReq.ParameterConfig{{
		Name: "department", Label: "Department", Type: "string", Required: true,
	}}
	svc := DatasetService{}
	dataset, err := svc.Create(ctx, req)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if _, err = svc.Publish(ctx, dataset.ID); err != nil {
		t.Fatalf("Publish() error = %v", err)
	}

	result, err := svc.Execute(ctx, datasetReq.ExecuteDataset{
		DatasetCode: dataset.Code,
		Parameters:  map[string]any{"department": "admin"},
		Fields:      []string{"department", "amount"},
	})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if result.Total != 1 || len(result.Rows) != 1 || result.Rows[0]["department"] != "admin" {
		t.Fatalf("table parameter did not filter rows: %#v", result)
	}
}

func TestTableDatasetParameterSupportsExplicitBindingAndOptionalEmptyValue(t *testing.T) {
	db := newDatasetServiceTestDB(t)
	ctx := datasetIdentity(1, datascope.ScopeAll)
	rows := []datasetTestOrder{
		{Department: "admin", Amount: 120, Status: 1, CreatedBy: 1, DeptID: 10},
		{Department: "sales", Amount: 80, Status: 1, CreatedBy: 2, DeptID: 20},
	}
	if err := db.WithContext(datascope.WithSystem(context.Background())).Create(&rows).Error; err != nil {
		t.Fatalf("seed orders: %v", err)
	}

	req := tableDatasetRequest("orders_explicit_parameter_filter")
	req.Parameters = []datasetReq.ParameterConfig{{
		Name: "keyword", Label: "Keyword", Type: "string", Field: "department", Operator: "contains",
	}}
	svc := DatasetService{}
	dataset, err := svc.Create(ctx, req)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if _, err = svc.Publish(ctx, dataset.ID); err != nil {
		t.Fatalf("Publish() error = %v", err)
	}
	description, err := svc.Describe(ctx, dataset.Code, 0)
	if err != nil {
		t.Fatalf("Describe() error = %v", err)
	}
	if len(description.Parameters) != 1 || description.Parameters[0].Field != "department" || description.Parameters[0].Operator != "contains" {
		t.Fatalf("Describe() parameter binding = %#v", description.Parameters)
	}

	filtered, err := svc.Execute(ctx, datasetReq.ExecuteDataset{
		DatasetCode: dataset.Code,
		Parameters:  map[string]any{"keyword": "dmi"},
	})
	if err != nil || filtered.Total != 1 || filtered.Rows[0]["department"] != "admin" {
		t.Fatalf("explicit parameter filter result = %#v, error = %v", filtered, err)
	}
	unfiltered, err := svc.Execute(ctx, datasetReq.ExecuteDataset{
		DatasetCode: dataset.Code,
		Parameters:  map[string]any{"keyword": ""},
	})
	if err != nil || unfiltered.Total != 2 {
		t.Fatalf("empty optional parameter result = %#v, error = %v", unfiltered, err)
	}
}

func TestTableDatasetRequiredParameterRejectsEmptyValue(t *testing.T) {
	db := newDatasetServiceTestDB(t)
	ctx := datasetIdentity(1, datascope.ScopeAll)
	if err := db.WithContext(datascope.WithSystem(context.Background())).Create(&datasetTestOrder{
		Department: "admin", Status: 1, CreatedBy: 1, DeptID: 10,
	}).Error; err != nil {
		t.Fatalf("seed order: %v", err)
	}

	req := tableDatasetRequest("orders_required_parameter")
	req.Parameters = []datasetReq.ParameterConfig{{
		Name: "department", Label: "Department", Type: "string", Required: true,
	}}
	svc := DatasetService{}
	dataset, err := svc.Create(ctx, req)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if _, err = svc.Publish(ctx, dataset.ID); err != nil {
		t.Fatalf("Publish() error = %v", err)
	}

	_, err = svc.Execute(ctx, datasetReq.ExecuteDataset{
		DatasetCode: dataset.Code,
		Parameters:  map[string]any{"department": ""},
	})
	if err == nil || !strings.Contains(err.Error(), "缺少必填参数 department") {
		t.Fatalf("Execute() error = %v, want required parameter error", err)
	}
}

func TestTableExecutionUsesExistingDataScope(t *testing.T) {
	db := newDatasetServiceTestDB(t)
	adminCtx := datasetIdentity(1, datascope.ScopeAll)
	rows := []datasetTestOrder{
		{Department: "研发", Amount: 120, Status: 1, CreatedBy: 1, DeptID: 10},
		{Department: "销售", Amount: 80, Status: 1, CreatedBy: 2, DeptID: 20},
	}
	if err := db.WithContext(datascope.WithSystem(context.Background())).Create(&rows).Error; err != nil {
		t.Fatalf("seed orders: %v", err)
	}

	svc := DatasetService{}
	dataset, err := svc.Create(adminCtx, tableDatasetRequest("orders_scoped"))
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if _, err = svc.Publish(adminCtx, dataset.ID); err != nil {
		t.Fatalf("Publish() error = %v", err)
	}

	result, err := svc.Execute(datasetIdentity(1, datascope.ScopeSelf), datasetReq.ExecuteDataset{
		DatasetCode: dataset.Code,
		Mode:        model.QueryModeDetail,
		Fields:      []string{"department", "created_by"},
		Page:        1,
		PageSize:    20,
	})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if result.Total != 1 || len(result.Rows) != 1 || result.Rows[0]["created_by"] != int64(1) {
		t.Fatalf("data scope was not applied: %#v", result)
	}
}

func TestExecuteRejectsMissingGrant(t *testing.T) {
	newDatasetServiceTestDB(t)
	adminCtx := datasetIdentity(1, datascope.ScopeAll)
	req := tableDatasetRequest("orders_private")
	req.Grants = nil

	svc := DatasetService{}
	dataset, err := svc.Create(adminCtx, req)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if _, err = svc.Publish(adminCtx, dataset.ID); err != nil {
		t.Fatalf("Publish() error = %v", err)
	}
	if _, err = svc.Execute(adminCtx, datasetReq.ExecuteDataset{DatasetCode: dataset.Code}); !errors.Is(err, ErrDatasetForbidden) {
		t.Fatalf("Execute() error = %v, want ErrDatasetForbidden", err)
	}
}

func TestSQLDatasetRequiresGlobalScope(t *testing.T) {
	db := newDatasetServiceTestDB(t)
	adminCtx := datasetIdentity(1, datascope.ScopeAll)
	if err := db.WithContext(datascope.WithSystem(context.Background())).Create(&datasetTestOrder{Department: "研发", Amount: 120, Status: 1, CreatedBy: 1, DeptID: 10}).Error; err != nil {
		t.Fatalf("seed order: %v", err)
	}

	req := datasetReq.SaveDataset{
		Name: "SQL订单",
		Code: "orders_sql",
		Type: model.DatasetTypeSQL,
		Source: datasetReq.SourceConfig{
			SQL:     "SELECT department, amount FROM dataset_test_orders WHERE status = :status",
			MaxRows: 100,
			Timeout: 5,
		},
		Fields: []datasetReq.FieldConfig{
			{Name: "department", Label: "部门", Type: "string", Role: "dimension", Visible: true},
			{Name: "amount", Label: "金额", Type: "number", Role: "measure", Visible: true},
		},
		Parameters: []datasetReq.ParameterConfig{{Name: "status", Label: "状态", Type: "integer", Required: true}},
		Grants:     []datasetReq.GrantConfig{{AuthorityID: 888, CanDescribe: true, CanExecute: true}},
	}

	svc := DatasetService{}
	dataset, err := svc.Create(adminCtx, req)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if _, err = svc.Publish(adminCtx, dataset.ID); err != nil {
		t.Fatalf("Publish() error = %v", err)
	}

	result, err := svc.Execute(adminCtx, datasetReq.ExecuteDataset{DatasetCode: dataset.Code, Parameters: map[string]any{"status": 1}})
	if err != nil || len(result.Rows) != 1 {
		t.Fatalf("Execute() result = %#v, error = %v", result, err)
	}
	if _, err = svc.Execute(datasetIdentity(1, datascope.ScopeSelf), datasetReq.ExecuteDataset{DatasetCode: dataset.Code, Parameters: map[string]any{"status": 1}}); !errors.Is(err, ErrSQLDatasetGlobalScopeOnly) {
		t.Fatalf("scoped Execute() error = %v, want ErrSQLDatasetGlobalScopeOnly", err)
	}
}

func TestSQLDatasetDynamicFiltersAreOptional(t *testing.T) {
	db := newDatasetServiceTestDB(t)
	ctx := datasetIdentity(1, datascope.ScopeAll)
	rows := []datasetTestOrder{
		{Department: "研发", Amount: 120, Status: 1, CreatedBy: 1, DeptID: 10},
		{Department: "销售", Amount: 80, Status: 0, CreatedBy: 2, DeptID: 20},
	}
	if err := db.WithContext(datascope.WithSystem(context.Background())).Create(&rows).Error; err != nil {
		t.Fatalf("seed orders: %v", err)
	}

	svc := DatasetService{}
	dataset, err := svc.Create(ctx, datasetReq.SaveDataset{
		Name: "SQL动态条件",
		Code: "orders_sql_dynamic_filter",
		Type: model.DatasetTypeSQL,
		Source: datasetReq.SourceConfig{
			SQL: `SELECT department, amount FROM dataset_test_orders
/* @filter department */
department = :department
/* @end */`,
			MaxRows: 100,
			Timeout: 5,
		},
		Fields: []datasetReq.FieldConfig{
			{Name: "department", Label: "部门", Type: "string", Role: "dimension", Visible: true},
			{Name: "amount", Label: "金额", Type: "number", Role: "measure", Visible: true},
		},
		Parameters: []datasetReq.ParameterConfig{{Name: "department", Label: "部门", Type: "string"}},
		Grants:     []datasetReq.GrantConfig{{AuthorityID: 888, CanDescribe: true, CanExecute: true}},
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if _, err = svc.Publish(ctx, dataset.ID); err != nil {
		t.Fatalf("Publish() error = %v", err)
	}

	unfiltered, err := svc.Execute(ctx, datasetReq.ExecuteDataset{DatasetCode: dataset.Code})
	if err != nil || len(unfiltered.Rows) != 2 {
		t.Fatalf("unfiltered Execute() result = %#v, error = %v", unfiltered, err)
	}
	filtered, err := svc.Execute(ctx, datasetReq.ExecuteDataset{
		DatasetCode: dataset.Code,
		Parameters:  map[string]any{"department": "研发"},
	})
	if err != nil || len(filtered.Rows) != 1 || filtered.Rows[0]["department"] != "研发" {
		t.Fatalf("filtered Execute() result = %#v, error = %v", filtered, err)
	}
}
