package service

import (
	"context"
	"testing"

	"github.com/kumo-group/koauth/plugin/dataset/model"
	datasetReq "github.com/kumo-group/koauth/plugin/dataset/model/request"
	"github.com/kumo-group/koauth/utils/datascope"
)

func joinedTableDatasetRequest(code string) datasetReq.SaveDataset {
	req := tableDatasetRequest(code)
	req.Source.Joins = []datasetReq.JoinConfig{{
		Type: "left", TableName: "dataset_test_groups", Alias: "groups",
		LeftSource: "base", LeftField: "group_id", RightField: "id",
	}}
	req.Fields = append(req.Fields, datasetReq.FieldConfig{
		Name: "group_name", Label: "分组", Type: "string", Role: "dimension",
		SourceAlias: "groups", SourceField: "name",
		Visible: true, Filterable: true, Sortable: true,
	})
	return req
}

func TestNormalizeTableJoinsAndFieldSources(t *testing.T) {
	input := joinedTableDatasetRequest("orders_join_validation")
	input.Parameters = []datasetReq.ParameterConfig{{
		Name: "group", Type: "string", Field: "group_name", Operator: "eq",
	}}
	req, err := normalizeAndValidateSave(input)
	if err != nil {
		t.Fatalf("normalizeAndValidateSave() error = %v", err)
	}
	if len(req.Source.Joins) != 1 || req.Source.Joins[0].Alias != "groups" {
		t.Fatalf("joins not normalized: %#v", req.Source.Joins)
	}
	if got := req.Fields[len(req.Fields)-1]; got.SourceAlias != "groups" || got.SourceField != "name" {
		t.Fatalf("field source not normalized: %#v", got)
	}
	if got := req.Fields[0]; got.SourceAlias != "base" || got.SourceField != "id" {
		t.Fatalf("legacy base field fallback missing: %#v", got)
	}
	if got := req.Parameters[0]; got.Field != "group_name" || got.Operator != "eq" {
		t.Fatalf("parameter binding not normalized: %#v", got)
	}
}

func TestNormalizeRejectsInvalidTableParameterBinding(t *testing.T) {
	tests := []struct {
		name      string
		parameter datasetReq.ParameterConfig
	}{
		{name: "missing field", parameter: datasetReq.ParameterConfig{Name: "keyword", Type: "string", Field: "missing", Operator: "eq"}},
		{name: "non-filterable field", parameter: datasetReq.ParameterConfig{Name: "creator", Type: "integer", Field: "created_by", Operator: "eq"}},
		{name: "incompatible operator", parameter: datasetReq.ParameterConfig{Name: "status", Type: "integer", Field: "status", Operator: "contains"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := tableDatasetRequest("orders_parameter_invalid")
			req.Parameters = []datasetReq.ParameterConfig{tt.parameter}
			if _, err := normalizeAndValidateSave(req); err == nil {
				t.Fatal("normalizeAndValidateSave() error = nil, want invalid parameter binding error")
			}
		})
	}
}

func TestNormalizeRejectsMissingTableNameWithClearMessage(t *testing.T) {
	req := tableDatasetRequest("orders_missing_table")
	req.Source.TableName = "  "

	_, err := normalizeAndValidateSave(req)
	if err == nil {
		t.Fatal("normalizeAndValidateSave() error = nil, want missing table error")
	}
	if err.Error() != "数据表名称不能为空" {
		t.Fatalf("normalizeAndValidateSave() error = %q, want clear missing table message", err)
	}
}

func TestTableFieldColumnKeepsLegacySingleTableFallback(t *testing.T) {
	column, err := tableFieldColumn(model.DatasetField{Name: "department"}, map[string]string{
		"base": "dataset_test_orders",
	})
	if err != nil {
		t.Fatalf("tableFieldColumn() error = %v", err)
	}
	if column.Table != "dataset_test_orders" || column.Name != "department" {
		t.Fatalf("unexpected legacy field mapping: %#v", column)
	}
}

func TestNormalizeRejectsInvalidTableJoins(t *testing.T) {
	tests := []struct {
		name string
		join datasetReq.JoinConfig
	}{
		{name: "unsafe alias", join: datasetReq.JoinConfig{Type: "left", TableName: "dataset_test_groups", Alias: "bad-alias", LeftSource: "base", LeftField: "group_id", RightField: "id"}},
		{name: "forward source", join: datasetReq.JoinConfig{Type: "left", TableName: "dataset_test_groups", Alias: "groups", LeftSource: "later", LeftField: "group_id", RightField: "id"}},
		{name: "unsafe field", join: datasetReq.JoinConfig{Type: "left", TableName: "dataset_test_groups", Alias: "groups", LeftSource: "base", LeftField: "group_id OR 1=1", RightField: "id"}},
		{name: "unsupported type", join: datasetReq.JoinConfig{Type: "cross", TableName: "dataset_test_groups", Alias: "groups", LeftSource: "base", LeftField: "group_id", RightField: "id"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := tableDatasetRequest("orders_join_invalid")
			req.Source.Joins = []datasetReq.JoinConfig{tt.join}
			if _, err := normalizeAndValidateSave(req); err == nil {
				t.Fatal("normalizeAndValidateSave() error = nil, want validation error")
			}
		})
	}
}

func TestTableDatasetJoinDetailAndAggregate(t *testing.T) {
	db := newDatasetServiceTestDB(t)
	ctx := datasetIdentity(1, datascope.ScopeAll)
	groups := []datasetTestGroup{
		{ID: 1, Name: "平台", CreatedBy: 1, DeptID: 10},
		{ID: 2, Name: "业务", CreatedBy: 2, DeptID: 20},
	}
	orders := []datasetTestOrder{
		{GroupID: 1, Department: "研发", Amount: 120, Status: 1, CreatedBy: 1, DeptID: 10},
		{GroupID: 1, Department: "销售", Amount: 80, Status: 1, CreatedBy: 2, DeptID: 20},
		{GroupID: 2, Department: "交付", Amount: 50, Status: 1, CreatedBy: 3, DeptID: 30},
	}
	systemCtx := datascope.WithSystem(context.Background())
	if err := db.WithContext(systemCtx).Create(&groups).Error; err != nil {
		t.Fatalf("seed groups: %v", err)
	}
	if err := db.WithContext(systemCtx).Create(&orders).Error; err != nil {
		t.Fatalf("seed orders: %v", err)
	}

	svc := DatasetService{}
	req := joinedTableDatasetRequest("orders_joined")
	req.Parameters = []datasetReq.ParameterConfig{{
		Name: "group", Label: "Group", Type: "string", Field: "group_name", Operator: "eq",
	}}
	dataset, err := svc.Create(ctx, req)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	detail, err := svc.Get(ctx, dataset.ID)
	if err != nil || detail.Revision == nil || len(detail.Revision.Joins) != 1 {
		t.Fatalf("Get() did not persist joins: detail=%#v err=%v", detail, err)
	}
	if _, err = svc.Publish(ctx, dataset.ID); err != nil {
		t.Fatalf("Publish() error = %v", err)
	}

	result, err := svc.Execute(ctx, datasetReq.ExecuteDataset{
		DatasetCode: dataset.Code,
		Fields:      []string{"department", "group_name"},
		Parameters:  map[string]any{"group": "平台"},
		Sort:        []datasetReq.QuerySort{{Field: "amount", Direction: "desc"}},
	})
	if err != nil {
		t.Fatalf("detail Execute() error = %v", err)
	}
	if result.Total != 2 || len(result.Rows) != 2 || result.Rows[0]["department"] != "研发" || result.Rows[0]["group_name"] != "平台" {
		t.Fatalf("unexpected joined detail result: %#v", result)
	}

	aggregate, err := svc.Execute(ctx, datasetReq.ExecuteDataset{
		DatasetCode: dataset.Code,
		Mode:        model.QueryModeAggregate,
		Dimensions:  []string{"group_name"},
		Measures:    []datasetReq.QueryMeasure{{Field: "amount", Aggregation: "sum", Alias: "total_amount", Label: "销售总额"}},
		Sort:        []datasetReq.QuerySort{{Field: "total_amount", Direction: "desc"}},
	})
	if err != nil {
		t.Fatalf("aggregate Execute() error = %v", err)
	}
	if len(aggregate.Rows) != 2 || aggregate.Rows[0]["group_name"] != "平台" || aggregate.Rows[0]["total_amount"] != float64(200) {
		t.Fatalf("unexpected joined aggregate result: %#v", aggregate)
	}
	if len(aggregate.Columns) != 2 || aggregate.Columns[1].Name != "total_amount" || aggregate.Columns[1].Label != "销售总额" {
		t.Fatalf("unexpected aggregate measure column: %#v", aggregate.Columns)
	}

	filteredAggregate, err := svc.Execute(ctx, datasetReq.ExecuteDataset{
		DatasetCode: dataset.Code,
		Mode:        model.QueryModeAggregate,
		Parameters:  map[string]any{"group": "业务"},
		Dimensions:  []string{"group_name"},
		Measures:    []datasetReq.QueryMeasure{{Field: "amount", Aggregation: "sum", Alias: "total_amount"}},
	})
	if err != nil {
		t.Fatalf("filtered aggregate Execute() error = %v", err)
	}
	if len(filteredAggregate.Rows) != 1 || filteredAggregate.Rows[0]["group_name"] != "业务" || filteredAggregate.Rows[0]["total_amount"] != float64(50) {
		t.Fatalf("unexpected parameter-filtered aggregate result: %#v", filteredAggregate)
	}
	if len(filteredAggregate.Columns) != 2 || filteredAggregate.Columns[1].Label != "total_amount" {
		t.Fatalf("missing legacy alias label fallback: %#v", filteredAggregate.Columns)
	}
}

func TestJoinedTableUsesExistingDataScope(t *testing.T) {
	db := newDatasetServiceTestDB(t)
	adminCtx := datasetIdentity(1, datascope.ScopeAll)
	systemCtx := datascope.WithSystem(context.Background())
	if err := db.WithContext(systemCtx).Create(&datasetTestGroup{ID: 2, Name: "不可见分组", CreatedBy: 2, DeptID: 20}).Error; err != nil {
		t.Fatalf("seed group: %v", err)
	}
	if err := db.WithContext(systemCtx).Create(&datasetTestOrder{GroupID: 2, Department: "研发", Amount: 120, Status: 1, CreatedBy: 1, DeptID: 10}).Error; err != nil {
		t.Fatalf("seed order: %v", err)
	}

	svc := DatasetService{}
	dataset, err := svc.Create(adminCtx, joinedTableDatasetRequest("orders_join_scoped"))
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if _, err = svc.Publish(adminCtx, dataset.ID); err != nil {
		t.Fatalf("Publish() error = %v", err)
	}
	result, err := svc.Execute(datasetIdentity(1, datascope.ScopeSelf), datasetReq.ExecuteDataset{
		DatasetCode: dataset.Code,
		Fields:      []string{"department", "group_name"},
	})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if len(result.Rows) != 1 || result.Rows[0]["group_name"] == "不可见分组" {
		t.Fatalf("joined table bypassed DataScope: %#v", result)
	}
}
