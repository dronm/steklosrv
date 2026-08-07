package models

import (
	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const glassManufacturingTypeRelation = "public.glass_manufacturing_types"

// GlassManufacturingType is an editable reference catalogue entry.
type GlassManufacturingType struct {
	Code string `json:"code" primaryKey:"true" required:"true"`
	Name string `json:"name" required:"true"`
}

func (m GlassManufacturingType) Relation() string {
	return glassManufacturingTypeRelation
}

func (m GlassManufacturingType) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

// GlassManufacturingTypeKey is used for detail/update/delete WHERE clauses.
type GlassManufacturingTypeKey struct {
	Code string `json:"code" primaryKey:"true" required:"true"`
}

func (m GlassManufacturingTypeKey) Relation() string {
	return glassManufacturingTypeRelation
}

type UpdateGlassManufacturingTypeRequest struct {
	Code  string
	Input modelbind.ModelInput[*GlassManufacturingType]
}
