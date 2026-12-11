package models

import (
	"github.com/google/uuid"
)

type SeriesStatus int

const (
	SeriesStatusNew SeriesStatus = iota + 1
	SeriesStatusActive
	SeriesStatusFinalised
)

type Series struct {
	CustomModel
	Name         string       `json:"name"`
	Description  string       `json:"description"`
	PromoImage   string       `json:"promo_image"`
	Location     string       `json:"location"`
	LocationLink string       `json:"location_link"`
	CompanyID    uuid.UUID    `json:"company_id"`
	SeriesStatus SeriesStatus `json:"series_status"`
	Events       []Event      `json:"events"`
}
