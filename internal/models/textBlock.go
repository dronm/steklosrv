package models

import (
	"time"

	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const textBlockRelation = "public.text_blocks"

// TextBlock is an object model for insert/update and collection/detail selects.
type TextBlock struct {
	Code            string         `json:"code" required:"true" primaryKey:"true"`
	MarketPlaceCode *string        `json:"marketplace_code"`
	PlacementCode   string         `json:"placement_code" required:"true"`
	Name            string         `json:"name" required:"true"`
	Body            string         `json:"body" required:"true"`
	Attrs           map[string]any `json:"attrs" required:"true"`
	IsActive        bool           `json:"is_active" required:"true"`
	SortOrder       int            `json:"sort_order" required:"true"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
}

func (m TextBlock) Relation() string {
	return textBlockRelation
}

func (m TextBlock) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

// TextBlockKey is used for detail/update/delete WHERE clauses.
type TextBlockKey struct {
	Code string `json:"code" primaryKey:"true" required:"true"`
}

func (m TextBlockKey) Relation() string {
	return textBlockRelation
}

type UpdateTextBlockRequest struct {
	Code  string
	Input modelbind.ModelInput[*TextBlock]
}
