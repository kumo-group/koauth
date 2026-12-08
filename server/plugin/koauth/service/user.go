package service

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/pkg/hashutil"
	"github.com/kumo-group/koauth/plugin/koauth/model"
	kreq "github.com/kumo-group/koauth/plugin/koauth/model/request"
	"github.com/kumo-group/koauth/plugin/koauth/response"
	"gorm.io/gorm"
)

type UserService struct {
	Email   *EmailService
	Session *SessionService
	Now     func() time.Time
}

func (s *UserService) now() time.Time {
	if s != nil && s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

func (s *UserService) db(ctx context.Context) *gorm.DB {
	return global.KMA_DB.WithContext(ctx)
}

func statusError(status int) error {
	switch status {
	case model.UserStatusPending:
		return biz(response.CodeUserPending, "user pending", nil)
	case model.UserStatusRejected:
		return biz(response.CodeUserRejected, "user rejected", nil)
	case model.UserStatusDisabled:
		return biz(response.CodeUserDisabled, "user disabled", nil)
	default:
		return nil
	}
}

func (s *UserService) findByEmail(db *gorm.DB, email string) (model.User, error) {
	var user model.User
	err := db.Where("email = ?", email).First(&user).Error
	return user, err
}

func (s *UserService) SendRegisterCode(ctx context.Context, email string) error {
	email = NormalizeEmail(email)
	if !validEmail(email) {
		return fieldError("email", "invalid email")
	}
	db := s.db(ctx)
	_, err := s.findByEmail(db, email)
	if err == nil {
		return fieldError("email", "email already registered")
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return biz(response.CodeInternalError, "internal error", nil)
	}
	return s.Email.Send(db, email, model.EmailPurposeRegister)
}

func (s *UserService) SendResetCode(ctx context.Context, email string) error {
	email = NormalizeEmail(email)
	if !validEmail(email) {
		return fieldError("email", "invalid email")
	}
	user, err := s.findByEmail(s.db(ctx), email)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return biz(response.CodeInvalidCredentials, "invalid credentials", nil)
	}
	if err != nil {
		return biz(response.CodeInternalError, "internal error", nil)
	}
	if err := statusError(user.Status); err != nil {
		return err
	}
	return s.Email.Send(s.db(ctx), email, model.EmailPurposeReset)
}

func (s *UserService) Register(ctx context.Context, req kreq.RegisterRequest) (model.PublicUser, error) {
	email := NormalizeEmail(req.Email)
	if !validEmail(email) {
		return model.PublicUser{}, fieldError("email", "invalid email")
	}
	if req.DisplayName == "" {
		return model.PublicUser{}, fieldError("display_name", "display name required")
	}
	if !validPassword(req.Password) {
		return model.PublicUser{}, fieldError("password", "password too short")
	}
	var created model.User
	err := s.db(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.Email.Consume(tx, email, model.EmailPurposeRegister, req.Code); err != nil {
			return err
		}
		now := s.now()
		created = model.User{
			ID:              uuid.New(),
			Email:           email,
			EmailVerifiedAt: &now,
			PasswordHash:    hashutil.BcryptHash(req.Password),
			DisplayName:     req.DisplayName,
			Status:          model.UserStatusPending,
			AuthVersion:     1,
			CreatedAt:       now,
			UpdatedAt:       now,
		}
		if err := tx.Create(&created).Error; err != nil {
			return fieldError("email", "email already registered")
		}
		return nil
	})
	if err != nil {
		return model.PublicUser{}, err
	}
	return created.Public(), nil
}

type LoginResult struct {
	Token string           `json:"token"`
	User  model.PublicUser `json:"user"`
}

func (s *UserService) Login(ctx context.Context, email, password string) (LoginResult, error) {
	email = NormalizeEmail(email)
	db := s.db(ctx)
	user, err := s.findByEmail(db, email)
	if errors.Is(err, gorm.ErrRecordNotFound) || !hashutil.BcryptCheck(password, user.PasswordHash) {
		return LoginResult{}, biz(response.CodeInvalidCredentials, "invalid credentials", nil)
	}
	if err != nil {
		return LoginResult{}, biz(response.CodeInternalError, "internal error", nil)
	}
	if err := statusError(user.Status); err != nil {
		return LoginResult{}, err
	}
	now := s.now()
	var token string
	err = db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.User{}).Where("id = ?", user.ID).Update("last_login_at", now).Error; err != nil {
			return err
		}
		token, err = s.Session.Issue(tx, user)
		return err
	})
	if err != nil {
		var be *Error
		if errors.As(err, &be) {
			return LoginResult{}, be
		}
		return LoginResult{}, biz(response.CodeInternalError, "internal error", nil)
	}
	user.LastLoginAt = &now
	return LoginResult{Token: token, User: user.Public()}, nil
}

func (s *UserService) Me(ctx context.Context, userID uuid.UUID) (model.PublicUser, error) {
	var user model.User
	err := s.db(ctx).Where("id = ?", userID).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.PublicUser{}, biz(response.CodeInvalidCredentials, "invalid credentials", nil)
	}
	if err != nil {
		return model.PublicUser{}, biz(response.CodeInternalError, "internal error", nil)
	}
	return user.Public(), nil
}

func (s *UserService) UpdateProfile(ctx context.Context, userID uuid.UUID, req kreq.UpdateProfileRequest) (model.PublicUser, error) {
	if req.DisplayName == "" {
		return model.PublicUser{}, fieldError("display_name", "display name required")
	}
	now := s.now()
	err := s.db(ctx).Model(&model.User{}).Where("id = ?", userID).Updates(map[string]any{
		"display_name": req.DisplayName,
		"avatar_url":   req.AvatarURL,
		"phone":        req.Phone,
		"updated_at":   now,
	}).Error
	if err != nil {
		return model.PublicUser{}, biz(response.CodeInternalError, "internal error", nil)
	}
	return s.Me(ctx, userID)
}

func (s *UserService) ChangePassword(ctx context.Context, userID uuid.UUID, current, next string) error {
	if !validPassword(next) {
		return fieldError("password", "password too short")
	}
	return s.db(ctx).Transaction(func(tx *gorm.DB) error {
		var user model.User
		if err := tx.Where("id = ?", userID).First(&user).Error; err != nil {
			return biz(response.CodeInvalidCredentials, "invalid credentials", nil)
		}
		if !hashutil.BcryptCheck(current, user.PasswordHash) {
			return biz(response.CodeInvalidCredentials, "invalid credentials", nil)
		}
		return s.rotatePassword(tx, &user, next)
	})
}

func (s *UserService) ResetPassword(ctx context.Context, req kreq.ResetPasswordRequest) error {
	email := NormalizeEmail(req.Email)
	if !validPassword(req.Password) {
		return fieldError("password", "password too short")
	}
	return s.db(ctx).Transaction(func(tx *gorm.DB) error {
		user, err := s.findByEmail(tx, email)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return biz(response.CodeInvalidCredentials, "invalid credentials", nil)
		}
		if err != nil {
			return biz(response.CodeInternalError, "internal error", nil)
		}
		if err := statusError(user.Status); err != nil {
			return err
		}
		if err := s.Email.Consume(tx, email, model.EmailPurposeReset, req.Code); err != nil {
			return err
		}
		return s.rotatePassword(tx, &user, req.Password)
	})
}

func (s *UserService) rotatePassword(tx *gorm.DB, user *model.User, password string) error {
	now := s.now()
	nextVersion := user.AuthVersion + 1
	err := tx.Model(&model.User{}).Where("id = ?", user.ID).Updates(map[string]any{
		"password_hash": hashutil.BcryptHash(password),
		"auth_version":  nextVersion,
		"updated_at":    now,
	}).Error
	if err != nil {
		return biz(response.CodeInternalError, "internal error", nil)
	}
	user.AuthVersion = nextVersion
	return s.Session.RevokeAll(tx, user.ID)
}

func (s *UserService) Logout(ctx context.Context, sessionID uuid.UUID) error {
	if err := s.Session.Revoke(s.db(ctx), sessionID); err != nil {
		return err
	}
	if err := Service.Token.RevokeSession(ctx, sessionID); err != nil {
		return biz(response.CodeInternalError, "internal error", nil)
	}
	return nil
}

type PageResult struct {
	Page     int                `json:"page"`
	PageSize int                `json:"pageSize"`
	Total    int64              `json:"total"`
	List     []model.PublicUser `json:"list"`
}

func (s *UserService) List(ctx context.Context, info kreq.UserSearch) (PageResult, error) {
	if info.Page <= 0 {
		info.Page = 1
	}
	if info.PageSize <= 0 {
		info.PageSize = 10
	}
	limit, offset := info.LimitOffset()
	db := s.db(ctx).Model(&model.User{})
	if info.Keyword != "" {
		like := "%" + info.Keyword + "%"
		db = db.Where("email LIKE ? OR display_name LIKE ?", like, like)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return PageResult{}, biz(response.CodeInternalError, "internal error", nil)
	}
	var rows []model.User
	if err := db.Order("created_at desc").Limit(limit).Offset(offset).Find(&rows).Error; err != nil {
		return PageResult{}, biz(response.CodeInternalError, "internal error", nil)
	}
	list := make([]model.PublicUser, 0, len(rows))
	for _, row := range rows {
		list = append(list, row.Public())
	}
	return PageResult{Page: info.Page, PageSize: limit, Total: total, List: list}, nil
}

func (s *UserService) Get(ctx context.Context, id uuid.UUID) (model.PublicUser, error) {
	var user model.User
	err := s.db(ctx).Where("id = ?", id).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.PublicUser{}, fieldError("user_id", "user not found")
	}
	if err != nil {
		return model.PublicUser{}, biz(response.CodeInternalError, "internal error", nil)
	}
	return user.Public(), nil
}

func (s *UserService) Audit(ctx context.Context, operatorID string, req kreq.AuditRequest) (model.PublicUser, error) {
	if operatorID == "" || operatorID == "0" {
		return model.PublicUser{}, fieldError("operator", "operator required")
	}
	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		return model.PublicUser{}, fieldError("user_id", "invalid user id")
	}
	var next int
	switch req.Action {
	case "approve":
		next = model.UserStatusActive
	case "reject":
		next = model.UserStatusRejected
	default:
		return model.PublicUser{}, fieldError("action", "invalid action")
	}
	user, err := s.transition(ctx, userID, operatorID, req.Action, req.Remark, func(status int) (int, bool) {
		if req.Action == "approve" && (status == model.UserStatusPending || status == model.UserStatusRejected) {
			return next, true
		}
		if req.Action == "reject" && status == model.UserStatusPending {
			return next, true
		}
		return 0, false
	})
	return user, err
}

func (s *UserService) Disable(ctx context.Context, operatorID string, userID uuid.UUID) (model.PublicUser, error) {
	return s.transition(ctx, userID, operatorID, "disable", "", func(status int) (int, bool) {
		if status == model.UserStatusActive {
			return model.UserStatusDisabled, true
		}
		return 0, false
	})
}

func (s *UserService) Enable(ctx context.Context, operatorID string, userID uuid.UUID) (model.PublicUser, error) {
	return s.transition(ctx, userID, operatorID, "enable", "", func(status int) (int, bool) {
		if status == model.UserStatusDisabled {
			return model.UserStatusActive, true
		}
		return 0, false
	})
}

func (s *UserService) transition(ctx context.Context, userID uuid.UUID, operatorID, action, remark string, allow func(int) (int, bool)) (model.PublicUser, error) {
	if operatorID == "" || operatorID == "0" {
		return model.PublicUser{}, fieldError("operator", "operator required")
	}
	var updated model.User
	err := s.db(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id = ?", userID).First(&updated).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fieldError("user_id", "user not found")
			}
			return biz(response.CodeInternalError, "internal error", nil)
		}
		next, ok := allow(updated.Status)
		if !ok {
			return fieldError("action", "invalid status transition")
		}
		now := s.now()
		from := updated.Status
		nextVersion := updated.AuthVersion + 1
		err := tx.Model(&model.User{}).Where("id = ?", userID).Updates(map[string]any{
			"status":       next,
			"audit_remark": remark,
			"audited_by":   operatorID,
			"audited_at":   now,
			"auth_version": nextVersion,
			"updated_at":   now,
		}).Error
		if err != nil {
			return biz(response.CodeInternalError, "internal error", nil)
		}
		audit := model.UserAudit{
			UserID:     userID,
			OperatorID: operatorID,
			Action:     action,
			FromStatus: from,
			ToStatus:   next,
			Remark:     remark,
			CreatedAt:  now,
		}
		if err := tx.Create(&audit).Error; err != nil {
			return biz(response.CodeInternalError, "internal error", nil)
		}
		if err := s.Session.RevokeAll(tx, userID); err != nil {
			return err
		}
		updated.Status = next
		updated.AuditRemark = remark
		updated.AuditedBy = operatorID
		updated.AuditedAt = &now
		updated.AuthVersion = nextVersion
		updated.UpdatedAt = now
		return nil
	})
	if err != nil {
		return model.PublicUser{}, err
	}
	return updated.Public(), nil
}

func OperatorID(id uint) string {
	return strconv.FormatUint(uint64(id), 10)
}
