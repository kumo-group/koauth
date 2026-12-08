package service

import (
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kumo-group/koauth/plugin/koauth/model"
)

type Introspection struct {
	Active     bool           `json:"active"`
	Scope      string         `json:"scope,omitempty"`
	ClientID   string         `json:"client_id,omitempty"`
	Username   string         `json:"username,omitempty"`
	TokenType  string         `json:"token_type,omitempty"`
	Exp        int64          `json:"exp,omitempty"`
	Iat        int64          `json:"iat,omitempty"`
	Sub        string         `json:"sub,omitempty"`
	Aud        string         `json:"aud,omitempty"`
	Iss        string         `json:"iss,omitempty"`
	JTI        string         `json:"jti,omitempty"`
	Attributes map[string]any `json:"attributes,omitempty"`
	Quota      map[string]any `json:"quota,omitempty"`
}

func (s *TokenService) Introspect(ctx context.Context, clientID, secret, token, hint string) (Introspection, error) {
	client, err := s.authenticateClient(ctx, clientID, secret)
	if err != nil {
		return Introspection{}, err
	}
	if hint == "refresh_token" || (hint == "" && !strings.Contains(token, ".")) {
		return s.introspectRefresh(ctx, client, token), nil
	}
	return s.introspectAccess(ctx, client, token), nil
}

func (s *TokenService) introspectAccess(ctx context.Context, client model.OAuthClient, token string) Introspection {
	claims, ok := s.parseAccess(token)
	if !ok || !s.accessActive(ctx, client, claims) {
		return Introspection{Active: false}
	}
	var grant model.Grant
	_ = s.db(ctx).Where("user_id = ? AND app_id = ?", claims.Subject, client.AppID).First(&grant).Error
	return Introspection{
		Active: true, Scope: claims.Scope, ClientID: client.ClientID, TokenType: "Bearer",
		Exp: claims.ExpiresAt, Iat: claims.IssuedAt, Sub: claims.Subject, Aud: claims.Audience,
		Iss: claims.Issuer, JTI: claims.JWTID, Attributes: grant.Attributes, Quota: grant.Quota,
	}
}

func (s *TokenService) accessActive(ctx context.Context, client model.OAuthClient, claims accessClaims) bool {
	if claims.Issuer != s.issuerValue() || claims.ExpiresAt <= s.now().Unix() {
		return false
	}
	var revoked model.RevokedJTI
	if err := s.db(ctx).Where("jti = ?", claims.JWTID).First(&revoked).Error; err == nil {
		return false
	}
	var app model.App
	if err := s.db(ctx).Where("id = ?", client.AppID).First(&app).Error; err != nil || app.Status != model.AppStatusActive || app.AppKey != claims.Audience {
		return false
	}
	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return false
	}
	var user model.User
	if err := s.db(ctx).Where("id = ?", userID).First(&user).Error; err != nil || user.Status != model.UserStatusActive || user.AuthVersion != claims.AuthVersion {
		return false
	}
	if _, err := Service.Grant.Effective(ctx, userID, client.AppID); err != nil {
		return false
	}
	return true
}

func (s *TokenService) introspectRefresh(ctx context.Context, client model.OAuthClient, raw string) Introspection {
	var row model.RefreshToken
	err := s.db(ctx).Where("token_hash = ?", hashToken(raw)).First(&row).Error
	if err != nil || row.ClientID != client.ClientID || row.UsedAt != nil || row.RevokedAt != nil || !s.now().Before(row.ExpiresAt) {
		return Introspection{Active: false}
	}
	var user model.User
	if err := s.db(ctx).Where("id = ?", row.UserID).First(&user).Error; err != nil || user.Status != model.UserStatusActive || user.AuthVersion != row.AuthVersion {
		return Introspection{Active: false}
	}
	var app model.App
	if err := s.db(ctx).Where("id = ?", row.AppID).First(&app).Error; err != nil || app.Status != model.AppStatusActive || app.ID != client.AppID {
		return Introspection{Active: false}
	}
	if _, err := Service.Grant.Effective(ctx, row.UserID, row.AppID); err != nil {
		return Introspection{Active: false}
	}
	return Introspection{Active: true, TokenType: "refresh_token", ClientID: client.ClientID, Sub: row.UserID.String(), Exp: row.ExpiresAt.Unix()}
}

func (s *TokenService) Revoke(ctx context.Context, clientID, secret, token, hint string) error {
	client, err := s.authenticateClient(ctx, clientID, secret)
	if err != nil {
		return err
	}
	if hint == "refresh_token" || (hint == "" && !strings.Contains(token, ".")) {
		var row model.RefreshToken
		err := s.db(ctx).Where("token_hash = ?", hashToken(token)).First(&row).Error
		if err != nil || row.ClientID != client.ClientID {
			return nil
		}
		now := s.now()
		return s.db(ctx).Model(&model.RefreshToken{}).Where("family_id = ? AND revoked_at IS NULL", row.FamilyID).Update("revoked_at", now).Error
	}
	claims, ok := s.parseAccess(token)
	if !ok {
		return nil
	}
	var app model.App
	if err := s.db(ctx).Where("id = ?", client.AppID).First(&app).Error; err != nil || app.AppKey != claims.Audience {
		return nil
	}
	return s.db(ctx).Create(&model.RevokedJTI{JTI: claims.JWTID, ExpiresAt: time.Unix(claims.ExpiresAt, 0).UTC(), CreatedAt: s.now()}).Error
}

func (s *TokenService) RevokeSession(ctx context.Context, sessionID uuid.UUID) error {
	now := s.now()
	return s.db(ctx).Model(&model.RefreshToken{}).Where("session_id = ? AND revoked_at IS NULL", sessionID).Update("revoked_at", now).Error
}

func (s *TokenService) UserInfo(ctx context.Context, token string) (map[string]any, error) {
	claims, ok := s.parseAccess(token)
	if !ok {
		return nil, protocol(401, "invalid_token", "invalid token")
	}
	var app model.App
	if err := s.db(ctx).Where("app_key = ?", claims.Audience).First(&app).Error; err != nil {
		return nil, protocol(401, "invalid_token", "invalid token")
	}
	client := model.OAuthClient{AppID: app.ID}
	if !s.accessActive(ctx, client, claims) {
		return nil, protocol(401, "invalid_token", "invalid token")
	}
	userID, _ := uuid.Parse(claims.Subject)
	var user model.User
	if err := s.db(ctx).Where("id = ?", userID).First(&user).Error; err != nil {
		return nil, protocol(401, "invalid_token", "invalid token")
	}
	info := map[string]any{}
	scopes := strings.Fields(claims.Scope)
	if containsScope(scopes, "openid") {
		info["sub"] = claims.Subject
	}
	if containsScope(scopes, "profile") {
		info["name"] = user.DisplayName
		info["picture"] = user.AvatarURL
	}
	if containsScope(scopes, "email") {
		info["email"] = user.Email
		info["email_verified"] = user.EmailVerifiedAt != nil
	}
	if len(info) == 0 {
		return nil, protocol(403, "insufficient_scope", "insufficient scope")
	}
	return info, nil
}

type Discovery struct {
	Issuer                             string   `json:"issuer"`
	AuthorizationEndpoint              string   `json:"authorization_endpoint"`
	TokenEndpoint                      string   `json:"token_endpoint"`
	UserinfoEndpoint                   string   `json:"userinfo_endpoint"`
	JWKSURI                            string   `json:"jwks_uri"`
	IntrospectionEndpoint              string   `json:"introspection_endpoint"`
	RevocationEndpoint                 string   `json:"revocation_endpoint"`
	ResponseTypesSupported             []string `json:"response_types_supported"`
	GrantTypesSupported                []string `json:"grant_types_supported"`
	CodeChallengeMethodsSupported      []string `json:"code_challenge_methods_supported"`
	IDTokenSigningAlgValuesSupported   []string `json:"id_token_signing_alg_values_supported"`
	SubjectTypesSupported              []string `json:"subject_types_supported"`
}

func (s *TokenService) Discovery() (Discovery, error) {
	issuer := strings.TrimRight(s.issuerValue(), "/")
	if issuer == "" {
		return Discovery{}, protocol(500, "server_error", "server error")
	}
	return Discovery{
		Issuer: issuer,
		AuthorizationEndpoint: issuer + "/oauth/authorize",
		TokenEndpoint: issuer + "/oauth/token",
		UserinfoEndpoint: issuer + "/oauth/userinfo",
		JWKSURI: issuer + "/oauth/jwks",
		IntrospectionEndpoint: issuer + "/oauth/introspect",
		RevocationEndpoint: issuer + "/oauth/revoke",
		ResponseTypesSupported: []string{"code"},
		GrantTypesSupported: []string{model.GrantTypeAuthorizationCode, model.GrantTypeRefreshToken},
		CodeChallengeMethodsSupported: []string{"S256"},
		IDTokenSigningAlgValuesSupported: []string{"RS256"},
		SubjectTypesSupported: []string{"public"},
	}, nil
}

func (s *TokenService) issuerValue() string {
	if s.Issuer != "" {
		return s.Issuer
	}
	_, _, issuer, err := s.signingMaterial()
	if err != nil {
		return ""
	}
	return issuer
}

func (s *TokenService) parseAccess(token string) (accessClaims, bool) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return accessClaims{}, false
	}
	key, _, _, err := s.signingMaterial()
	if err != nil {
		return accessClaims{}, false
	}
	signing := parts[0] + "." + parts[1]
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return accessClaims{}, false
	}
	sum := sha256.Sum256([]byte(signing))
	if err := rsa.VerifyPKCS1v15(&key.PublicKey, crypto.SHA256, sum[:], sig); err != nil {
		return accessClaims{}, false
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return accessClaims{}, false
	}
	var claims accessClaims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return accessClaims{}, false
	}
	return claims, true
}
