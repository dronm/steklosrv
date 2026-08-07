package models

import (
	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const eurocodeGlassTypeRelation = "public.eurocode_glass_types"

// EurocodeGlassType describes the exact product type encoded by the fifth
// Eurocode character. The parser loads these definitions from PostgreSQL.
type EurocodeGlassType struct {
	Code            string `json:"code" primaryKey:"true" required:"true"`
	Name            string `json:"name" required:"true"`
	ProductKindCode string `json:"product_kind_code" required:"true"`
	IsGlass         bool   `json:"is_glass" required:"true"`
	IsFitting       bool   `json:"is_fitting" required:"true"`
	SortOrder       int    `json:"sort_order" required:"true"`
}

func (m EurocodeGlassType) Relation() string {
	return eurocodeGlassTypeRelation
}

func (m EurocodeGlassType) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

type EurocodeGlassTypeKey struct {
	Code string `json:"code" primaryKey:"true" required:"true"`
}

func (m EurocodeGlassTypeKey) Relation() string {
	return eurocodeGlassTypeRelation
}

type UpdateEurocodeGlassTypeRequest struct {
	Code  string
	Input modelbind.ModelInput[*EurocodeGlassType]
}
