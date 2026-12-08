package service

import (
	"context"
	"errors"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/plugin/koauth/model"
	"github.com/kumo-group/koauth/plugin/koauth/response"
	"gorm.io/gorm"
)

var (
	permissionCodePattern = regexp.MustCompile(`^[a-z][a-z0-9_-]*(?::[a-z][a-z0-9_-]*)+$`)
	namespaceWildPattern  = regexp.MustCompile(`^[a-z][a-z0-9_-]*:\*$`)
)

type PermissionService struct {
	Now func() time.Time
}

func (s *PermissionService) now() time.Time {
	if s != nil && s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

func (s *PermissionService) db(ctx context.Context) *gorm.DB {
	return global.KMA_DB.WithContext(ctx)
}

func (s *PermissionService) Register(ctx context.Context, appID uuid.UUID, code, name, description string) (model.Permission, error) {
	if _, err := Service.App.Get(ctx, appID); err != nil {
		return model.Permission{}, err
	}
	if !permissionCodePattern.MatchString(code) {
		return model.Permission{}, fieldError("code", "invalid permission code")
	}
	if strings.TrimSpace(name) == "" {
		return model.Permission{}, fieldError("name", "name required")
	}
	now := s.now()
	row := model.Permission{
		ID:          uuid.New(),
		AppID:       appID,
		Code:        code,
		Name:        strings.TrimSpace(name),
		Description: description,
		Status:      model.PermissionStatusActive,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.db(ctx).Create(&row).Error; err != nil {
		return model.Permission{}, fieldError("code", "permission code already exists")
	}
	return row, nil
}

func (s *PermissionService) List(ctx context.Context, appID uuid.UUID) ([]model.Permission, error) {
	if _, err := Service.App.Get(ctx, appID); err != nil {
		return nil, err
	}
	var rows []model.Permission
	err := s.db(ctx).Where("app_id = ?", appID).Order("code asc").Find(&rows).Error
	if err != nil {
		return nil, biz(response.CodeInternalError, "internal error", nil)
	}
	return rows, nil
}

func (s *PermissionService) Update(ctx context.Context, appID uuid.UUID, code, name, description string) (model.Permission, error) {
	if strings.TrimSpace(name) == "" {
		return model.Permission{}, fieldError("name", "name required")
	}
	row, err := s.find(ctx, appID, code)
	if err != nil {
		return model.Permission{}, err
	}
	now := s.now()
	if err := s.db(ctx).Model(&model.Permission{}).Where("id = ?", row.ID).Updates(map[string]any{
		"name":        strings.TrimSpace(name),
		"description": description,
		"updated_at":  now,
	}).Error; err != nil {
		return model.Permission{}, biz(response.CodeInternalError, "internal error", nil)
	}
	row.Name = strings.TrimSpace(name)
	row.Description = description
	row.UpdatedAt = now
	return row, nil
}

func (s *PermissionService) Disable(ctx context.Context, appID uuid.UUID, code string) (model.Permission, error) {
	row, err := s.find(ctx, appID, code)
	if err != nil {
		return model.Permission{}, err
	}
	if row.Status == model.PermissionStatusDisabled {
		return model.Permission{}, fieldError("code", "permission already disabled")
	}
	now := s.now()
	if err := s.db(ctx).Model(&model.Permission{}).Where("id = ?", row.ID).Updates(map[string]any{
		"status":     model.PermissionStatusDisabled,
		"updated_at": now,
	}).Error; err != nil {
		return model.Permission{}, biz(response.CodeInternalError, "internal error", nil)
	}
	row.Status = model.PermissionStatusDisabled
	row.UpdatedAt = now
	return row, nil
}

func (s *PermissionService) find(ctx context.Context, appID uuid.UUID, code string) (model.Permission, error) {
	var row model.Permission
	err := s.db(ctx).Where("app_id = ? AND code = ?", appID, code).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.Permission{}, fieldError("code", "permission not found")
	}
	if err != nil {
		return model.Permission{}, biz(response.CodeInternalError, "internal error", nil)
	}
	return row, nil
}

func (s *PermissionService) ValidateGrant(ctx context.Context, appID uuid.UUID, permissions []string) error {
	_, err := s.Resolve(ctx, appID, permissions)
	return err
}

func (s *PermissionService) Resolve(ctx context.Context, appID uuid.UUID, permissions []string) ([]string, error) {
	rows, err := s.List(ctx, appID)
	if err != nil {
		return nil, err
	}
	active := make([]string, 0, len(rows))
	known := map[string]string{}
	for _, row := range rows {
		known[row.Code] = row.Status
		if row.Status == model.PermissionStatusActive {
			active = append(active, row.Code)
		}
	}
	out := make([]string, 0)
	seen := map[string]struct{}{}
	for _, expression := range permissions {
		matched, err := expandExpression(expression, known, active)
		if err != nil {
			return nil, err
		}
		for _, code := range matched {
			if _, ok := seen[code]; ok {
				continue
			}
			seen[code] = struct{}{}
			out = append(out, code)
		}
	}
	sort.Strings(out)
	return out, nil
}

func expandExpression(expression string, known map[string]string, active []string) ([]string, error) {
	if expression == "*" {
		if len(active) == 0 {
			return nil, fieldError("permissions", "permission not matched")
		}
		return append([]string(nil), active...), nil
	}
	if namespaceWildPattern.MatchString(expression) {
		prefix := strings.TrimSuffix(expression, "*")
		matched := make([]string, 0)
		for _, code := range active {
			if strings.HasPrefix(code, prefix) {
				matched = append(matched, code)
			}
		}
		if len(matched) == 0 {
			return nil, fieldError("permissions", "permission not matched")
		}
		return matched, nil
	}
	if !permissionCodePattern.MatchString(expression) {
		return nil, fieldError("permissions", "invalid permission code")
	}
	status, ok := known[expression]
	if !ok || status != model.PermissionStatusActive {
		return nil, fieldError("permissions", "permission not matched")
	}
	return []string{expression}, nil
}

func HasPermission(granted []string, requested string) bool {
	for _, expression := range granted {
		if expression == requested || expression == "*" {
			return true
		}
		if namespaceWildPattern.MatchString(expression) {
			prefix := strings.TrimSuffix(expression, "*")
			if strings.HasPrefix(requested, prefix) {
				return true
			}
		}
	}
	return false
}
