package service

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/plugin/koauth/model"
	kreq "github.com/kumo-group/koauth/plugin/koauth/model/request"
	"github.com/kumo-group/koauth/plugin/koauth/response"
	"gorm.io/gorm"
)

type AppService struct {
	Now func() time.Time
}

func (s *AppService) now() time.Time {
	if s != nil && s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

func (s *AppService) db(ctx context.Context) *gorm.DB {
	return global.KMA_DB.WithContext(ctx)
}

func randomPrefixed(prefix string) (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return prefix + hex.EncodeToString(buf), nil
}

func (s *AppService) Create(ctx context.Context, req kreq.CreateAppRequest) (model.App, error) {
	if strings.TrimSpace(req.Name) == "" {
		return model.App{}, fieldError("name", "name required")
	}
	key, err := randomPrefixed("app_")
	if err != nil {
		return model.App{}, biz(response.CodeInternalError, "internal error", nil)
	}
	now := s.now()
	app := model.App{
		ID:          uuid.New(),
		AppKey:      key,
		Name:        strings.TrimSpace(req.Name),
		Description: req.Description,
		Status:      model.AppStatusActive,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.db(ctx).Create(&app).Error; err != nil {
		return model.App{}, biz(response.CodeInternalError, "internal error", nil)
	}
	return app, nil
}

type AppPage struct {
	Page     int         `json:"page"`
	PageSize int         `json:"pageSize"`
	Total    int64       `json:"total"`
	List     []model.App `json:"list"`
}

func (s *AppService) List(ctx context.Context, info kreq.AppSearch) (AppPage, error) {
	if info.Page <= 0 {
		info.Page = 1
	}
	if info.PageSize <= 0 {
		info.PageSize = 10
	}
	limit, offset := info.LimitOffset()
	db := s.db(ctx).Model(&model.App{})
	if info.Keyword != "" {
		like := "%" + info.Keyword + "%"
		db = db.Where("name LIKE ? OR app_key LIKE ?", like, like)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return AppPage{}, biz(response.CodeInternalError, "internal error", nil)
	}
	var rows []model.App
	if err := db.Order("created_at desc").Limit(limit).Offset(offset).Find(&rows).Error; err != nil {
		return AppPage{}, biz(response.CodeInternalError, "internal error", nil)
	}
	return AppPage{Page: info.Page, PageSize: limit, Total: total, List: rows}, nil
}

func (s *AppService) Get(ctx context.Context, id uuid.UUID) (model.App, error) {
	var app model.App
	err := s.db(ctx).Where("id = ?", id).First(&app).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.App{}, fieldError("id", "app not found")
	}
	if err != nil {
		return model.App{}, biz(response.CodeInternalError, "internal error", nil)
	}
	return app, nil
}

func (s *AppService) Update(ctx context.Context, id uuid.UUID, req kreq.UpdateAppRequest) (model.App, error) {
	if strings.TrimSpace(req.Name) == "" {
		return model.App{}, fieldError("name", "name required")
	}
	now := s.now()
	res := s.db(ctx).Model(&model.App{}).Where("id = ?", id).Updates(map[string]any{
		"name":        strings.TrimSpace(req.Name),
		"description": req.Description,
		"updated_at":  now,
	})
	if res.Error != nil {
		return model.App{}, biz(response.CodeInternalError, "internal error", nil)
	}
	if res.RowsAffected == 0 {
		return model.App{}, fieldError("id", "app not found")
	}
	return s.Get(ctx, id)
}

func (s *AppService) Disable(ctx context.Context, id uuid.UUID) (model.App, error) {
	return s.setStatus(ctx, id, model.AppStatusActive, model.AppStatusDisabled)
}

func (s *AppService) Enable(ctx context.Context, id uuid.UUID) (model.App, error) {
	return s.setStatus(ctx, id, model.AppStatusDisabled, model.AppStatusActive)
}

func (s *AppService) setStatus(ctx context.Context, id uuid.UUID, from, to string) (model.App, error) {
	app, err := s.Get(ctx, id)
	if err != nil {
		return model.App{}, err
	}
	if app.Status != from {
		return model.App{}, fieldError("status", "invalid status transition")
	}
	now := s.now()
	if err := s.db(ctx).Model(&model.App{}).Where("id = ?", id).Updates(map[string]any{
		"status":     to,
		"updated_at": now,
	}).Error; err != nil {
		return model.App{}, biz(response.CodeInternalError, "internal error", nil)
	}
	app.Status = to
	app.UpdatedAt = now
	return app, nil
}

func (s *AppService) CreateClient(ctx context.Context, appID uuid.UUID, req kreq.CreateClientRequest) (model.OAuthClientCreated, error) {
	if _, err := s.Get(ctx, appID); err != nil {
		return model.OAuthClientCreated{}, err
	}
	if err := validateClientConfig(req.RedirectURIs, req.GrantTypes); err != nil {
		return model.OAuthClientCreated{}, err
	}
	clientID, err := randomPrefixed("client_")
	if err != nil {
		return model.OAuthClientCreated{}, biz(response.CodeInternalError, "internal error", nil)
	}
	var secret string
	var secretHash string
	if req.Confidential {
		secret, err = randomPrefixed("")
		if err != nil {
			return model.OAuthClientCreated{}, biz(response.CodeInternalError, "internal error", nil)
		}
		secretHash = hashToken(secret)
	}
	now := s.now()
	row := model.OAuthClient{
		ID:               uuid.New(),
		ClientID:         clientID,
		ClientSecretHash: secretHash,
		AppID:            appID,
		RedirectURIs:     append([]string(nil), req.RedirectURIs...),
		GrantTypes:       append([]string(nil), req.GrantTypes...),
		Status:           model.ClientStatusActive,
		CreatedAt:        now,
		UpdatedAt:        now,
	}
	if err := s.db(ctx).Create(&row).Error; err != nil {
		return model.OAuthClientCreated{}, biz(response.CodeInternalError, "internal error", nil)
	}
	return model.OAuthClientCreated{OAuthClient: row, ClientSecret: secret}, nil
}

func (s *AppService) ListClients(ctx context.Context, appID uuid.UUID) ([]model.OAuthClient, error) {
	if _, err := s.Get(ctx, appID); err != nil {
		return nil, err
	}
	var rows []model.OAuthClient
	err := s.db(ctx).Where("app_id = ?", appID).Order("created_at asc").Find(&rows).Error
	if err != nil {
		return nil, biz(response.CodeInternalError, "internal error", nil)
	}
	return rows, nil
}

func (s *AppService) UpdateClient(ctx context.Context, appID uuid.UUID, clientID string, req kreq.UpdateClientRequest) (model.OAuthClient, error) {
	if err := validateClientConfig(req.RedirectURIs, req.GrantTypes); err != nil {
		return model.OAuthClient{}, err
	}
	row, err := s.clientInApp(ctx, appID, clientID)
	if err != nil {
		return model.OAuthClient{}, err
	}
	now := s.now()
	row.RedirectURIs = append([]string(nil), req.RedirectURIs...)
	row.GrantTypes = append([]string(nil), req.GrantTypes...)
	row.UpdatedAt = now
	if err := s.db(ctx).Model(&row).Select("RedirectURIs", "GrantTypes", "UpdatedAt").Updates(&row).Error; err != nil {
		return model.OAuthClient{}, biz(response.CodeInternalError, "internal error", nil)
	}
	return row, nil
}

func (s *AppService) DisableClient(ctx context.Context, appID uuid.UUID, clientID string) (model.OAuthClient, error) {
	return s.setClientStatus(ctx, appID, clientID, model.ClientStatusActive, model.ClientStatusDisabled)
}

func (s *AppService) EnableClient(ctx context.Context, appID uuid.UUID, clientID string) (model.OAuthClient, error) {
	return s.setClientStatus(ctx, appID, clientID, model.ClientStatusDisabled, model.ClientStatusActive)
}

func (s *AppService) setClientStatus(ctx context.Context, appID uuid.UUID, clientID, from, to string) (model.OAuthClient, error) {
	row, err := s.clientInApp(ctx, appID, clientID)
	if err != nil {
		return model.OAuthClient{}, err
	}
	if row.Status != from {
		return model.OAuthClient{}, fieldError("status", "invalid status transition")
	}
	now := s.now()
	if err := s.db(ctx).Model(&model.OAuthClient{}).Where("id = ?", row.ID).Updates(map[string]any{
		"status":     to,
		"updated_at": now,
	}).Error; err != nil {
		return model.OAuthClient{}, biz(response.CodeInternalError, "internal error", nil)
	}
	row.Status = to
	row.UpdatedAt = now
	return row, nil
}

func (s *AppService) clientInApp(ctx context.Context, appID uuid.UUID, clientID string) (model.OAuthClient, error) {
	if _, err := s.Get(ctx, appID); err != nil {
		return model.OAuthClient{}, err
	}
	var row model.OAuthClient
	err := s.db(ctx).Where("app_id = ? AND client_id = ?", appID, clientID).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.OAuthClient{}, fieldError("client_id", "client not found")
	}
	if err != nil {
		return model.OAuthClient{}, biz(response.CodeInternalError, "internal error", nil)
	}
	return row, nil
}

func (s *AppService) Authenticate(db *gorm.DB, clientID, secret string) (model.App, model.OAuthClient, error) {
	var client model.OAuthClient
	err := db.Where("client_id = ?", clientID).First(&client).Error
	stored := hashToken("missing-client")
	if err == nil && client.ClientSecretHash != "" {
		stored = client.ClientSecretHash
	}
	given := hashToken(secret)
	if subtle.ConstantTimeCompare([]byte(stored), []byte(given)) != 1 || err != nil || client.ClientSecretHash == "" {
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return model.App{}, model.OAuthClient{}, biz(response.CodeInternalError, "internal error", nil)
		}
		return model.App{}, model.OAuthClient{}, biz(response.CodeInvalidClient, "invalid client", nil)
	}
	if client.Status != model.ClientStatusActive {
		return model.App{}, model.OAuthClient{}, biz(response.CodeInvalidClient, "invalid client", nil)
	}
	var app model.App
	if err := db.Where("id = ?", client.AppID).First(&app).Error; err != nil {
		return model.App{}, model.OAuthClient{}, biz(response.CodeInvalidClient, "invalid client", nil)
	}
	if app.Status != model.AppStatusActive {
		return model.App{}, model.OAuthClient{}, biz(response.CodeAppDisabled, "app disabled", nil)
	}
	return app, client, nil
}

func (s *AppService) CheckRedirect(client model.OAuthClient, raw string) error {
	if !exactRedirect(client.RedirectURIs, raw) {
		return fieldError("redirect_uri", "redirect uri rejected")
	}
	return nil
}

func validateClientConfig(uris, grants []string) error {
	if len(uris) == 0 {
		return fieldError("redirect_uris", "redirect uri required")
	}
	seenURI := map[string]struct{}{}
	for _, raw := range uris {
		if !allowedRedirect(raw) {
			return fieldError("redirect_uris", "redirect uri rejected")
		}
		if _, ok := seenURI[raw]; ok {
			return fieldError("redirect_uris", "duplicate redirect uri")
		}
		seenURI[raw] = struct{}{}
	}
	if len(grants) == 0 {
		return fieldError("grant_types", "grant type required")
	}
	seenGrant := map[string]struct{}{}
	for _, grant := range grants {
		if grant != model.GrantTypeAuthorizationCode && grant != model.GrantTypeRefreshToken {
			return fieldError("grant_types", "grant type rejected")
		}
		if _, ok := seenGrant[grant]; ok {
			return fieldError("grant_types", "duplicate grant type")
		}
		seenGrant[grant] = struct{}{}
	}
	return nil
}

func allowedRedirect(raw string) bool {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" || parsed.Fragment != "" {
		return false
	}
	if parsed.Scheme == "https" {
		return true
	}
	host := parsed.Hostname()
	return parsed.Scheme == "http" && (host == "localhost" || host == "127.0.0.1")
}

func exactRedirect(allowed []string, raw string) bool {
	if !allowedRedirect(raw) {
		return false
	}
	for _, item := range allowed {
		if item == raw {
			return true
		}
	}
	return false
}
