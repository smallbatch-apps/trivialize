package models

import (
	"time"

	"github.com/google/uuid"
)

type CustomModel struct {
	ID        uuid.UUID  `json:"id"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_t"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
}
