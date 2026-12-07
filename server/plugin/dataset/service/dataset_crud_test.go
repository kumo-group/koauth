package service

import (
	"errors"
	"testing"

	"github.com/kumo-group/koauth/plugin/dataset/model"
	datasetReq "github.com/kumo-group/koauth/plugin/dataset/model/request"
	"github.com/kumo-group/koauth/utils/datascope"
	"gorm.io/gorm"
)

func TestDatasetListAndDelete(t *testing.T) {
	newDatasetServiceTestDB(t)
	ctx := datasetIdentity(1, datascope.ScopeAll)
	svc := DatasetService{}
	dataset, err := svc.Create(ctx, tableDatasetRequest("orders_crud"))
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	list, total, err := svc.List(ctx, datasetReq.DatasetSearch{Code: "orders_crud"})
	if err != nil || total != 1 || len(list) != 1 {
		t.Fatalf("List() list=%#v total=%d err=%v", list, total, err)
	}
	if err = svc.Delete(ctx, dataset.ID); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if _, err = svc.Get(ctx, dataset.ID); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("Get() after delete error = %v, want record not found", err)
	}
}

func TestUpdateDraftFieldsParametersAndGrants(t *testing.T) {
	newDatasetServiceTestDB(t)
	ctx := datasetIdentity(1, datascope.ScopeAll)
	svc := DatasetService{}
	dataset, err := svc.Create(ctx, tableDatasetRequest("orders_parts"))
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	fields := []datasetReq.FieldConfig{{Name: "department", Label: "业务部门", Type: "string", Role: "dimension", Visible: true, Filterable: true}}
	if err = svc.UpdateFields(ctx, datasetReq.UpdateFields{DatasetID: dataset.ID, Fields: fields}); err != nil {
		t.Fatalf("UpdateFields() error = %v", err)
	}
	parameters := []datasetReq.ParameterConfig{{Name: "keyword", Label: "关键词", Type: "string", Field: "department", Operator: "contains"}}
	if err = svc.UpdateParameters(ctx, datasetReq.UpdateParameters{DatasetID: dataset.ID, Parameters: parameters}); err != nil {
		t.Fatalf("UpdateParameters() error = %v", err)
	}
	grants := []datasetReq.GrantConfig{{AuthorityID: 999, CanDescribe: true, CanExecute: false}}
	if err = svc.UpdateGrants(ctx, datasetReq.UpdateGrants{DatasetID: dataset.ID, Grants: grants}); err != nil {
		t.Fatalf("UpdateGrants() error = %v", err)
	}
	detail, err := svc.Get(ctx, dataset.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if len(detail.Revision.Fields) != 1 || detail.Revision.Fields[0].Label != "业务部门" {
		t.Fatalf("fields not replaced: %#v", detail.Revision.Fields)
	}
	if len(detail.Revision.Parameters) != 1 || detail.Revision.Parameters[0].Field != "department" || detail.Revision.Parameters[0].Operator != "contains" {
		t.Fatalf("parameters not replaced: %#v", detail.Revision.Parameters)
	}
	if len(detail.Grants) != 1 || detail.Grants[0].AuthorityID != 999 {
		t.Fatalf("grants not replaced: %#v", detail.Grants)
	}
	if detail.Dataset.Status != model.DatasetStatusEnabled {
		t.Fatalf("unexpected status %s", detail.Dataset.Status)
	}
}

func TestRejectsUnsupportedFieldAndParameterSemantics(t *testing.T) {
	newDatasetServiceTestDB(t)
	ctx := datasetIdentity(1, datascope.ScopeAll)
	svc := DatasetService{}

	invalidCreate := tableDatasetRequest("orders_invalid_semantics")
	invalidCreate.Fields[0].Type = "money"
	if _, err := svc.Create(ctx, invalidCreate); err == nil {
		t.Fatal("Create() accepted unsupported field type")
	}

	dataset, err := svc.Create(ctx, tableDatasetRequest("orders_valid_semantics"))
	if err != nil {
		t.Fatalf("Create() valid dataset error = %v", err)
	}
	if err = svc.UpdateFields(ctx, datasetReq.UpdateFields{
		DatasetID: dataset.ID,
		Fields: []datasetReq.FieldConfig{{
			Name: "amount", Label: "金额", Type: "number", Role: "unknown", Visible: true,
		}},
	}); err == nil {
		t.Fatal("UpdateFields() accepted unsupported field role")
	}
	if err = svc.UpdateParameters(ctx, datasetReq.UpdateParameters{
		DatasetID:  dataset.ID,
		Parameters: []datasetReq.ParameterConfig{{Name: "status", Label: "状态", Type: "object"}},
	}); err == nil {
		t.Fatal("UpdateParameters() accepted unsupported parameter type")
	}
}
