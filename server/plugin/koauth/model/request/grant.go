package request

import "time"

type SetGrantRequest struct {
	Permissions []string       `json:"permissions"`
	Attributes  map[string]any `json:"attributes"`
	Quota       map[string]any `json:"quota"`
	ExpiresAt   *time.Time     `json:"expires_at"`
}
