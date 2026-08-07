package models

import (
	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const sunStripColorRelation = "public.sun_strip_colors"

// SunStripColor is an editable reference catalogue entry.
type SunStripColor struct {
	Code            string `json:"code" primaryKey:"true" required:"true"`
	Name            string `json:"name" required:"true"`
	NameShort       string `json:"name_short" required:"true"`
	MarketplaceName string `json:"marketplace_name" required:"true"`
}

func (m SunStripColor) Relation() string {
	return sunStripColorRelation
}

func (m SunStripColor) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

// SunStripColorKey is used for detail/update/delete WHERE clauses.
type SunStripColorKey struct {
	Code string `json:"code" primaryKey:"true" required:"true"`
}

func (m SunStripColorKey) Relation() string {
	return sunStripColorRelation
}

type UpdateSunStripColorRequest struct {
	Code  string
	Input modelbind.ModelInput[*SunStripColor]
}
