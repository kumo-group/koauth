package service

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/kumo-group/koauth/internal/testutil"
	"github.com/kumo-group/koauth/plugin/koauth/model"
	kreq "github.com/kumo-group/koauth/plugin/koauth/model/request"
	"github.com/kumo-group/koauth/plugin/koauth/response"
)

func setupGrantTest(t *testing.T) (context.Context, model.User, model.App) {
	t.Helper()
	testutil.NewMemoryDB(t, &model.User{}, &model.App{}, &model.Permission{}, &model.Grant{}, &model.GrantAudit{})
	ctx := context.Background()
	now := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	user := model.User{
		ID: uuid.New(), Email: "user@example.com", PasswordHash: "hash", DisplayName: "User",
		Status: model.UserStatusActive, AuthVersion: 1, CreatedAt: now, UpdatedAt: now,
	}
	if err := Service.Grant.db(ctx).Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	app, err := Service.App.Create(ctx, kreq.CreateAppRequest{Name: "Search"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Service.Permission.Register(ctx, app.ID, "search:read", "Read", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := Service.Permission.Register(ctx, app.ID, "search:write", "Write", ""); err != nil {
		t.Fatal(err)
	}
	Service.Grant.Now = func() time.Time { return now }
	t.Cleanup(func() { Service.Grant.Now = nil })
	return ctx, user, app
}

func TestGrantReplaceRevokeAndAudit(t *testing.T) {
	ctx, user, app := setupGrantTest(t)
	first, err := Service.Grant.Set(ctx, "7", user.ID, app.ID, kreq.SetGrantRequest{
		Permissions: []string{"search:read", "search:*"},
		Attributes:  map[string]any{"region": []any{"us"}},
		Quota:       map[string]any{"requests": float64(10000)},
	})
	if err != nil || first.Status != model.GrantStatusActive {
		t.Fatal(err)
	}
	if _, err := Service.Grant.Effective(ctx, user.ID, app.ID); err != nil {
		t.Fatal(err)
	}
	replaced, err := Service.Grant.Set(ctx, "7", user.ID, app.ID, kreq.SetGrantRequest{
		Permissions: []string{"search:write"},
		Attributes:  map[string]any{},
		Quota:       map[string]any{},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(replaced.Permissions) != 1 || replaced.Permissions[0] != "search:write" {
		t.Fatalf("permissions = %#v", replaced.Permissions)
	}
	if len(replaced.Attributes) != 0 || len(replaced.Quota) != 0 {
		t.Fatal("replace must clear omitted json fields")
	}
	rows, err := Service.Grant.ListByUser(ctx, user.ID)
	if err != nil || len(rows) != 1 {
		t.Fatal(err)
	}
	if _, err := Service.Grant.Set(ctx, "7", user.ID, app.ID, kreq.SetGrantRequest{Permissions: []string{"storage:read"}}); grantCode(t, err) != response.CodeInvalidRequest {
		t.Fatal(err)
	}
	if _, err := Service.Grant.Revoke(ctx, "7", user.ID, app.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := Service.Grant.Effective(ctx, user.ID, app.ID); grantCode(t, err) != response.CodePermissionDenied {
		t.Fatal(err)
	}
	var audits []model.GrantAudit
	if err := Service.Grant.db(ctx).Where("user_id = ?", user.ID).Order("id asc").Find(&audits).Error; err != nil {
		t.Fatal(err)
	}
	if len(audits) != 3 || audits[0].Action != model.GrantActionGrant || audits[1].Action != model.GrantActionUpdate || audits[2].Action != model.GrantActionRevoke {
		t.Fatalf("audits = %+v", audits)
	}
	if audits[0].BeforeData != "" || audits[2].AfterData == "" {
		t.Fatal("audit snapshots missing")
	}
}

func TestGrantInactiveAndExpired(t *testing.T) {
	ctx, user, app := setupGrantTest(t)
	past := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	if _, err := Service.Grant.Set(ctx, "7", user.ID, app.ID, kreq.SetGrantRequest{
		Permissions: []string{"search:read"},
		ExpiresAt:   &past,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := Service.Grant.Effective(ctx, user.ID, app.ID); grantCode(t, err) != response.CodeGrantExpired {
		t.Fatal(err)
	}
	if err := Service.Grant.db(ctx).Model(&model.User{}).Where("id = ?", user.ID).Update("status", model.UserStatusDisabled).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := Service.Grant.Set(ctx, "7", user.ID, app.ID, kreq.SetGrantRequest{Permissions: []string{"search:read"}}); grantCode(t, err) != response.CodeUserDisabled {
		t.Fatal(err)
	}
}

func grantCode(t *testing.T, err error) string {
	t.Helper()
	be, ok := err.(*Error)
	if !ok {
		t.Fatalf("error type %T", err)
	}
	return be.Code
}
