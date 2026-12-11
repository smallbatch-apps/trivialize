package models

import (
	"github.com/google/uuid"
)

type Document struct {
	CustomModel
	Title      string    `json:"title"`
	Location   string    `json:"location"`
	TempFile   string    `json:"tempfile"`
	FileName   string    `json:"filename"`
	Public     bool      `json:"public"`
	Status     int       `json:"status"`
	QuestionID uuid.UUID `json:"question_id"`
}
