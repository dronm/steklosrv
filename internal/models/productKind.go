package models

import (
	"time"

	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const productKindRelation = "public.product_kinds"

// ProductKind classifies products by their physical purpose.
type ProductKind struct {
	ID           int       `json:"id" primaryKey:"true" srvCalc:"true"`
	Code         string    `json:"code" required:"true"`
	Name         string    `json:"name" required:"true"`
	PhotoCaption string    `json:"photo_caption"`
	SortOrder    int       `json:"sort_order" required:"true"`
	IsActive     bool      `json:"is_active" required:"true"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (m ProductKind) Relation() string {
	return productKindRelation
}

func (m ProductKind) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

// ProductKindKey is used for detail/update/delete WHERE clauses.
type ProductKindKey struct {
	ID int `json:"id" primaryKey:"true" required:"true"`
}

func (m ProductKindKey) Relation() string {
	return productKindRelation
}

type UpdateProductKindRequest struct {
	ID    int
	Input modelbind.ModelInput[*ProductKind]
}
