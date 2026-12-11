package models

import (
	"time"

	"github.com/google/uuid"
)

type QuestionUsage struct {
	QuestionID uuid.UUID `json:"question_id"`
	LastUsedAt time.Time `json:"last_used_at"`
}
