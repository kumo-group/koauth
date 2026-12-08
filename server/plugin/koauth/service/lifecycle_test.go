package service

import (
	"strings"
	"testing"

	"github.com/kumo-group/koauth/plugin/koauth/model"
	kreq "github.com/kumo-group/koauth/plugin/koauth/model/request"
)

func TestIntrospectRevokeAndUserInfo(t *testing.T) {
	ctx, user, _, client, packed := setupTokenTest(t)
	parts := strings.SplitN(packed, " ", 2)
	issued, err := Service.Token.Exchange(ctx, client.ClientID, "", kreq.TokenRequest{
		GrantType: model.GrantTypeAuthorizationCode, Code: parts[0], RedirectURI: "https://app.example/callback", CodeVerifier: parts[1],
	})
	if err != nil {
		t.Fatal(err)
	}
	active, err := Service.Token.Introspect(ctx, client.ClientID, "", issued.AccessToken, "access_token")
	if err != nil || !active.Active || active.Sub != user.ID.String() {
		t.Fatalf("introspect = %+v err = %v", active, err)
	}
	if _, err := Service.Token.UserInfo(ctx, issued.AccessToken); protocolCode(t, err) != "insufficient_scope" {
		t.Fatal(err)
	}
	if err := Service.Token.Revoke(ctx, client.ClientID, "", issued.AccessToken, "access_token"); err != nil {
		t.Fatal(err)
	}
	inactive, err := Service.Token.Introspect(ctx, client.ClientID, "", issued.AccessToken, "access_token")
	if err != nil || inactive.Active {
		t.Fatalf("revoked access = %+v", inactive)
	}
	refreshed, err := Service.Token.Exchange(ctx, client.ClientID, "", kreq.TokenRequest{
		GrantType: model.GrantTypeRefreshToken, RefreshToken: issued.RefreshToken,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := Service.Token.Revoke(ctx, client.ClientID, "", refreshed.RefreshToken, "refresh_token"); err != nil {
		t.Fatal(err)
	}
	if _, err := Service.Token.Exchange(ctx, client.ClientID, "", kreq.TokenRequest{
		GrantType: model.GrantTypeRefreshToken, RefreshToken: refreshed.RefreshToken,
	}); protocolCode(t, err) != "invalid_grant" {
		t.Fatal(err)
	}
	doc, err := Service.Token.Discovery()
	if err != nil || !strings.HasSuffix(doc.JWKSURI, "/oauth/jwks") || doc.IDTokenSigningAlgValuesSupported[0] != "RS256" {
		t.Fatal(err)
	}
}

func TestUserInfoScopes(t *testing.T) {
	ctx, user, app, client, _ := setupTokenTest(t)
	sessionID := user.ID
	issued, err := Service.Token.issue(ctx, user.ID, app.ID, client.ClientID, []string{"openid", "profile", "email", "search:read"}, user.ID, &sessionID)
	if err != nil {
		t.Fatal(err)
	}
	if issued.IDToken == "" || !strings.Contains(issued.Scope, "openid") || strings.Contains(issued.Scope, "*") {
		t.Fatalf("issued = %+v", issued)
	}
	info, err := Service.Token.UserInfo(ctx, issued.AccessToken)
	if err != nil {
		t.Fatal(err)
	}
	if info["sub"] != user.ID.String() || info["name"] != "User" || info["email"] != user.Email {
		t.Fatalf("userinfo = %#v", info)
	}
	if _, ok := info["phone"]; ok {
		t.Fatal("phone must not be returned")
	}
	if err := Service.Token.RevokeSession(ctx, sessionID); err != nil {
		t.Fatal(err)
	}
	var row model.RefreshToken
	if err := Service.Token.db(ctx).Where("session_id = ?", sessionID).First(&row).Error; err != nil || row.RevokedAt == nil {
		t.Fatal(err)
	}
}
