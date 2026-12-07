package service

import (
	"context"
	"testing"

	commonReq "github.com/kumo-group/koauth/model/common/request"
	"github.com/kumo-group/koauth/plugin/dataset/model"
	datasetReq "github.com/kumo-group/koauth/plugin/dataset/model/request"
	"github.com/kumo-group/koauth/utils/datascope"
)

func TestResultColumnsFallsBackToSQLResultNames(t *testing.T) {
	columns := resultColumns(nil, []string{"department", "total"})
	if len(columns) != 2 {
		t.Fatalf("resultColumns() length = %d, want 2", len(columns))
	}
	if columns[0].Name != "department" || columns[0].Label != "department" || columns[0].Type != "string" {
		t.Fatalf("unexpected fallback column: %#v", columns[0])
	}
}

func TestListQueryLogsFiltersAndPaginates(t *testing.T) {
	db := newDatasetServiceTestDB(t)
	entries := []model.DatasetQueryLog{
		{DatasetCode: "orders", Success: true, Rows: 3},
		{DatasetCode: "orders", Success: false, ErrorSummary: "query failed"},
		{DatasetCode: "customers", Success: true, Rows: 2},
	}
	if err := db.WithContext(datascope.WithSystem(context.Background())).Create(&entries).Error; err != nil {
		t.Fatalf("seed query logs: %v", err)
	}

	success := true
	list, total, err := (DatasetService{}).ListQueryLogs(context.Background(), datasetReq.QueryLogSearch{
		PageInfo:    commonReq.PageInfo{Page: 1, PageSize: 1},
		DatasetCode: "orders",
		Success:     &success,
	})
	if err != nil {
		t.Fatalf("ListQueryLogs() error = %v", err)
	}
	if total != 1 || len(list) != 1 || list[0].DatasetCode != "orders" || !list[0].Success {
		t.Fatalf("unexpected logs: total=%d list=%#v", total, list)
	}
}

func TestSQLDraftInfersColumnTypesWithoutConfiguredFields(t *testing.T) {
	db := newDatasetServiceTestDB(t)
	ctx := datasetIdentity(1, datascope.ScopeAll)
	if err := db.WithContext(datascope.WithSystem(context.Background())).Create(&datasetTestOrder{
		Department: "研发", Amount: 120.5, Status: 1,
	}).Error; err != nil {
		t.Fatalf("seed order: %v", err)
	}

	svc := DatasetService{}
	dataset, err := svc.Create(ctx, datasetReq.SaveDataset{
		Name: "SQL 自动字段",
		Code: "sql_auto_fields",
		Type: model.DatasetTypeSQL,
		Source: datasetReq.SourceConfig{
			SQL: "SELECT department, amount FROM dataset_test_orders", MaxRows: 10, Timeout: 5,
		},
		Grants: []datasetReq.GrantConfig{{AuthorityID: 888, CanExecute: true}},
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	result, err := svc.TestDraft(ctx, datasetReq.TestDataset{
		DatasetID: dataset.ID,
		Query:     datasetReq.ExecuteDataset{Mode: model.QueryModeDetail},
	})
	if err != nil {
		t.Fatalf("TestDraft() error = %v", err)
	}
	if len(result.Columns) != 2 || result.Columns[0].Type != "string" || result.Columns[1].Type != "number" {
		t.Fatalf("unexpected inferred columns: %#v", result.Columns)
	}
}
