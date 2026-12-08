package service

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/kumo-group/koauth/internal/testutil"
	"github.com/kumo-group/koauth/pkg/hashutil"
	"github.com/kumo-group/koauth/plugin/koauth/model"
	kreq "github.com/kumo-group/koauth/plugin/koauth/model/request"
	"github.com/kumo-group/koauth/plugin/koauth/response"
)

type fakeSender struct {
	body string
}

func (f *fakeSender) Send(to, subject, body string) error {
	f.body = body
	return nil
}

func (f *fakeSender) code() string {
	return strings.TrimPrefix(f.body, "code: ")
}

func setupUserTest(t *testing.T) (context.Context, *fakeSender, *time.Time) {
	t.Helper()
	testutil.NewMemoryDB(t, &model.User{}, &model.EmailCode{}, &model.UserAudit{}, &model.Session{})
	sender := &fakeSender{}
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	oldSender := Service.Email.Sender
	oldEmailNow := Service.Email.Now
	oldUserNow := Service.User.Now
	oldSessionNow := Service.Session.Now
	Service.Email.Sender = sender
	clock := func() time.Time { return now }
	Service.Email.Now = clock
	Service.User.Now = clock
	Service.Session.Now = clock
	t.Cleanup(func() {
		Service.Email.Sender = oldSender
		Service.Email.Now = oldEmailNow
		Service.User.Now = oldUserNow
		Service.Session.Now = oldSessionNow
	})
	return context.Background(), sender, &now
}

func codeError(t *testing.T, err error) string {
	t.Helper()
	if err == nil {
		t.Fatal("expected error")
	}
	be, ok := err.(*Error)
	if !ok {
		t.Fatalf("error type %T", err)
	}
	return be.Code
}

func TestRegisterAndLogin(t *testing.T) {
	ctx, sender, now := setupUserTest(t)
	if err := Service.User.SendRegisterCode(ctx, " User@Example.com "); err != nil {
		t.Fatal(err)
	}
	var stored model.EmailCode
	if err := Service.User.db(ctx).Where("email = ?", "user@example.com").First(&stored).Error; err != nil {
		t.Fatal(err)
	}
	if stored.CodeHash == "" || stored.CodeHash == sender.code() || strings.Contains(stored.CodeHash, sender.code()) {
		t.Fatal("verification code must not be stored in plaintext")
	}
	_, err := Service.User.Register(ctx, kreq.RegisterRequest{Email: "user@example.com", Code: "000000", Password: "password1", DisplayName: "User"})
	if codeError(t, err) != response.CodeEmailCodeInvalid {
		t.Fatal(err)
	}
	*now = now.Add(11 * time.Minute)
	_, err = Service.User.Register(ctx, kreq.RegisterRequest{Email: "user@example.com", Code: sender.code(), Password: "password1", DisplayName: "User"})
	if codeError(t, err) != response.CodeEmailCodeExpired {
		t.Fatal(err)
	}
	*now = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC).Add(2 * time.Minute)
	if err := Service.User.SendRegisterCode(ctx, "user@example.com"); err != nil {
		t.Fatal(err)
	}
	user, err := Service.User.Register(ctx, kreq.RegisterRequest{Email: "user@example.com", Code: sender.code(), Password: "password1", DisplayName: "User"})
	if err != nil {
		t.Fatal(err)
	}
	if user.Status != model.UserStatusPending {
		t.Fatalf("status = %d", user.Status)
	}
	_, err = Service.User.Register(ctx, kreq.RegisterRequest{Email: "user@example.com", Code: sender.code(), Password: "password1", DisplayName: "User"})
	if codeError(t, err) != response.CodeEmailCodeInvalid {
		t.Fatal(err)
	}
	if err := Service.User.SendRegisterCode(ctx, "user@example.com"); err == nil {
		t.Fatal("duplicate email must be rejected")
	}
	if _, err := Service.User.Login(ctx, "user@example.com", "password1"); codeError(t, err) != response.CodeUserPending {
		t.Fatal(err)
	}
	var row model.User
	if err := Service.User.db(ctx).Where("email = ?", "user@example.com").First(&row).Error; err != nil {
		t.Fatal(err)
	}
	if row.PasswordHash == "password1" || !hashutil.BcryptCheck("password1", row.PasswordHash) {
		t.Fatal("password hash mismatch")
	}
	approved, err := Service.User.Audit(ctx, "7", kreq.AuditRequest{UserID: user.ID.String(), Action: "approve", Remark: "ok"})
	if err != nil || approved.Status != model.UserStatusActive {
		t.Fatal(err)
	}
	login, err := Service.User.Login(ctx, "user@example.com", "password1")
	if err != nil || login.Token == "" {
		t.Fatal(err)
	}
	if _, _, err := Service.Session.Authenticate(Service.User.db(ctx), login.Token); err != nil {
		t.Fatal(err)
	}
	if err := Service.User.Logout(ctx, mustSession(t, ctx, login.Token)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Service.Session.Authenticate(Service.User.db(ctx), login.Token); codeError(t, err) != response.CodeInvalidCredentials {
		t.Fatal(err)
	}
}

func TestStatusTransitionsAndReset(t *testing.T) {
	ctx, sender, _ := setupUserTest(t)
	pending := registerActiveReady(t, ctx, sender, "a@example.com")
	if _, err := Service.User.Audit(ctx, "7", kreq.AuditRequest{UserID: pending.ID.String(), Action: "reject", Remark: "no"}); err != nil {
		t.Fatal(err)
	}
	if _, err := Service.User.Login(ctx, "a@example.com", "password1"); codeError(t, err) != response.CodeUserRejected {
		t.Fatal(err)
	}
	if _, err := Service.User.Audit(ctx, "7", kreq.AuditRequest{UserID: pending.ID.String(), Action: "approve", Remark: "again"}); err != nil {
		t.Fatal(err)
	}
	login, err := Service.User.Login(ctx, "a@example.com", "password1")
	if err != nil {
		t.Fatal(err)
	}
	before := login.User.AuthVersion
	if err := Service.User.SendResetCode(ctx, "a@example.com"); err != nil {
		t.Fatal(err)
	}
	if err := Service.User.ResetPassword(ctx, kreq.ResetPasswordRequest{Email: "a@example.com", Code: sender.code(), Password: "password2"}); err != nil {
		t.Fatal(err)
	}
	var user model.User
	if err := Service.User.db(ctx).Where("id = ?", pending.ID).First(&user).Error; err != nil {
		t.Fatal(err)
	}
	if user.AuthVersion <= before {
		t.Fatalf("auth_version = %d", user.AuthVersion)
	}
	if _, _, err := Service.Session.Authenticate(Service.User.db(ctx), login.Token); err == nil {
		t.Fatal("old session must be revoked after password reset")
	}
	disabled, err := Service.User.Disable(ctx, "7", pending.ID)
	if err != nil || disabled.Status != model.UserStatusDisabled {
		t.Fatal(err)
	}
	if _, err := Service.User.Login(ctx, "a@example.com", "password2"); codeError(t, err) != response.CodeUserDisabled {
		t.Fatal(err)
	}
	if _, err := Service.User.Enable(ctx, "7", pending.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := Service.User.Audit(ctx, "7", kreq.AuditRequest{UserID: pending.ID.String(), Action: "reject"}); codeError(t, err) != response.CodeInvalidRequest {
		t.Fatal(err)
	}
	var audits []model.UserAudit
	if err := Service.User.db(ctx).Where("user_id = ?", pending.ID).Order("id asc").Find(&audits).Error; err != nil {
		t.Fatal(err)
	}
	if len(audits) != 4 {
		t.Fatalf("audit count = %d", len(audits))
	}
}

func registerActiveReady(t *testing.T, ctx context.Context, sender *fakeSender, email string) model.PublicUser {
	t.Helper()
	if err := Service.User.SendRegisterCode(ctx, email); err != nil {
		t.Fatal(err)
	}
	user, err := Service.User.Register(ctx, kreq.RegisterRequest{Email: email, Code: sender.code(), Password: "password1", DisplayName: "User"})
	if err != nil {
		t.Fatal(err)
	}
	return user
}

func mustSession(t *testing.T, ctx context.Context, token string) uuid.UUID {
	t.Helper()
	_, session, err := Service.Session.Authenticate(Service.User.db(ctx), token)
	if err != nil {
		t.Fatal(err)
	}
	return session.ID
}
