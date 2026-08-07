package models

import (
	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const glassChangeRelation = "public.glass_changes"

// GlassChange is an editable glass change reference entry.
type GlassChange struct {
	Code string `json:"code" primaryKey:"true" required:"true"`
	Name string `json:"name" required:"true"`
}

func (m GlassChange) Relation() string {
	return glassChangeRelation
}

func (m GlassChange) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

type GlassChangeKey struct {
	Code string `json:"code" primaryKey:"true" required:"true"`
}

func (m GlassChangeKey) Relation() string {
	return glassChangeRelation
}

type UpdateGlassChangeRequest struct {
	Code  string
	Input modelbind.ModelInput[*GlassChange]
}
