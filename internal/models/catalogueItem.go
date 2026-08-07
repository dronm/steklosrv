package models

import (
	"time"

	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const catalogueItemRelation = "public.catalogue_items"

// CatalogueItem is an object model for insert/update and collection/detail selects.
type CatalogueItem struct {
	GroupCode        string         `json:"group_code" required:"true" primaryKey:"true"`
	ItemCode         string         `json:"item_code" required:"true" primaryKey:"true"`
	ParentCode       *string        `json:"parent_code"`
	Name             string         `json:"name" required:"true"`
	ShortName        *string        `json:"short_name"`
	Description      *string        `json:"description"`
	MarketPlaceLabel *string        `json:"marketplace_label"`
	Attrs            map[string]any `json:"attrs" required:"true"`
	SortOrder        int            `json:"sort_order" required:"true"`
	IsActive         bool           `json:"is_active" required:"true"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
}

func (m CatalogueItem) Relation() string {
	return catalogueItemRelation
}

func (m CatalogueItem) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

// CatalogueItemKey is used for detail/update/delete WHERE clauses.
type CatalogueItemKey struct {
	GroupCode string `json:"group_code" primaryKey:"true" required:"true"`
	ItemCode  string `json:"item_code" primaryKey:"true" required:"true"`
}

func (m CatalogueItemKey) Relation() string {
	return catalogueItemRelation
}

type UpdateCatalogueItemRequest struct {
	GroupCode string
	ItemCode  string
	Input     modelbind.ModelInput[*CatalogueItem]
}

type CatalogueItemRef struct {
	Keys struct {
		GroupCode string `json:"group_code"`
		ItemCode  string `json:"item_code"`
	} `json:"keys"`
	Descr string `json:"descr"`
}
