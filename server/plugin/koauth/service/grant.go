package service

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/plugin/koauth/model"
	kreq "github.com/kumo-group/koauth/plugin/koauth/model/request"
	"github.com/kumo-group/koauth/plugin/koauth/response"
	"gorm.io/gorm"
)

type GrantService struct {
	Now func() time.Time
}

func (s *GrantService) now() time.Time {
	if s != nil && s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

func (s *GrantService) db(ctx context.Context) *gorm.DB {
	return global.KMA_DB.WithContext(ctx)
}

type grantSnapshot struct {
	Permissions []string       `json:"permissions"`
	Attributes  map[string]any `json:"attributes"`
	Quota       map[string]any `json:"quota"`
	Status      string         `json:"status"`
	ExpiresAt   *time.Time     `json:"expires_at"`
}

func snapshot(row model.Grant) string {
	raw, _ := json.Marshal(grantSnapshot{
		Permissions: row.Permissions,
		Attributes:  row.Attributes,
		Quota:       row.Quota,
		Status:      row.Status,
		ExpiresAt:   row.ExpiresAt,
	})
	return string(raw)
}

func cloneMap(in map[string]any) map[string]any {
	if in == nil {
		return map[string]any{}
	}
	out := make(map[string]any, len(in))
	for key, value := range in {
		out[key] = value
	}
	return out
}

func (s *GrantService) Set(ctx context.Context, operatorID string, userID, appID uuid.UUID, req kreq.SetGrantRequest) (model.Grant, error) {
	if operatorID == "" || operatorID == "0" {
		return model.Grant{}, fieldError("operator", "operator required")
	}
	if len(req.Permissions) == 0 {
		return model.Grant{}, fieldError("permissions", "permissions required")
	}
	var saved model.Grant
	err := s.db(ctx).Transaction(func(tx *gorm.DB) error {
		var user model.User
		if err := tx.Where("id = ?", userID).First(&user).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fieldError("user_id", "user not found")
			}
			return biz(response.CodeInternalError, "internal error", nil)
		}
		if user.Status != model.UserStatusActive {
			if err := statusError(user.Status); err != nil {
				return err
			}
			return fieldError("user_id", "user is not active")
		}
		var app model.App
		if err := tx.Where("id = ?", appID).First(&app).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fieldError("app_id", "app not found")
			}
			return biz(response.CodeInternalError, "internal error", nil)
		}
		if app.Status != model.AppStatusActive {
			return biz(response.CodeAppDisabled, "app disabled", nil)
		}
		if err := Service.Permission.ValidateGrant(ctx, appID, req.Permissions); err != nil {
			return err
		}
		var existing model.Grant
		err := tx.Where("user_id = ? AND app_id = ?", userID, appID).First(&existing).Error
		missing := errors.Is(err, gorm.ErrRecordNotFound)
		if err != nil && !missing {
			return biz(response.CodeInternalError, "internal error", nil)
		}
		now := s.now()
		action := model.GrantActionUpdate
		before := ""
		if missing || existing.Status == model.GrantStatusRevoked {
			action = model.GrantActionGrant
		}
		if !missing {
			before = snapshot(existing)
		}
		saved = model.Grant{
			UserID:      userID,
			AppID:       appID,
			Permissions: append([]string(nil), req.Permissions...),
			Attributes:  cloneMap(req.Attributes),
			Quota:       cloneMap(req.Quota),
			Status:      model.GrantStatusActive,
			ExpiresAt:   req.ExpiresAt,
			CreatedBy:   operatorID,
			UpdatedAt:   now,
		}
		if missing {
			saved.ID = uuid.New()
			saved.CreatedAt = now
			if err := tx.Create(&saved).Error; err != nil {
				return biz(response.CodeInternalError, "internal error", nil)
			}
		} else {
			saved.ID = existing.ID
			saved.CreatedAt = existing.CreatedAt
			if err := tx.Model(&saved).Select("Permissions", "Attributes", "Quota", "Status", "ExpiresAt", "CreatedBy", "UpdatedAt").Updates(&saved).Error; err != nil {
				return biz(response.CodeInternalError, "internal error", nil)
			}
		}
		audit := model.GrantAudit{
			UserID:     userID,
			AppID:      appID,
			Action:     action,
			BeforeData: before,
			AfterData:  snapshot(saved),
			OperatorID: operatorID,
			CreatedAt:  now,
		}
		return tx.Create(&audit).Error
	})
	if err != nil {
		return model.Grant{}, err
	}
	return saved, nil
}

func (s *GrantService) ListByUser(ctx context.Context, userID uuid.UUID) ([]model.Grant, error) {
	var user model.User
	if err := s.db(ctx).Where("id = ?", userID).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fieldError("user_id", "user not found")
		}
		return nil, biz(response.CodeInternalError, "internal error", nil)
	}
	var rows []model.Grant
	if err := s.db(ctx).Where("user_id = ?", userID).Order("created_at asc").Find(&rows).Error; err != nil {
		return nil, biz(response.CodeInternalError, "internal error", nil)
	}
	return rows, nil
}

func (s *GrantService) Revoke(ctx context.Context, operatorID string, userID, appID uuid.UUID) (model.Grant, error) {
	if operatorID == "" || operatorID == "0" {
		return model.Grant{}, fieldError("operator", "operator required")
	}
	var saved model.Grant
	err := s.db(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ? AND app_id = ?", userID, appID).First(&saved).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fieldError("app_id", "grant not found")
			}
			return biz(response.CodeInternalError, "internal error", nil)
		}
		if saved.Status == model.GrantStatusRevoked {
			return fieldError("status", "grant already revoked")
		}
		before := snapshot(saved)
		now := s.now()
		saved.Status = model.GrantStatusRevoked
		saved.UpdatedAt = now
		if err := tx.Model(&model.Grant{}).Where("id = ?", saved.ID).Updates(map[string]any{
			"status":     model.GrantStatusRevoked,
			"updated_at": now,
		}).Error; err != nil {
			return biz(response.CodeInternalError, "internal error", nil)
		}
		return tx.Create(&model.GrantAudit{
			UserID:     userID,
			AppID:      appID,
			Action:     model.GrantActionRevoke,
			BeforeData: before,
			AfterData:  snapshot(saved),
			OperatorID: operatorID,
			CreatedAt:  now,
		}).Error
	})
	if err != nil {
		return model.Grant{}, err
	}
	return saved, nil
}

func (s *GrantService) Effective(ctx context.Context, userID, appID uuid.UUID) (model.Grant, error) {
	var user model.User
	if err := s.db(ctx).Where("id = ?", userID).First(&user).Error; err != nil {
		return model.Grant{}, fieldError("user_id", "user not found")
	}
	if user.Status != model.UserStatusActive {
		if err := statusError(user.Status); err != nil {
			return model.Grant{}, err
		}
	}
	var app model.App
	if err := s.db(ctx).Where("id = ?", appID).First(&app).Error; err != nil {
		return model.Grant{}, fieldError("app_id", "app not found")
	}
	if app.Status != model.AppStatusActive {
		return model.Grant{}, biz(response.CodeAppDisabled, "app disabled", nil)
	}
	var grant model.Grant
	if err := s.db(ctx).Where("user_id = ? AND app_id = ?", userID, appID).First(&grant).Error; err != nil {
		return model.Grant{}, fieldError("app_id", "grant not found")
	}
	if grant.Status != model.GrantStatusActive {
		return model.Grant{}, biz(response.CodePermissionDenied, "grant revoked", nil)
	}
	if grant.ExpiresAt != nil && !s.now().Before(*grant.ExpiresAt) {
		return model.Grant{}, biz(response.CodeGrantExpired, "grant expired", nil)
	}
	return grant, nil
}
