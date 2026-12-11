package models

import (
	"github.com/google/uuid"
)

type Answer struct {
	CustomModel
	Text       string    `json:"text"`
	Points     float64   `json:"points"`
	Sort       int       `json:"sort"`
	QuestionID uuid.UUID `json:"question_id"`
}
