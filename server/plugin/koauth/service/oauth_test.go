package service

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/kumo-group/koauth/internal/testutil"
	"github.com/kumo-group/koauth/plugin/koauth/model"
	kreq "github.com/kumo-group/koauth/plugin/koauth/model/request"
	"github.com/kumo-group/koauth/plugin/koauth/response"
)

func setupOAuthTest(t *testing.T) (context.Context, model.User, model.OAuthClient, *time.Time) {
	t.Helper()
	testutil.NewMemoryDB(t, &model.User{}, &model.App{}, &model.OAuthClient{}, &model.Permission{}, &model.Grant{}, &model.GrantAudit{}, &model.AuthorizationCode{})
	ctx := context.Background()
	now := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	user := model.User{
		ID: uuid.New(), Email: "user@example.com", PasswordHash: "hash", DisplayName: "User",
		Status: model.UserStatusActive, AuthVersion: 1, CreatedAt: now, UpdatedAt: now,
	}
	if err := Service.OAuth.db(ctx).Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	app, err := Service.App.Create(ctx, kreq.CreateAppRequest{Name: "Search"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Service.Permission.Register(ctx, app.ID, "search:read", "Read", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := Service.Grant.Set(ctx, "7", user.ID, app.ID, kreq.SetGrantRequest{Permissions: []string{"search:read"}}); err != nil {
		t.Fatal(err)
	}
	created, err := Service.App.CreateClient(ctx, app.ID, kreq.CreateClientRequest{
		Confidential: false,
		RedirectURIs: []string{"https://app.example/callback"},
		GrantTypes:   []string{model.GrantTypeAuthorizationCode},
	})
	if err != nil {
		t.Fatal(err)
	}
	Service.OAuth.Now = func() time.Time { return now }
	t.Cleanup(func() { Service.OAuth.Now = nil })
	return ctx, user, created.OAuthClient, &now
}

func authRequest(clientID, challenge string) kreq.AuthorizeRequest {
	return kreq.AuthorizeRequest{
		ClientID:            clientID,
		RedirectURI:         "https://app.example/callback",
		ResponseType:        "code",
		Scope:               "search:read",
		State:               "state-1",
		CodeChallenge:       challenge,
		CodeChallengeMethod: "S256",
	}
}

func TestAuthorizationCodePKCE(t *testing.T) {
	ctx, user, client, now := setupOAuthTest(t)
	verifier := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQ"
	challenge := s256Challenge(verifier)
	if _, err := Service.OAuth.AuthorizePreview(ctx, uuid.Nil, authRequest(client.ClientID, challenge)); oauthCode(t, err) != response.CodeInvalidCredentials {
		t.Fatal(err)
	}
	consent, err := Service.OAuth.AuthorizePreview(ctx, user.ID, authRequest(client.ClientID, challenge))
	if err != nil || consent.AppID != client.AppID || len(consent.Scope) != 1 {
		t.Fatal(err)
	}
	badScope := authRequest(client.ClientID, challenge)
	badScope.Scope = "search:write"
	if _, err := Service.OAuth.Authorize(ctx, user.ID, nil, badScope); oauthCode(t, err) != response.CodeInvalidScope {
		t.Fatal(err)
	}
	badRedirect := authRequest(client.ClientID, challenge)
	badRedirect.RedirectURI = "https://evil.example/callback"
	if _, err := Service.OAuth.Authorize(ctx, user.ID, nil, badRedirect); oauthCode(t, err) != response.CodeInvalidRequest {
		t.Fatal(err)
	}
	if err := Service.OAuth.db(ctx).Model(&model.User{}).Where("id = ?", user.ID).Update("status", model.UserStatusDisabled).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := Service.OAuth.Authorize(ctx, user.ID, nil, authRequest(client.ClientID, challenge)); oauthCode(t, err) != response.CodeUserDisabled {
		t.Fatal(err)
	}
	if err := Service.OAuth.db(ctx).Model(&model.User{}).Where("id = ?", user.ID).Update("status", model.UserStatusActive).Error; err != nil {
		t.Fatal(err)
	}
	issued, err := Service.OAuth.Authorize(ctx, user.ID, nil, authRequest(client.ClientID, challenge))
	if err != nil || issued.Code == "" || strings.Contains(issued.Code, client.ClientID) {
		t.Fatal(err)
	}
	var stored model.AuthorizationCode
	if err := Service.OAuth.db(ctx).Where("user_id = ?", user.ID).First(&stored).Error; err != nil {
		t.Fatal(err)
	}
	if stored.CodeHash == issued.Code {
		t.Fatal("authorization code must not be stored in plaintext")
	}
	if _, err := Service.OAuth.ConsumeCode(ctx, kreq.ConsumeCodeRequest{
		ClientID: client.ClientID, Code: issued.Code, RedirectURI: issued.RedirectURI, CodeVerifier: "wrong-verifier-wrong-verifier-wrong-verifier",
	}); oauthCode(t, err) != response.CodeInvalidGrant {
		t.Fatal(err)
	}
	if _, err := Service.OAuth.ConsumeCode(ctx, kreq.ConsumeCodeRequest{
		ClientID: client.ClientID, Code: issued.Code, RedirectURI: issued.RedirectURI, CodeVerifier: verifier,
	}); oauthCode(t, err) != response.CodeInvalidGrant {
		t.Fatal(err)
	}
	issued, err = Service.OAuth.Authorize(ctx, user.ID, nil, authRequest(client.ClientID, challenge))
	if err != nil {
		t.Fatal(err)
	}
	*now = (*now).Add(6 * time.Minute)
	if _, err := Service.OAuth.ConsumeCode(ctx, kreq.ConsumeCodeRequest{
		ClientID: client.ClientID, Code: issued.Code, RedirectURI: issued.RedirectURI, CodeVerifier: verifier,
	}); oauthCode(t, err) != response.CodeInvalidGrant {
		t.Fatal(err)
	}
	*now = time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	issued, err = Service.OAuth.Authorize(ctx, user.ID, nil, authRequest(client.ClientID, challenge))
	if err != nil {
		t.Fatal(err)
	}
	consumed, err := Service.OAuth.ConsumeCode(ctx, kreq.ConsumeCodeRequest{
		ClientID: client.ClientID, Code: issued.Code, RedirectURI: issued.RedirectURI, CodeVerifier: verifier,
	})
	if err != nil || consumed.UserID != user.ID || consumed.Scope[0] != "search:read" {
		t.Fatal(err)
	}
	if _, err := Service.OAuth.ConsumeCode(ctx, kreq.ConsumeCodeRequest{
		ClientID: client.ClientID, Code: issued.Code, RedirectURI: issued.RedirectURI, CodeVerifier: verifier,
	}); oauthCode(t, err) != response.CodeInvalidGrant {
		t.Fatal(err)
	}
}

func oauthCode(t *testing.T, err error) string {
	t.Helper()
	be, ok := err.(*Error)
	if !ok {
		t.Fatalf("error type %T", err)
	}
	return be.Code
}
