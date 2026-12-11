package models

import (
	"github.com/google/uuid"
)

type Tag struct {
	ID                  uuid.UUID `json:"id"`
	Text                string    `json:"text"`
	Icon                string    `json:"icon"`
	Colour              string    `json:"colour"`
	IconColour          string    `json:"icon_colour"`
	IconSecondaryColour string    `json:"icon_secondary_colour"`
}
