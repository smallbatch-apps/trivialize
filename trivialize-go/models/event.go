package models

import (
	"time"

	"github.com/google/uuid"
)

type EventStatus int

const (
	EventStatusDraft EventStatus = iota + 1
	EventStatusPublished
	EventStatusCompleted
	EventStatusCancelled
	EventStatusArchived
)

type Event struct {
	CustomModel
	Description  string      `json:"description"`
	Status       EventStatus `json:"status"`
	StartTime    time.Time   `json:"start_time"`
	SeriesID     uuid.UUID   `json:"series_id"`
	Series       Series      `json:"-"`
	Rounds       []Round     `json:"rounds,omitempty"`
}
