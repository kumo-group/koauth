package service

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"math/big"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kumo-group/koauth/plugin/koauth/model"
	koplugin "github.com/kumo-group/koauth/plugin/koauth/plugin"
	kreq "github.com/kumo-group/koauth/plugin/koauth/model/request"
	"gorm.io/gorm"
)

const (
	accessTokenTTL  = 10 * time.Minute
	refreshTokenTTL = 30 * 24 * time.Hour
)

type ProtocolError struct {
	ErrorCode   string
	Description string
	Status      int
}

func (e *ProtocolError) Error() string { return e.ErrorCode }

func protocol(status int, code, description string) *ProtocolError {
	return &ProtocolError{Status: status, ErrorCode: code, Description: description}
}

type TokenService struct {
	Now    func() time.Time
	Key    *rsa.PrivateKey
	KeyID  string
	Issuer string
}

func (s *TokenService) now() time.Time {
	if s != nil && s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

func (s *TokenService) db(ctx context.Context) *gorm.DB {
	return Service.OAuth.db(ctx)
}

type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
	Scope        string `json:"scope"`
	IDToken      string `json:"id_token,omitempty"`
}

type accessClaims struct {
	Issuer      string         `json:"iss"`
	Subject     string         `json:"sub"`
	Audience    string         `json:"aud"`
	Scope       string         `json:"scope"`
	Attributes  map[string]any `json:"attributes"`
	Quota       map[string]any `json:"quota"`
	AuthVersion int            `json:"auth_version"`
	IssuedAt    int64          `json:"iat"`
	ExpiresAt   int64          `json:"exp"`
	JWTID       string         `json:"jti"`
}

type jwksDocument struct {
	Keys []jwk `json:"keys"`
}

type jwk struct {
	Kty string `json:"kty"`
	Use string `json:"use"`
	Alg string `json:"alg"`
	Kid string `json:"kid"`
	N   string `json:"n"`
	E   string `json:"e"`
}

func (s *TokenService) Exchange(ctx context.Context, clientID, clientSecret string, req kreq.TokenRequest) (TokenResponse, error) {
	switch req.GrantType {
	case model.GrantTypeAuthorizationCode:
		return s.exchangeCode(ctx, clientID, clientSecret, req)
	case model.GrantTypeRefreshToken:
		return s.exchangeRefresh(ctx, clientID, clientSecret, req)
	case "":
		return TokenResponse{}, protocol(400, "invalid_request", "grant_type required")
	default:
		return TokenResponse{}, protocol(400, "unsupported_grant_type", "unsupported grant type")
	}
}

func (s *TokenService) exchangeCode(ctx context.Context, clientID, clientSecret string, req kreq.TokenRequest) (TokenResponse, error) {
	consumed, err := Service.OAuth.ConsumeCode(ctx, kreq.ConsumeCodeRequest{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		Code:         req.Code,
		RedirectURI:  req.RedirectURI,
		CodeVerifier: req.CodeVerifier,
	})
	if err != nil {
		var be *Error
		if errors.As(err, &be) {
			if be.Code == "invalid_client" {
				return TokenResponse{}, protocol(401, "invalid_client", "invalid client")
			}
			return TokenResponse{}, protocol(400, "invalid_grant", "invalid grant")
		}
		return TokenResponse{}, protocol(500, "server_error", "server error")
	}
	return s.issue(ctx, consumed.UserID, consumed.AppID, consumed.ClientID, consumed.Scope, uuid.Nil, consumed.SessionID)
}

func (s *TokenService) exchangeRefresh(ctx context.Context, clientID, clientSecret string, req kreq.TokenRequest) (TokenResponse, error) {
	if req.RefreshToken == "" {
		return TokenResponse{}, protocol(400, "invalid_request", "refresh_token required")
	}
	var issued TokenResponse
	err := s.db(ctx).Transaction(func(tx *gorm.DB) error {
		var row model.RefreshToken
		err := tx.Where("token_hash = ?", hashToken(req.RefreshToken)).First(&row).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return protocol(400, "invalid_grant", "invalid grant")
		}
		if err != nil {
			return protocol(500, "server_error", "server error")
		}
		if row.ClientID != clientID {
			return protocol(401, "invalid_client", "invalid client")
		}
		if _, err := s.authenticateClient(ctx, clientID, clientSecret); err != nil {
			return err
		}
		if row.RevokedAt != nil {
			return protocol(400, "invalid_grant", "invalid grant")
		}
		if row.UsedAt != nil {
			now := s.now()
			if err := tx.Model(&model.RefreshToken{}).Where("family_id = ? AND revoked_at IS NULL", row.FamilyID).Update("revoked_at", now).Error; err != nil {
				return protocol(500, "server_error", "server error")
			}
			return protocol(400, "invalid_grant", "invalid grant")
		}
		if !s.now().Before(row.ExpiresAt) {
			return protocol(400, "invalid_grant", "invalid grant")
		}
		var user model.User
		if err := tx.Where("id = ?", row.UserID).First(&user).Error; err != nil || user.Status != model.UserStatusActive || user.AuthVersion != row.AuthVersion {
			return protocol(400, "invalid_grant", "invalid grant")
		}
		var app model.App
		if err := tx.Where("id = ?", row.AppID).First(&app).Error; err != nil || app.Status != model.AppStatusActive {
			return protocol(400, "invalid_grant", "invalid grant")
		}
		if _, err := Service.Grant.Effective(ctx, row.UserID, row.AppID); err != nil {
			return protocol(400, "invalid_grant", "invalid grant")
		}
		scope, err := resolveIssued(ctx, row.AppID, row.Scope)
		if err != nil {
			return err
		}
		now := s.now()
		res := tx.Model(&model.RefreshToken{}).Where("id = ? AND used_at IS NULL AND revoked_at IS NULL", row.ID).Update("used_at", now)
		if res.Error != nil || res.RowsAffected != 1 {
			return protocol(400, "invalid_grant", "invalid grant")
		}
		var grant model.Grant
		if err := tx.Where("user_id = ? AND app_id = ?", row.UserID, row.AppID).First(&grant).Error; err != nil {
			return protocol(400, "invalid_grant", "invalid grant")
		}
		issued, err = s.signPair(tx, user, app, row.ClientID, row.Scope, scope.exact, scope.text, grant, row.FamilyID, row.SessionID)
		return err
	})
	return issued, err
}

func (s *TokenService) issue(ctx context.Context, userID, appID uuid.UUID, clientID string, expressions []string, family uuid.UUID, sessionID *uuid.UUID) (TokenResponse, error) {
	var user model.User
	if err := s.db(ctx).Where("id = ?", userID).First(&user).Error; err != nil || user.Status != model.UserStatusActive {
		return TokenResponse{}, protocol(400, "invalid_grant", "invalid grant")
	}
	var app model.App
	if err := s.db(ctx).Where("id = ?", appID).First(&app).Error; err != nil || app.Status != model.AppStatusActive {
		return TokenResponse{}, protocol(400, "invalid_grant", "invalid grant")
	}
	grant, err := Service.Grant.Effective(ctx, userID, appID)
	if err != nil {
		return TokenResponse{}, protocol(400, "invalid_grant", "invalid grant")
	}
	issuedScope, err := resolveIssued(ctx, appID, expressions)
	if err != nil {
		return TokenResponse{}, err
	}
	if family == uuid.Nil {
		family = uuid.New()
	}
	var response TokenResponse
	err = s.db(ctx).Transaction(func(tx *gorm.DB) error {
		var signErr error
		response, signErr = s.signPair(tx, user, app, clientID, expressions, issuedScope.exact, issuedScope.text, grant, family, sessionID)
		return signErr
	})
	return response, err
}

type issuedScope struct {
	exact []string
	text  string
}

func resolveIssued(ctx context.Context, appID uuid.UUID, expressions []string) (issuedScope, error) {
	oidc, perms := splitOIDCScopes(expressions)
	exact := []string{}
	if len(perms) > 0 {
		var err error
		exact, err = Service.Permission.Resolve(ctx, appID, perms)
		if err != nil || len(exact) == 0 {
			return issuedScope{}, protocol(400, "invalid_grant", "invalid grant")
		}
	}
	if len(oidc) == 0 && len(exact) == 0 {
		return issuedScope{}, protocol(400, "invalid_grant", "invalid grant")
	}
	return issuedScope{exact: exact, text: strings.Join(append(oidc, exact...), " ")}, nil
}

func (s *TokenService) signPair(tx *gorm.DB, user model.User, app model.App, clientID string, expressions, scope []string, scopeText string, grant model.Grant, family uuid.UUID, sessionID *uuid.UUID) (TokenResponse, error) {
	key, kid, issuer, err := s.signingMaterial()
	if err != nil {
		return TokenResponse{}, err
	}
	now := s.now()
	jti := uuid.New().String()
	for _, item := range scope {
		if strings.Contains(item, "*") {
			return TokenResponse{}, protocol(500, "server_error", "server error")
		}
	}
	claims := accessClaims{
		Issuer:      issuer,
		Subject:     user.ID.String(),
		Audience:    app.AppKey,
		Scope:       scopeText,
		Attributes:  grant.Attributes,
		Quota:       grant.Quota,
		AuthVersion: user.AuthVersion,
		IssuedAt:    now.Unix(),
		ExpiresAt:   now.Add(accessTokenTTL).Unix(),
		JWTID:       jti,
	}
	access, err := signRS256(key, kid, claims)
	if err != nil {
		return TokenResponse{}, protocol(500, "server_error", "server error")
	}
	idToken := ""
	if containsScope(expressions, "openid") {
		idToken, err = signRS256(key, kid, idClaims{
			Issuer:      issuer,
			Subject:     user.ID.String(),
			Audience:    clientID,
			IssuedAt:    now.Unix(),
			ExpiresAt:   now.Add(accessTokenTTL).Unix(),
			AuthVersion: user.AuthVersion,
		})
		if err != nil {
			return TokenResponse{}, protocol(500, "server_error", "server error")
		}
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return TokenResponse{}, protocol(500, "server_error", "server error")
	}
	refresh := base64.RawURLEncoding.EncodeToString(raw)
	row := model.RefreshToken{
		ID:          uuid.New(),
		TokenHash:   hashToken(refresh),
		FamilyID:    family,
		UserID:      user.ID,
		AppID:       app.ID,
		ClientID:    clientID,
		Scope:       append([]string(nil), expressions...),
		AuthVersion: user.AuthVersion,
		ExpiresAt:   now.Add(refreshTokenTTL),
		SessionID:   sessionID,
		CreatedAt:   now,
	}
	if err := tx.Create(&row).Error; err != nil {
		return TokenResponse{}, protocol(500, "server_error", "server error")
	}
	return TokenResponse{
		AccessToken:  access,
		TokenType:    "Bearer",
		ExpiresIn:    int(accessTokenTTL.Seconds()),
		RefreshToken: refresh,
		Scope:        scopeText,
		IDToken:      idToken,
	}, nil
}

func (s *TokenService) authenticateClient(ctx context.Context, clientID, secret string) (model.OAuthClient, error) {
	client, err := Service.OAuth.loadClient(ctx, clientID)
	if err != nil {
		return model.OAuthClient{}, protocol(401, "invalid_client", "invalid client")
	}
	if client.ClientSecretHash == "" {
		return client, nil
	}
	if subtleCompare(client.ClientSecretHash, hashToken(secret)) {
		return client, nil
	}
	return model.OAuthClient{}, protocol(401, "invalid_client", "invalid client")
}

func subtleCompare(left, right string) bool {
	if len(left) != len(right) {
		return false
	}
	var diff byte
	for i := 0; i < len(left); i++ {
		diff |= left[i] ^ right[i]
	}
	return diff == 0
}

func (s *TokenService) JWKS() (jwksDocument, error) {
	key, kid, _, err := s.signingMaterial()
	if err != nil {
		return jwksDocument{}, err
	}
	return jwksDocument{Keys: []jwk{{
		Kty: "RSA",
		Use: "sig",
		Alg: "RS256",
		Kid: kid,
		N:   base64.RawURLEncoding.EncodeToString(key.N.Bytes()),
		E:   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes()),
	}}}, nil
}

func (s *TokenService) signingMaterial() (*rsa.PrivateKey, string, string, error) {
	key := s.Key
	var err error
	if key == nil {
		key, err = loadPrivateKey(koplugin.Config.PrivateKeyPath)
		if err != nil {
			return nil, "", "", protocol(500, "server_error", "server error")
		}
	}
	kid := s.KeyID
	if kid == "" {
		kid = koplugin.Config.KeyID
	}
	issuer := s.Issuer
	if issuer == "" {
		issuer = koplugin.Config.Issuer
	}
	if kid == "" || issuer == "" {
		return nil, "", "", protocol(500, "server_error", "server error")
	}
	return key, kid, issuer, nil
}

func loadPrivateKey(path string) (*rsa.PrivateKey, error) {
	if path == "" {
		return nil, errors.New("missing key")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	block, _ := pem.Decode(raw)
	if block == nil {
		return nil, errors.New("invalid pem")
	}
	if key, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return key, nil
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	key, ok := parsed.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("not rsa")
	}
	return key, nil
}

type idClaims struct {
	Issuer      string `json:"iss"`
	Subject     string `json:"sub"`
	Audience    string `json:"aud"`
	IssuedAt    int64  `json:"iat"`
	ExpiresAt   int64  `json:"exp"`
	AuthVersion int    `json:"auth_version"`
}

func containsScope(scope []string, want string) bool {
	for _, item := range scope {
		if item == want {
			return true
		}
	}
	return false
}

func signRS256(key *rsa.PrivateKey, kid string, claims any) (string, error) {
	header, err := json.Marshal(map[string]string{"alg": "RS256", "typ": "JWT", "kid": kid})
	if err != nil {
		return "", err
	}
	payload, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	signingInput := base64.RawURLEncoding.EncodeToString(header) + "." + base64.RawURLEncoding.EncodeToString(payload)
	sum := sha256.Sum256([]byte(signingInput))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	if err != nil {
		return "", err
	}
	return signingInput + "." + base64.RawURLEncoding.EncodeToString(sig), nil
}
