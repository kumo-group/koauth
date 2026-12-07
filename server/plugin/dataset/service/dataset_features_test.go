package service

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/kumo-group/koauth/internal/testutil"
	"github.com/kumo-group/koauth/plugin/dataset/model"
	datasetReq "github.com/kumo-group/koauth/plugin/dataset/model/request"
	"github.com/kumo-group/koauth/utils/datascope"
)

func TestTableDatasetAggregate(t *testing.T) {
	db := newDatasetServiceTestDB(t)
	ctx := datasetIdentity(1, datascope.ScopeAll)
	rows := []datasetTestOrder{
		{Department: "研发", Amount: 120, Status: 1, CreatedBy: 1, DeptID: 10},
		{Department: "研发", Amount: 80, Status: 1, CreatedBy: 2, DeptID: 20},
		{Department: "销售", Amount: 50, Status: 1, CreatedBy: 3, DeptID: 30},
	}
	if err := db.WithContext(datascope.WithSystem(context.Background())).Create(&rows).Error; err != nil {
		t.Fatalf("seed orders: %v", err)
	}

	svc := DatasetService{}
	dataset, err := svc.Create(ctx, tableDatasetRequest("orders_aggregate"))
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if _, err = svc.Publish(ctx, dataset.ID); err != nil {
		t.Fatalf("Publish() error = %v", err)
	}
	result, err := svc.Execute(ctx, datasetReq.ExecuteDataset{
		DatasetCode: dataset.Code,
		Mode:        model.QueryModeAggregate,
		Dimensions:  []string{"department"},
		Measures:    []datasetReq.QueryMeasure{{Field: "amount", Aggregation: "sum", Alias: "total_amount"}},
		Sort:        []datasetReq.QuerySort{{Field: "total_amount", Direction: "desc"}},
	})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if len(result.Rows) != 2 || result.Rows[0]["department"] != "研发" || result.Rows[0]["total_amount"] != float64(200) {
		t.Fatalf("unexpected aggregate result: %#v", result)
	}
}

func TestUpdatePublishesNewRevisionWithoutChangingOldRevision(t *testing.T) {
	newDatasetServiceTestDB(t)
	ctx := datasetIdentity(1, datascope.ScopeAll)
	svc := DatasetService{}
	req := tableDatasetRequest("orders_revisioned")
	dataset, err := svc.Create(ctx, req)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if _, err = svc.Publish(ctx, dataset.ID); err != nil {
		t.Fatalf("Publish revision 1: %v", err)
	}

	req.ID = dataset.ID
	req.Name = "订单明细（新版）"
	req.Fields[1].Label = "业务部门"
	if _, err = svc.Update(ctx, req); err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if _, err = svc.Publish(ctx, dataset.ID); err != nil {
		t.Fatalf("Publish revision 2: %v", err)
	}

	oldDescription, err := svc.Describe(ctx, dataset.Code, 1)
	if err != nil {
		t.Fatalf("Describe revision 1: %v", err)
	}
	newDescription, err := svc.Describe(ctx, dataset.Code, 0)
	if err != nil {
		t.Fatalf("Describe latest: %v", err)
	}
	if oldDescription.Revision != 1 || oldDescription.Columns[1].Label != "部门" {
		t.Fatalf("revision 1 changed unexpectedly: %#v", oldDescription)
	}
	if newDescription.Revision != 2 || newDescription.Columns[1].Label != "业务部门" {
		t.Fatalf("revision 2 not published: %#v", newDescription)
	}
	if !newDescription.Capabilities.Aggregate || !newDescription.Capabilities.Pagination {
		t.Fatalf("table capabilities missing: %#v", newDescription.Capabilities)
	}
}

func TestMetadataListsExistingTablesAndColumns(t *testing.T) {
	newDatasetServiceTestDB(t)
	svc := DatasetService{}
	tables, total, err := svc.ListTables(context.Background(), "", "dataset_test_orders", 1, 10)
	if err != nil {
		t.Fatalf("ListTables() error = %v", err)
	}
	if total != 1 || len(tables) != 1 || tables[0].Name != "dataset_test_orders" {
		t.Fatalf("unexpected tables: total=%d tables=%#v", total, tables)
	}
	columns, err := svc.ListColumns(context.Background(), "", "dataset_test_orders")
	if err != nil {
		t.Fatalf("ListColumns() error = %v", err)
	}
	if len(columns) == 0 || columns[0].Name == "" {
		t.Fatalf("unexpected columns: %#v", columns)
	}
}

func TestDatasetCacheIsIsolatedByDataScope(t *testing.T) {
	db := newDatasetServiceTestDB(t)
	testutil.InitMemoryCache(t, 0)
	adminCtx := datasetIdentity(1, datascope.ScopeAll)
	rows := []datasetTestOrder{
		{Department: "研发", Amount: 120, Status: 1, CreatedBy: 1, DeptID: 10},
		{Department: "销售", Amount: 80, Status: 1, CreatedBy: 2, DeptID: 20},
	}
	if err := db.WithContext(datascope.WithSystem(context.Background())).Create(&rows).Error; err != nil {
		t.Fatalf("seed orders: %v", err)
	}

	req := tableDatasetRequest("orders_cached")
	req.Source.CacheEnabled = true
	req.Source.CacheTTL = 60
	svc := DatasetService{}
	dataset, err := svc.Create(adminCtx, req)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if _, err = svc.Publish(adminCtx, dataset.ID); err != nil {
		t.Fatalf("Publish() error = %v", err)
	}
	first, err := svc.Execute(adminCtx, datasetReq.ExecuteDataset{DatasetCode: dataset.Code})
	if err != nil || first.Total != 2 {
		t.Fatalf("first Execute() result=%#v err=%v", first, err)
	}
	if err = db.WithContext(datascope.WithSystem(context.Background())).Create(&datasetTestOrder{Department: "交付", Amount: 20, Status: 1, CreatedBy: 3, DeptID: 30}).Error; err != nil {
		t.Fatalf("insert after cache: %v", err)
	}
	second, err := svc.Execute(adminCtx, datasetReq.ExecuteDataset{DatasetCode: dataset.Code})
	if err != nil || second.Total != 2 || second.Metadata["cacheHit"] != true {
		t.Fatalf("second Execute() did not hit cache: result=%#v err=%v", second, err)
	}
	selfResult, err := svc.Execute(datasetIdentity(1, datascope.ScopeSelf), datasetReq.ExecuteDataset{DatasetCode: dataset.Code})
	if err != nil || selfResult.Total != 1 {
		t.Fatalf("scope-specific cache leaked data: result=%#v err=%v", selfResult, err)
	}
}

func TestDescribeReturnsConsumerContractWithoutPersistenceFields(t *testing.T) {
	newDatasetServiceTestDB(t)
	ctx := datasetIdentity(1, datascope.ScopeAll)
	req := datasetReq.SaveDataset{
		Name: "SQL 契约",
		Code: "sql_contract",
		Type: model.DatasetTypeSQL,
		Source: datasetReq.SourceConfig{
			SQL: "SELECT department FROM dataset_test_orders WHERE status = :status", MaxRows: 10, Timeout: 5,
		},
		Fields: []datasetReq.FieldConfig{{
			Name: "department", Label: "部门", Type: "string", Role: "dimension",
			Visible: true, Filterable: true, Sortable: true,
		}},
		Parameters: []datasetReq.ParameterConfig{{Name: "status", Label: "状态", Type: "integer", Required: true}},
		Grants:     []datasetReq.GrantConfig{{AuthorityID: 888, CanDescribe: true, CanExecute: true}},
	}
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
	if len(description.Columns) != 1 || !description.Columns[0].Filterable || !description.Columns[0].Sortable {
		t.Fatalf("field capabilities missing: %#v", description.Columns)
	}
	payload, err := json.Marshal(description)
	if err != nil {
		t.Fatalf("marshal description: %v", err)
	}
	text := string(payload)
	for _, persistenceField := range []string{`"ID"`, `"revisionID"`, `"CreatedAt"`, `"DeletedAt"`} {
		if strings.Contains(text, persistenceField) {
			t.Fatalf("consumer contract leaked persistence field %s: %s", persistenceField, text)
		}
	}
}
