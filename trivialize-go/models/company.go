package models

type Company struct {
	CustomModel
	Name      string     `json:"name"`
	Users     []User     `json:"-"`
	Series    []Series   `json:"-"`
	Questions []Question `json:"-"`
}
