package service

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/plugin/koauth/model"
	"github.com/kumo-group/koauth/plugin/koauth/response"
	"gorm.io/gorm"
)

const sessionTTL = 24 * time.Hour

type SessionService struct {
	Now func() time.Time
}

func (s *SessionService) now() time.Time {
	if s != nil && s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func newToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func (s *SessionService) Issue(tx *gorm.DB, user model.User) (string, error) {
	token, err := newToken()
	if err != nil {
		return "", biz(response.CodeInternalError, "internal error", nil)
	}
	now := s.now()
	row := model.Session{
		ID:          uuid.New(),
		UserID:      user.ID,
		TokenHash:   hashToken(token),
		AuthVersion: user.AuthVersion,
		ExpiresAt:   now.Add(sessionTTL),
		CreatedAt:   now,
	}
	if err := tx.Create(&row).Error; err != nil {
		return "", biz(response.CodeInternalError, "internal error", nil)
	}
	return token, nil
}

func (s *SessionService) RevokeAll(tx *gorm.DB, userID uuid.UUID) error {
	now := s.now()
	err := tx.Model(&model.Session{}).
		Where("user_id = ? AND revoked_at IS NULL", userID).
		Update("revoked_at", now).Error
	if err != nil {
		return biz(response.CodeInternalError, "internal error", nil)
	}
	return nil
}

func (s *SessionService) Revoke(tx *gorm.DB, sessionID uuid.UUID) error {
	now := s.now()
	err := tx.Model(&model.Session{}).
		Where("id = ? AND revoked_at IS NULL", sessionID).
		Update("revoked_at", now).Error
	if err != nil {
		return biz(response.CodeInternalError, "internal error", nil)
	}
	return nil
}

func (s *SessionService) Authenticate(db *gorm.DB, token string) (model.User, model.Session, error) {
	var session model.Session
	err := db.Where("token_hash = ?", hashToken(token)).First(&session).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.User{}, model.Session{}, biz(response.CodeInvalidCredentials, "invalid credentials", nil)
	}
	if err != nil {
		return model.User{}, model.Session{}, biz(response.CodeInternalError, "internal error", nil)
	}
	if session.RevokedAt != nil || !s.now().Before(session.ExpiresAt) {
		return model.User{}, model.Session{}, biz(response.CodeInvalidCredentials, "invalid credentials", nil)
	}
	var user model.User
	err = db.Where("id = ?", session.UserID).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.User{}, model.Session{}, biz(response.CodeInvalidCredentials, "invalid credentials", nil)
	}
	if err != nil {
		return model.User{}, model.Session{}, biz(response.CodeInternalError, "internal error", nil)
	}
	if user.AuthVersion != session.AuthVersion {
		return model.User{}, model.Session{}, biz(response.CodeInvalidCredentials, "invalid credentials", nil)
	}
	if err := statusError(user.Status); err != nil {
		return model.User{}, model.Session{}, err
	}
	return user, session, nil
}

func dbFrom(ctxDB *gorm.DB) *gorm.DB {
	if ctxDB != nil {
		return ctxDB
	}
	return global.KMA_DB
}
