package model

import (
	"time"

	"github.com/google/uuid"
)

const (
	ClientStatusActive       = "active"
	ClientStatusDisabled     = "disabled"
	GrantTypeAuthorizationCode = "authorization_code"
	GrantTypeRefreshToken    = "refresh_token"
)

type OAuthClient struct {
	ID               uuid.UUID `json:"id" gorm:"primaryKey;type:char(36)"`
	ClientID         string    `json:"client_id" gorm:"size:64;not null;uniqueIndex"`
	ClientSecretHash string    `json:"-" gorm:"size:64"`
	AppID            uuid.UUID `json:"app_id" gorm:"type:char(36);not null;index"`
	RedirectURIs     []string  `json:"redirect_uris" gorm:"serializer:json"`
	GrantTypes       []string  `json:"grant_types" gorm:"serializer:json"`
	Status           string    `json:"status" gorm:"size:16;not null;index"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

func (OAuthClient) TableName() string { return "ko_oauth_client" }

type OAuthClientCreated struct {
	OAuthClient
	ClientSecret string `json:"client_secret,omitempty"`
}
