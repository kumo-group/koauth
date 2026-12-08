package service

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/kumo-group/koauth/internal/testutil"
	"github.com/kumo-group/koauth/plugin/koauth/model"
	kreq "github.com/kumo-group/koauth/plugin/koauth/model/request"
)

func setupTokenTest(t *testing.T) (context.Context, model.User, model.App, model.OAuthClient, string) {
	t.Helper()
	testutil.NewMemoryDB(t, &model.User{}, &model.App{}, &model.OAuthClient{}, &model.Permission{}, &model.Grant{}, &model.GrantAudit{}, &model.AuthorizationCode{}, &model.RefreshToken{}, &model.RevokedJTI{})
	ctx := context.Background()
	now := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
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
	for _, code := range []string{"search:read", "search:write"} {
		if _, err := Service.Permission.Register(ctx, app.ID, code, code, ""); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := Service.Grant.Set(ctx, "7", user.ID, app.ID, kreq.SetGrantRequest{
		Permissions: []string{"search:*"},
		Attributes:  map[string]any{"region": []any{"us"}},
		Quota:       map[string]any{"requests": float64(10000)},
	}); err != nil {
		t.Fatal(err)
	}
	created, err := Service.App.CreateClient(ctx, app.ID, kreq.CreateClientRequest{
		Confidential: false,
		RedirectURIs: []string{"https://app.example/callback"},
		GrantTypes:   []string{model.GrantTypeAuthorizationCode, model.GrantTypeRefreshToken},
	})
	if err != nil {
		t.Fatal(err)
	}
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	Service.Token.Key = key
	Service.Token.KeyID = "test-key"
	Service.Token.Issuer = "https://auth.example.com"
	Service.Token.Now = func() time.Time { return now }
	Service.OAuth.Now = func() time.Time { return now }
	t.Cleanup(func() {
		Service.Token.Key = nil
		Service.Token.KeyID = ""
		Service.Token.Issuer = ""
		Service.Token.Now = nil
		Service.OAuth.Now = nil
	})
	verifier := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQ"
	issued, err := Service.OAuth.Authorize(ctx, user.ID, nil, kreq.AuthorizeRequest{
		ClientID:            created.ClientID,
		RedirectURI:         "https://app.example/callback",
		ResponseType:        "code",
		Scope:               "search:*",
		State:               "s",
		CodeChallenge:       s256Challenge(verifier),
		CodeChallengeMethod: "S256",
	})
	if err != nil {
		t.Fatal(err)
	}
	return ctx, user, app, created.OAuthClient, issued.Code + " " + verifier
}

func TestAccessAndRefreshToken(t *testing.T) {
	ctx, user, app, client, packed := setupTokenTest(t)
	parts := strings.SplitN(packed, " ", 2)
	code, verifier := parts[0], parts[1]
	first, err := Service.Token.Exchange(ctx, client.ClientID, "", kreq.TokenRequest{
		GrantType:    model.GrantTypeAuthorizationCode,
		Code:         code,
		RedirectURI:  "https://app.example/callback",
		CodeVerifier: verifier,
	})
	if err != nil {
		t.Fatal(err)
	}
	claims := verifyAccess(t, first.AccessToken)
	if claims["sub"] != user.ID.String() || claims["aud"] != app.AppKey || claims["iss"] != "https://auth.example.com" {
		t.Fatalf("claims = %#v", claims)
	}
	if strings.Contains(claims["scope"].(string), "*") || claims["scope"].(string) != "search:read search:write" {
		t.Fatalf("scope = %#v", claims["scope"])
	}
	if claims["exp"].(float64) <= claims["iat"].(float64) {
		t.Fatal("exp must be after iat")
	}
	var stored model.RefreshToken
	if err := Service.Token.db(ctx).Where("user_id = ?", user.ID).First(&stored).Error; err != nil {
		t.Fatal(err)
	}
	if stored.TokenHash == "" || stored.TokenHash == first.RefreshToken {
		t.Fatal("refresh token must be stored as a hash")
	}
	second, err := Service.Token.Exchange(ctx, client.ClientID, "", kreq.TokenRequest{
		GrantType:    model.GrantTypeRefreshToken,
		RefreshToken: first.RefreshToken,
	})
	if err != nil || second.RefreshToken == first.RefreshToken {
		t.Fatal(err)
	}
	if err := Service.Token.db(ctx).Model(&model.User{}).Where("id = ?", user.ID).Update("status", model.UserStatusDisabled).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := Service.Token.Exchange(ctx, client.ClientID, "", kreq.TokenRequest{
		GrantType:    model.GrantTypeRefreshToken,
		RefreshToken: second.RefreshToken,
	}); protocolCode(t, err) != "invalid_grant" {
		t.Fatal(err)
	}
	if err := Service.Token.db(ctx).Model(&model.User{}).Where("id = ?", user.ID).Update("status", model.UserStatusActive).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := Service.Token.Exchange(ctx, client.ClientID, "", kreq.TokenRequest{
		GrantType:    model.GrantTypeRefreshToken,
		RefreshToken: first.RefreshToken,
	}); protocolCode(t, err) != "invalid_grant" {
		t.Fatal(err)
	}
	doc, err := Service.Token.JWKS()
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(doc)
	if strings.Contains(string(raw), "d") && strings.Contains(string(raw), "\"d\"") {
		t.Fatal("jwks must not publish a private exponent")
	}
	if len(doc.Keys) != 1 || doc.Keys[0].Kid != "test-key" || doc.Keys[0].N == "" || doc.Keys[0].E == "" {
		t.Fatalf("jwks = %#v", doc)
	}
}

func verifyAccess(t *testing.T, token string) map[string]any {
	t.Helper()
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		t.Fatal("token must have three parts")
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		t.Fatal(err)
	}
	signing := parts[0] + "." + parts[1]
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(signing))
	if err := rsa.VerifyPKCS1v15(&Service.Token.Key.PublicKey, crypto.SHA256, sum[:], sig); err != nil {
		t.Fatal(err)
	}
	var claims map[string]any
	if err := json.Unmarshal(payload, &claims); err != nil {
		t.Fatal(err)
	}
	return claims
}

func protocolCode(t *testing.T, err error) string {
	t.Helper()
	pe, ok := err.(*ProtocolError)
	if !ok {
		t.Fatalf("error type %T", err)
	}
	return pe.ErrorCode
}
