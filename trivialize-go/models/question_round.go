package models

import "github.com/google/uuid"

type QuestionRound struct {
	CustomModel
	RoundID    uuid.UUID `json:"round_id"`
	QuestionID uuid.UUID `json:"question_id"`
	CompanyID  uuid.UUID `json:"company_id"`
	Sort       int       `json:"sort"`

	Round    Round    `json:"round"`
	Question Question `json:"question"`
}
