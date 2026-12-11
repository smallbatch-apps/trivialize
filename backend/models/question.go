package models

import (
	"github.com/google/uuid"
)

type QuestionType int

const (
	QuestionTypeSimple QuestionType = iota + 1
	QuestionTypeMultipleChoice
	QuestionTypeMultipleCorrect
	QuestionTypeTrueFalse
)

type Question struct {
	CustomModel
	Text      string          `json:"text"`
	Type      QuestionType    `json:"type"`
	CompanyID uuid.UUID       `json:"company_id"`
	Documents []Document      `json:"documents,omitempty"`
	Tags      []Tag           `json:"tags,omitempty"`
	Answers   []Answer        `json:"answers,omitempty"`
	Rounds    []QuestionRound `json:"rounds,omitempty"`
}
