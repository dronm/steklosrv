package models

import (
	"time"

	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const catalogueGroupRelation = "public.catalogue_groups"

// CatalogueGroup is an object model for insert/update and collection/detail selects.
type CatalogueGroup struct {
	Code        string    `json:"code" required:"true" primaryKey:"true"`
	Name        string    `json:"name" required:"true"`
	Description string    `json:"description"`
	SourceSheet string    `json:"source_sheet"`
	SourceRange string    `json:"source_range"`
	SortOrder   int       `json:"sort_order" required:"true"`
	IsActive    bool      `json:"is_active" required:"true"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (m CatalogueGroup) Relation() string {
	return catalogueGroupRelation
}

func (m CatalogueGroup) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

// CatalogueGroupKey is used for detail/update/delete WHERE clauses.
type CatalogueGroupKey struct {
	Code string `json:"code" primaryKey:"true" required:"true"`
}

func (m CatalogueGroupKey) Relation() string {
	return catalogueGroupRelation
}

type UpdateCatalogueGroupRequest struct {
	Code  string
	Input modelbind.ModelInput[*CatalogueGroup]
}
