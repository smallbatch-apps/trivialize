package models

import (
	"github.com/google/uuid"
)

type Round struct {
	CustomModel
	Text             string          `json:"text"`
	Sort             int             `json:"sort"`
	Questions        []QuestionRound `json:"questions"`
	EventID          uuid.UUID       `json:"event_id"`
	CompanyID        uuid.UUID       `json:"company_id"`
	QuestionCount    int             `json:"question_count"`
	Tags             []Tag           `json:"tags"`
	IncludeQuestions bool            `json:"-"`
}
