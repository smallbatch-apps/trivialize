package models

import (
	"time"

	"github.com/google/uuid"
)

type Account struct {
	CustomModel
	UserID            uuid.UUID `json:"user_id"`
	Provider          string    `json:"provider"`
	ProviderAccountId string    `json:"provider_account_id"`
	RefreshToken      string    `json:"refresh_token"`
	AccessToken       string    `json:"access_token"`
	ExpiresAt         time.Time `json:"expires_at"`
	TokenType         string    `json:"token_type"`
	Scope             string    `json:"scope"`
	IdToken           string    `json:"id_token"`
	SessionState      string    `json:"session_state"`
}
