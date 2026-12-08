package service

import (
	"context"
	"testing"

	"github.com/kumo-group/koauth/internal/testutil"
	"github.com/kumo-group/koauth/plugin/koauth/model"
	kreq "github.com/kumo-group/koauth/plugin/koauth/model/request"
	"github.com/kumo-group/koauth/plugin/koauth/response"
)

func setupAppTest(t *testing.T) context.Context {
	t.Helper()
	testutil.NewMemoryDB(t, &model.App{}, &model.OAuthClient{})
	return context.Background()
}

func TestAppClientIsolationAndRedirect(t *testing.T) {
	ctx := setupAppTest(t)
	appA, err := Service.App.Create(ctx, kreq.CreateAppRequest{Name: "A", Description: "a"})
	if err != nil {
		t.Fatal(err)
	}
	appB, err := Service.App.Create(ctx, kreq.CreateAppRequest{Name: "B"})
	if err != nil {
		t.Fatal(err)
	}
	created, err := Service.App.CreateClient(ctx, appA.ID, kreq.CreateClientRequest{
		Confidential: true,
		RedirectURIs: []string{"https://app.example/callback", "http://localhost/callback"},
		GrantTypes:   []string{model.GrantTypeAuthorizationCode, model.GrantTypeRefreshToken},
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.ClientSecret == "" {
		t.Fatal("secret must be returned once")
	}
	var stored model.OAuthClient
	if err := Service.App.db(ctx).Where("client_id = ?", created.ClientID).First(&stored).Error; err != nil {
		t.Fatal(err)
	}
	if stored.ClientSecretHash == "" || stored.ClientSecretHash == created.ClientSecret {
		t.Fatal("secret must be stored as a hash")
	}
	if _, err := Service.App.CreateClient(ctx, appB.ID, kreq.CreateClientRequest{
		Confidential: true,
		RedirectURIs: []string{"https://b.example/callback"},
		GrantTypes:   []string{model.GrantTypeAuthorizationCode},
	}); err != nil {
		t.Fatal(err)
	}
	db := Service.App.db(ctx)
	gotApp, _, err := Service.App.Authenticate(db, created.ClientID, created.ClientSecret)
	if err != nil || gotApp.ID != appA.ID {
		t.Fatal(err)
	}
	if _, _, err := Service.App.Authenticate(db, created.ClientID, "wrong-secret"); appCode(t, err) != response.CodeInvalidClient {
		t.Fatal(err)
	}
	rows, err := Service.App.ListClients(ctx, gotApp.ID)
	if err != nil || len(rows) != 1 || rows[0].AppID != appA.ID {
		t.Fatalf("rows = %+v err = %v", rows, err)
	}
	if err := Service.App.CheckRedirect(created.OAuthClient, "https://app.example/callback"); err != nil {
		t.Fatal(err)
	}
	if err := Service.App.CheckRedirect(created.OAuthClient, "https://app.example/other"); appCode(t, err) != response.CodeInvalidRequest {
		t.Fatal(err)
	}
	if _, err := Service.App.Disable(ctx, appA.ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Service.App.Authenticate(db, created.ClientID, created.ClientSecret); appCode(t, err) != response.CodeAppDisabled {
		t.Fatal(err)
	}
}

func TestPublicClientCannotAuthenticate(t *testing.T) {
	ctx := setupAppTest(t)
	app, err := Service.App.Create(ctx, kreq.CreateAppRequest{Name: "Public"})
	if err != nil {
		t.Fatal(err)
	}
	created, err := Service.App.CreateClient(ctx, app.ID, kreq.CreateClientRequest{
		Confidential: false,
		RedirectURIs: []string{"http://127.0.0.1/callback"},
		GrantTypes:   []string{model.GrantTypeAuthorizationCode},
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.ClientSecret != "" {
		t.Fatal("public client must not receive a secret")
	}
	if _, _, err := Service.App.Authenticate(Service.App.db(ctx), created.ClientID, "anything"); appCode(t, err) != response.CodeInvalidClient {
		t.Fatal(err)
	}
}

func appCode(t *testing.T, err error) string {
	t.Helper()
	be, ok := err.(*Error)
	if !ok {
		t.Fatalf("error type %T", err)
	}
	return be.Code
}
