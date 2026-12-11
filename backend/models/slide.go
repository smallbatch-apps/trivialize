package models

import "github.com/google/uuid"

type SlideType int

const (
	SlideTypeEventTitle SlideType = iota + 1
	SlideTypeRoundTitle
	SlideTypeQuestion
	SlideTypePensDown
	SlideTypeAnswersIntro
	SlideTypeAnswer
)

type Slide struct {
	CustomModel
	DeckID     uuid.UUID      `json:"deck_id"`
	CompanyID  uuid.UUID      `json:"company_id"`
	SlideType  SlideType      `json:"slide_type"`
	Title      string         `json:"title"`
	Body       string         `json:"body"`
	Layout     map[string]any `json:"layout"`
	RoundID    uuid.UUID      `json:"round_id"`
	QuestionID uuid.UUID      `json:"question_id"`
	PrevID     uuid.UUID      `json:"prev_id"`
	NextID     uuid.UUID      `json:"next_id"`
}
