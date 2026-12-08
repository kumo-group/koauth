package service

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	emailplugin "github.com/kumo-group/koauth/plugin/email/service"
	"github.com/kumo-group/koauth/plugin/koauth/model"
	"github.com/kumo-group/koauth/plugin/koauth/response"
	"gorm.io/gorm"
)

const (
	codeTTL         = 10 * time.Minute
	codeMaxAttempts = 5
	codeResendGap   = 60 * time.Second
	minPasswordLen  = 8
)

type Sender interface {
	Send(to, subject, body string) error
}

type EmailPluginSender struct{}

func (EmailPluginSender) Send(to, subject, body string) error {
	return (&emailplugin.EmailService{}).SendEmail(to, subject, body)
}

type Error struct {
	Code    string
	Message string
	Details any
}

func (e *Error) Error() string { return e.Message }

func biz(code, message string, details any) *Error {
	return &Error{Code: code, Message: message, Details: details}
}

func fieldError(field, message string) *Error {
	return biz(response.CodeInvalidRequest, message, map[string]string{"field": field})
}

func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func validEmail(email string) bool {
	at := strings.Index(email, "@")
	if at <= 0 || at != strings.LastIndex(email, "@") {
		return false
	}
	domain := email[at+1:]
	dot := strings.Index(domain, ".")
	return dot > 0 && dot < len(domain)-1 && !strings.ContainsAny(email, " \t")
}

func validPassword(password string) bool {
	return len(password) >= minPasswordLen
}

func hashCode(code string) string {
	sum := sha256.Sum256([]byte(code))
	return hex.EncodeToString(sum[:])
}

func randomCode() (string, error) {
	var buf [4]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", err
	}
	n := int(buf[0])<<16 | int(buf[1])<<8 | int(buf[2])
	return fmt.Sprintf("%06d", n%1000000), nil
}

type EmailService struct {
	Sender Sender
	Now    func() time.Time
}

func (s *EmailService) now() time.Time {
	if s != nil && s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

func (s *EmailService) sender() Sender {
	if s != nil && s.Sender != nil {
		return s.Sender
	}
	return EmailPluginSender{}
}

func (s *EmailService) Send(ctxDB *gorm.DB, email, purpose string) error {
	email = NormalizeEmail(email)
	if !validEmail(email) {
		return fieldError("email", "invalid email")
	}
	var latest model.EmailCode
	err := ctxDB.Where("email = ? AND purpose = ?", email, purpose).Order("created_at desc").First(&latest).Error
	if err == nil && s.now().Sub(latest.CreatedAt) < codeResendGap {
		return fieldError("email", "code sent too frequently")
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return biz(response.CodeInternalError, "internal error", nil)
	}
	code, err := randomCode()
	if err != nil {
		return biz(response.CodeInternalError, "internal error", nil)
	}
	row := model.EmailCode{
		Email:     email,
		Purpose:   purpose,
		CodeHash:  hashCode(code),
		ExpiresAt: s.now().Add(codeTTL),
		CreatedAt: s.now(),
	}
	if err := ctxDB.Create(&row).Error; err != nil {
		return biz(response.CodeInternalError, "internal error", nil)
	}
	subject := "Koauth verification code"
	body := "code: " + code
	if err := s.sender().Send(email, subject, body); err != nil {
		return biz(response.CodeInternalError, "internal error", nil)
	}
	return nil
}

func (s *EmailService) Consume(tx *gorm.DB, email, purpose, code string) error {
	email = NormalizeEmail(email)
	var row model.EmailCode
	err := tx.Where("email = ? AND purpose = ? AND used_at IS NULL", email, purpose).Order("created_at desc").First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return biz(response.CodeEmailCodeInvalid, "email code invalid", nil)
	}
	if err != nil {
		return biz(response.CodeInternalError, "internal error", nil)
	}
	if row.Attempts >= codeMaxAttempts {
		return biz(response.CodeEmailCodeInvalid, "email code invalid", nil)
	}
	now := s.now()
	if !now.Before(row.ExpiresAt) {
		return biz(response.CodeEmailCodeExpired, "email code expired", nil)
	}
	if hashCode(code) != row.CodeHash {
		row.Attempts++
		if err := tx.Model(&row).Update("attempts", row.Attempts).Error; err != nil {
			return biz(response.CodeInternalError, "internal error", nil)
		}
		return biz(response.CodeEmailCodeInvalid, "email code invalid", nil)
	}
	row.UsedAt = &now
	if err := tx.Model(&row).Update("used_at", now).Error; err != nil {
		return biz(response.CodeInternalError, "internal error", nil)
	}
	return nil
}
