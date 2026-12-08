package service

import (
	"context"
	"testing"

	"github.com/kumo-group/koauth/internal/testutil"
	"github.com/kumo-group/koauth/plugin/koauth/model"
	kreq "github.com/kumo-group/koauth/plugin/koauth/model/request"
	"github.com/kumo-group/koauth/plugin/koauth/response"
)

func setupPermissionTest(t *testing.T) context.Context {
	t.Helper()
	testutil.NewMemoryDB(t, &model.App{}, &model.Permission{})
	return context.Background()
}

func TestPermissionMatcher(t *testing.T) {
	ctx := setupPermissionTest(t)
	app, err := Service.App.Create(ctx, kreq.CreateAppRequest{Name: "Search"})
	if err != nil {
		t.Fatal(err)
	}
	other, err := Service.App.Create(ctx, kreq.CreateAppRequest{Name: "Storage"})
	if err != nil {
		t.Fatal(err)
	}
	for _, code := range []string{"search:read", "search:write"} {
		if _, err := Service.Permission.Register(ctx, app.ID, code, code, ""); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := Service.Permission.Register(ctx, app.ID, "search:read", "again", ""); permCode(t, err) != response.CodeInvalidRequest {
		t.Fatal(err)
	}
	if _, err := Service.Permission.Register(ctx, other.ID, "search:read", "storage read", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := Service.Permission.Register(ctx, app.ID, "search:*", "wild", ""); permCode(t, err) != response.CodeInvalidRequest {
		t.Fatal(err)
	}
	rows, err := Service.Permission.List(ctx, app.ID)
	if err != nil || len(rows) != 2 {
		t.Fatalf("list = %+v err = %v", rows, err)
	}
	updated, err := Service.Permission.Update(ctx, app.ID, "search:read", "Read", "desc")
	if err != nil || updated.Code != "search:read" || updated.Name != "Read" {
		t.Fatal(err)
	}
	if _, err := Service.Permission.Update(ctx, other.ID, "search:write", "Nope", ""); permCode(t, err) != response.CodeInvalidRequest {
		t.Fatal(err)
	}
	if !HasPermission([]string{"search:read"}, "search:read") {
		t.Fatal("exact match")
	}
	if HasPermission([]string{"search:read"}, "search:write") {
		t.Fatal("exact must not match another code")
	}
	if !HasPermission([]string{"search:*"}, "search:write") || HasPermission([]string{"search:*"}, "storage:read") {
		t.Fatal("namespace wildcard")
	}
	if !HasPermission([]string{"*"}, "search:read") || HasPermission([]string{"search:read"}, "storage:read") {
		t.Fatal("app wildcard")
	}
	resolved, err := Service.Permission.Resolve(ctx, app.ID, []string{"search:*", "search:read"})
	if err != nil {
		t.Fatal(err)
	}
	if len(resolved) != 2 || resolved[0] != "search:read" || resolved[1] != "search:write" {
		t.Fatalf("resolved = %#v", resolved)
	}
	for _, code := range resolved {
		if code == "*" || code == "search:*" {
			t.Fatal("resolved permissions must be exact")
		}
	}
	if _, err := Service.Permission.Disable(ctx, app.ID, "search:write"); err != nil {
		t.Fatal(err)
	}
	if err := Service.Permission.ValidateGrant(ctx, app.ID, []string{"search:write"}); permCode(t, err) != response.CodeInvalidRequest {
		t.Fatal(err)
	}
	if err := Service.Permission.ValidateGrant(ctx, app.ID, []string{"missing:read"}); permCode(t, err) != response.CodeInvalidRequest {
		t.Fatal(err)
	}
	all, err := Service.Permission.Resolve(ctx, app.ID, []string{"*"})
	if err != nil || len(all) != 1 || all[0] != "search:read" {
		t.Fatalf("active expansion = %#v err = %v", all, err)
	}
}

func permCode(t *testing.T, err error) string {
	t.Helper()
	be, ok := err.(*Error)
	if !ok {
		t.Fatalf("error type %T", err)
	}
	return be.Code
}
