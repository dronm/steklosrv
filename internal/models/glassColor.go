package models

import (
	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const glassColorRelation = "public.glass_colors"

// GlassColor is an editable glass color reference entry. A color code may have
// different meanings for each product brand group and Eurocode glass type.
type GlassColor struct {
	ID                    int    `json:"id" primaryKey:"true" srvCalc:"true"`
	Code                  string `json:"code" required:"true"`
	ProductGroupID        int    `json:"product_group_id" required:"true"`
	EurocodeGlassTypeCode string `json:"eurocode_glass_type_code" required:"true"`
	Name                  string `json:"name" required:"true"`
}

func (m GlassColor) Relation() string {
	return glassColorRelation
}

func (m GlassColor) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

type GlassColorKey struct {
	ID int `json:"id" primaryKey:"true" required:"true"`
}

func (m GlassColorKey) Relation() string {
	return glassColorRelation
}

type UpdateGlassColorRequest struct {
	ID    int
	Input modelbind.ModelInput[*GlassColor]
}
