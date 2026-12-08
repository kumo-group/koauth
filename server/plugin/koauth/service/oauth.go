package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/plugin/koauth/model"
	kreq "github.com/kumo-group/koauth/plugin/koauth/model/request"
	"github.com/kumo-group/koauth/plugin/koauth/response"
	"gorm.io/gorm"
)

const authCodeTTL = 5 * time.Minute

type OAuthService struct {
	Now func() time.Time
}

func (s *OAuthService) now() time.Time {
	if s != nil && s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

func (s *OAuthService) db(ctx context.Context) *gorm.DB {
	return global.KMA_DB.WithContext(ctx)
}

type Consent struct {
	ClientID    string    `json:"client_id"`
	AppID       uuid.UUID `json:"app_id"`
	RedirectURI string    `json:"redirect_uri"`
	Scope       []string  `json:"scope"`
	State       string    `json:"state"`
}

type IssuedCode struct {
	Code        string `json:"code"`
	State       string `json:"state"`
	RedirectURI string `json:"redirect_uri"`
}

type ConsumedCode struct {
	UserID      uuid.UUID  `json:"user_id"`
	AppID       uuid.UUID  `json:"app_id"`
	ClientID    string     `json:"client_id"`
	RedirectURI string     `json:"redirect_uri"`
	Scope       []string   `json:"scope"`
	State       string     `json:"state"`
	SessionID   *uuid.UUID `json:"-"`
}

func (s *OAuthService) AuthorizePreview(ctx context.Context, userID uuid.UUID, req kreq.AuthorizeRequest) (Consent, error) {
	consent, _, err := s.prepare(ctx, userID, req)
	return consent, err
}

func (s *OAuthService) Authorize(ctx context.Context, userID uuid.UUID, sessionID *uuid.UUID, req kreq.AuthorizeRequest) (IssuedCode, error) {
	consent, _, err := s.prepare(ctx, userID, req)
	if err != nil {
		return IssuedCode{}, err
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return IssuedCode{}, biz(response.CodeInternalError, "internal error", nil)
	}
	code := hex.EncodeToString(raw)
	now := s.now()
	row := model.AuthorizationCode{
		ID:            uuid.New(),
		CodeHash:      hashToken(code),
		UserID:        userID,
		ClientID:      consent.ClientID,
		AppID:         consent.AppID,
		RedirectURI:   consent.RedirectURI,
		Scope:         consent.Scope,
		State:         consent.State,
		CodeChallenge: req.CodeChallenge,
		ExpiresAt:     now.Add(authCodeTTL),
		SessionID:     sessionID,
		CreatedAt:     now,
	}
	if err := s.db(ctx).Create(&row).Error; err != nil {
		return IssuedCode{}, biz(response.CodeInternalError, "internal error", nil)
	}
	return IssuedCode{Code: code, State: consent.State, RedirectURI: consent.RedirectURI}, nil
}

func (s *OAuthService) prepare(ctx context.Context, userID uuid.UUID, req kreq.AuthorizeRequest) (Consent, model.OAuthClient, error) {
	if userID == uuid.Nil {
		return Consent{}, model.OAuthClient{}, biz(response.CodeInvalidCredentials, "invalid credentials", nil)
	}
	if req.ResponseType != "code" {
		return Consent{}, model.OAuthClient{}, biz(response.CodeInvalidRequest, "unsupported response type", map[string]string{"field": "response_type"})
	}
	if req.CodeChallengeMethod != "S256" || !validChallenge(req.CodeChallenge) {
		return Consent{}, model.OAuthClient{}, biz(response.CodeInvalidRequest, "invalid pkce", map[string]string{"field": "code_challenge"})
	}
	var user model.User
	if err := s.db(ctx).Where("id = ?", userID).First(&user).Error; err != nil {
		return Consent{}, model.OAuthClient{}, biz(response.CodeInvalidCredentials, "invalid credentials", nil)
	}
	if user.Status != model.UserStatusActive {
		if err := statusError(user.Status); err != nil {
			return Consent{}, model.OAuthClient{}, err
		}
	}
	client, err := s.loadClient(ctx, req.ClientID)
	if err != nil {
		return Consent{}, model.OAuthClient{}, err
	}
	if err := Service.App.CheckRedirect(client, req.RedirectURI); err != nil {
		return Consent{}, model.OAuthClient{}, err
	}
	scope := strings.Fields(req.Scope)
	if len(scope) == 0 {
		return Consent{}, model.OAuthClient{}, biz(response.CodeInvalidScope, "invalid scope", nil)
	}
	oidc, perms := splitOIDCScopes(scope)
	if len(perms) > 0 {
		if err := Service.Permission.ValidateGrant(ctx, client.AppID, perms); err != nil {
			return Consent{}, model.OAuthClient{}, biz(response.CodeInvalidScope, "invalid scope", nil)
		}
	}
	grant, err := Service.Grant.Effective(ctx, userID, client.AppID)
	if err != nil {
		return Consent{}, model.OAuthClient{}, biz(response.CodeInvalidScope, "invalid scope", nil)
	}
	for _, item := range perms {
		if !HasPermission(grant.Permissions, item) {
			return Consent{}, model.OAuthClient{}, biz(response.CodeInvalidScope, "invalid scope", nil)
		}
	}
	_ = oidc
	return Consent{
		ClientID:    client.ClientID,
		AppID:       client.AppID,
		RedirectURI: req.RedirectURI,
		Scope:       scope,
		State:       req.State,
	}, client, nil
}

func (s *OAuthService) ConsumeCode(ctx context.Context, req kreq.ConsumeCodeRequest) (ConsumedCode, error) {
	var row model.AuthorizationCode
	err := s.db(ctx).Where("code_hash = ?", hashToken(req.Code)).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ConsumedCode{}, biz(response.CodeInvalidGrant, "invalid grant", nil)
	}
	if err != nil {
		return ConsumedCode{}, biz(response.CodeInternalError, "internal error", nil)
	}
	if row.UsedAt != nil {
		return ConsumedCode{}, biz(response.CodeInvalidGrant, "invalid grant", nil)
	}
	if !s.now().Before(row.ExpiresAt) {
		return ConsumedCode{}, biz(response.CodeInvalidGrant, "invalid grant", nil)
	}
	fail := func(codeErr error) (ConsumedCode, error) {
		now := s.now()
		_ = s.db(ctx).Model(&model.AuthorizationCode{}).Where("id = ? AND used_at IS NULL", row.ID).Update("used_at", now).Error
		return ConsumedCode{}, codeErr
	}
	client, err := s.loadClient(ctx, row.ClientID)
	if err != nil {
		return fail(biz(response.CodeInvalidGrant, "invalid grant", nil))
	}
	if client.ClientID != req.ClientID {
		return fail(biz(response.CodeInvalidGrant, "invalid grant", nil))
	}
	if client.ClientSecretHash != "" {
		given := hashToken(req.ClientSecret)
		if subtle.ConstantTimeCompare([]byte(client.ClientSecretHash), []byte(given)) != 1 {
			return fail(biz(response.CodeInvalidClient, "invalid client", nil))
		}
	}
	if req.RedirectURI != row.RedirectURI {
		return fail(biz(response.CodeInvalidGrant, "invalid grant", nil))
	}
	if !validVerifier(req.CodeVerifier) || subtle.ConstantTimeCompare([]byte(s256Challenge(req.CodeVerifier)), []byte(row.CodeChallenge)) != 1 {
		return fail(biz(response.CodeInvalidGrant, "invalid grant", nil))
	}
	if _, _, err = s.prepare(ctx, row.UserID, kreq.AuthorizeRequest{
		ClientID:            row.ClientID,
		RedirectURI:         row.RedirectURI,
		ResponseType:        "code",
		Scope:               strings.Join(row.Scope, " "),
		State:               row.State,
		CodeChallenge:       row.CodeChallenge,
		CodeChallengeMethod: "S256",
	}); err != nil {
		return fail(err)
	}
	now := s.now()
	res := s.db(ctx).Model(&model.AuthorizationCode{}).Where("id = ? AND used_at IS NULL", row.ID).Update("used_at", now)
	if res.Error != nil {
		return ConsumedCode{}, biz(response.CodeInternalError, "internal error", nil)
	}
	if res.RowsAffected != 1 {
		return ConsumedCode{}, biz(response.CodeInvalidGrant, "invalid grant", nil)
	}
	return ConsumedCode{
		UserID:      row.UserID,
		AppID:       row.AppID,
		ClientID:    row.ClientID,
		RedirectURI: row.RedirectURI,
		Scope:       row.Scope,
		State:       row.State,
		SessionID:   row.SessionID,
	}, nil
}

func (s *OAuthService) loadClient(ctx context.Context, clientID string) (model.OAuthClient, error) {
	var client model.OAuthClient
	err := s.db(ctx).Where("client_id = ?", clientID).First(&client).Error
	if err != nil {
		return model.OAuthClient{}, biz(response.CodeInvalidClient, "invalid client", nil)
	}
	if client.Status != model.ClientStatusActive {
		return model.OAuthClient{}, biz(response.CodeInvalidClient, "invalid client", nil)
	}
	var app model.App
	if err := s.db(ctx).Where("id = ?", client.AppID).First(&app).Error; err != nil {
		return model.OAuthClient{}, biz(response.CodeInvalidClient, "invalid client", nil)
	}
	if app.Status != model.AppStatusActive {
		return model.OAuthClient{}, biz(response.CodeAppDisabled, "app disabled", nil)
	}
	return client, nil
}

func validChallenge(value string) bool {
	raw, err := base64.RawURLEncoding.DecodeString(value)
	return err == nil && len(raw) == sha256.Size
}

func validVerifier(value string) bool {
	if len(value) < 43 || len(value) > 128 {
		return false
	}
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z':
		case r >= 'A' && r <= 'Z':
		case r >= '0' && r <= '9':
		case r == '-' || r == '.' || r == '_' || r == '~':
		default:
			return false
		}
	}
	return true
}

func splitOIDCScopes(scope []string) (oidc []string, perms []string) {
	for _, item := range scope {
		switch item {
		case "openid", "profile", "email":
			oidc = append(oidc, item)
		default:
			perms = append(perms, item)
		}
	}
	return oidc, perms
}

func s256Challenge(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}
