package models

import "github.com/google/uuid"

type Deck struct {
	CustomModel
	EventID   uuid.UUID `json:"event_id"`
	CompanyID uuid.UUID `json:"company_id"`
	Slides    []Slide   `json:"slides"`
}
