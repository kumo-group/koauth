package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/kumo-group/koauth/internal/testutil"
	"github.com/kumo-group/koauth/plugin/customform/model"
	customRequest "github.com/kumo-group/koauth/plugin/customform/model/request"
	"github.com/kumo-group/koauth/utils/datascope"
)

func customFormTestContext(userID uint) context.Context {
	return datascope.WithIdentity(context.Background(), &datascope.Identity{
		UserID:         userID,
		AuthorityID:    888,
		DeptID:         10,
		DeptIDs:        []uint{10},
		VisibleDeptIDs: []uint{10},
		Scope:          datascope.ScopeAll,
	})
}

func customFormInput() customRequest.DefinitionInput {
	return customRequest.DefinitionInput{
		Name:        "设备巡检",
		Code:        "device_inspection",
		Description: "内部巡检表",
		Schema: json.RawMessage(`[
			{"type":"input","field":"subject","title":"主题","$required":true,"props":{"maxlength":30}},
			{"type":"select","field":"result","title":"结果","options":[{"label":"正常","value":"ok"},{"label":"异常","value":"failed"}]}
		]`),
		Options: json.RawMessage(`{"form":{"labelPosition":"top"}}`),
	}
}

func TestFormLifecycleUsesImmutableVersionsAndOptimisticDraftLock(t *testing.T) {
	db := testutil.NewMemoryDB(t,
		new(model.Definition),
		new(model.Version),
		new(model.Submission),
		testutil.WithDataScopeCallbacks(),
	)
	ctx := customFormTestContext(7)
	svc := formService{}

	definition, err := svc.CreateDefinition(ctx, customFormInput())
	if err != nil {
		t.Fatalf("CreateDefinition() error = %v", err)
	}
	if definition.CreatedBy != 7 || definition.DeptId != 10 || definition.Revision != 1 {
		t.Fatalf("unexpected ownership/revision: %#v", definition)
	}

	versionOne, err := svc.Publish(ctx, customRequest.RevisionRequest{ID: definition.ID, Revision: definition.Revision})
	if err != nil {
		t.Fatalf("Publish() error = %v", err)
	}
	if versionOne.Version != 1 || versionOne.SourceRevision != 1 {
		t.Fatalf("unexpected first version: %#v", versionOne)
	}

	staleInput := customFormInput()
	staleInput.ID = definition.ID
	staleInput.Revision = definition.Revision
	updated, err := svc.UpdateDefinition(ctx, staleInput)
	if err != nil {
		t.Fatalf("UpdateDefinition() error = %v", err)
	}
	if updated.Revision != 2 || updated.CurrentVersionID != versionOne.ID {
		t.Fatalf("unexpected updated definition: %#v", updated)
	}
	if _, err = svc.UpdateDefinition(ctx, staleInput); !errors.Is(err, ErrRevisionConflict) {
		t.Fatalf("stale UpdateDefinition() error = %v, want ErrRevisionConflict", err)
	}

	staleSubmission := customRequest.SubmissionInput{
		FormID:    definition.ID,
		VersionID: versionOne.ID,
		Data:      map[string]any{"subject": "A区", "result": "ok"},
	}
	firstSubmission, err := svc.CreateSubmission(ctx, staleSubmission)
	if err != nil {
		t.Fatalf("CreateSubmission(v1) error = %v", err)
	}
	if firstSubmission.VersionNumber != 1 || firstSubmission.CreatedBy != 7 || firstSubmission.DeptId != 10 {
		t.Fatalf("unexpected first submission: %#v", firstSubmission)
	}

	versionTwo, err := svc.Publish(ctx, customRequest.RevisionRequest{ID: updated.ID, Revision: updated.Revision})
	if err != nil {
		t.Fatalf("Publish(v2) error = %v", err)
	}
	if versionTwo.Version != 2 || versionTwo.ID == versionOne.ID {
		t.Fatalf("unexpected second version: %#v", versionTwo)
	}
	if _, err = svc.CreateSubmission(ctx, staleSubmission); !errors.Is(err, ErrVersionOutdated) {
		t.Fatalf("CreateSubmission(old version) error = %v, want ErrVersionOutdated", err)
	}

	currentSubmission := staleSubmission
	currentSubmission.VersionID = versionTwo.ID
	currentSubmission.Data["subject"] = "=SUM(1,1)"
	if _, err = svc.CreateSubmission(ctx, currentSubmission); err != nil {
		t.Fatalf("CreateSubmission(v2) error = %v", err)
	}

	filename, content, err := svc.ExportSubmissions(ctx, definition.ID)
	if err != nil {
		t.Fatalf("ExportSubmissions() error = %v", err)
	}
	if filename != "device_inspection-submissions.csv" {
		t.Fatalf("filename = %q", filename)
	}
	if !strings.Contains(string(content), "'=SUM(1,1)") {
		t.Fatalf("CSV formula was not escaped: %q", content)
	}

	var versions []model.Version
	if err = db.WithContext(ctx).Where("form_id = ?", definition.ID).Order("version").Find(&versions).Error; err != nil {
		t.Fatal(err)
	}
	if len(versions) != 2 || string(versions[0].Schema) != string(versions[1].Schema) {
		t.Fatalf("versions were unexpectedly mutated: %#v", versions)
	}
}

func TestPublishRejectsEmptyFormAndArchiveBlocksRuntime(t *testing.T) {
	testutil.NewMemoryDB(t,
		new(model.Definition),
		new(model.Version),
		new(model.Submission),
		testutil.WithDataScopeCallbacks(),
	)
	ctx := customFormTestContext(9)
	svc := formService{}
	input := customFormInput()
	input.Schema = json.RawMessage(`[]`)

	definition, err := svc.CreateDefinition(ctx, input)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = svc.Publish(ctx, customRequest.RevisionRequest{ID: definition.ID, Revision: definition.Revision}); err == nil || !strings.Contains(err.Error(), "至少添加一个") {
		t.Fatalf("Publish(empty) error = %v", err)
	}
	if err = svc.Archive(ctx, customRequest.RevisionRequest{ID: definition.ID, Revision: definition.Revision}); err != nil {
		t.Fatalf("Archive() error = %v", err)
	}
	if _, err = svc.GetRuntimeForm(ctx, definition.ID, 0); !errors.Is(err, ErrArchived) {
		t.Fatalf("GetRuntimeForm(archived) error = %v, want ErrArchived", err)
	}
}

func TestPinnedRuntimeVersionSurvivesArchiveAndValidatesFlowPayload(t *testing.T) {
	testutil.NewMemoryDB(t,
		new(model.Definition),
		new(model.Version),
		new(model.Submission),
		testutil.WithDataScopeCallbacks(),
	)
	ctx := customFormTestContext(12)
	svc := formService{}

	definition, err := svc.CreateDefinition(ctx, customFormInput())
	if err != nil {
		t.Fatal(err)
	}
	version, err := svc.Publish(ctx, customRequest.RevisionRequest{ID: definition.ID, Revision: definition.Revision})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = svc.ValidateFlowVersion(ctx, definition.ID, version.ID); err != nil {
		t.Fatalf("ValidateFlowVersion() error = %v", err)
	}
	if err = svc.ValidateFlowSubmission(ctx, definition.ID, version.ID, []byte(`{"subject":"A区","result":"ok","flowDecision":"approve"}`)); err != nil {
		t.Fatalf("ValidateFlowSubmission(valid) error = %v", err)
	}
	if err = svc.ValidateFlowSubmission(ctx, definition.ID, version.ID, []byte(`{"subject":""}`)); err == nil || !strings.Contains(err.Error(), "主题不能为空") {
		t.Fatalf("ValidateFlowSubmission(invalid) error = %v", err)
	}
	if err = svc.Archive(ctx, customRequest.RevisionRequest{ID: definition.ID, Revision: definition.Revision}); err != nil {
		t.Fatal(err)
	}
	if _, err = svc.ValidateFlowVersion(ctx, definition.ID, version.ID); !errors.Is(err, ErrArchived) {
		t.Fatalf("ValidateFlowVersion(archived) error = %v, want ErrArchived", err)
	}
	runtime, err := svc.GetRuntimeForm(ctx, definition.ID, version.ID)
	if err != nil {
		t.Fatalf("GetRuntimeForm(pinned archived version) error = %v", err)
	}
	if runtime.Version.ID != version.ID {
		t.Fatalf("runtime version ID = %d, want %d", runtime.Version.ID, version.ID)
	}
}
