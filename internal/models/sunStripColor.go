package models

import (
	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const sunStripColorRelation = "public.sun_strip_colors"

// SunStripColor is a scoped sun-strip color catalogue entry.
type SunStripColor struct {
	ID                    int    `json:"id" primaryKey:"true" srvCalc:"true"`
	Code                  string `json:"code" required:"true"`
	ProductBrandGroupID   int    `json:"product_brand_group_id" required:"true"`
	EurocodeGlassTypeCode string `json:"eurocode_glass_type_code" required:"true"`
	Name                  string `json:"name" required:"true"`
	NameShort             string `json:"name_short" required:"true"`
	MarketplaceName       string `json:"marketplace_name" required:"true"`
}

func (m SunStripColor) Relation() string {
	return sunStripColorRelation
}

func (m SunStripColor) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

type SunStripColorKey struct {
	ID int `json:"id" primaryKey:"true" required:"true"`
}

func (m SunStripColorKey) Relation() string {
	return sunStripColorRelation
}

type UpdateSunStripColorRequest struct {
	ID    int
	Input modelbind.ModelInput[*SunStripColor]
}
