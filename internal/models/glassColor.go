package models

import (
	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const glassColorRelation = "public.glass_colors"

// GlassColor is an editable glass color reference entry.
type GlassColor struct {
	Code string `json:"code" primaryKey:"true" required:"true"`
	Name string `json:"name" required:"true"`
}

func (m GlassColor) Relation() string {
	return glassColorRelation
}

func (m GlassColor) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

type GlassColorKey struct {
	Code string `json:"code" primaryKey:"true" required:"true"`
}

func (m GlassColorKey) Relation() string {
	return glassColorRelation
}

type UpdateGlassColorRequest struct {
	Code  string
	Input modelbind.ModelInput[*GlassColor]
}
