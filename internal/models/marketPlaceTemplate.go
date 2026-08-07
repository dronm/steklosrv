package models

import (
	"time"

	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const marketPlaceTemplateRelation = "public.marketplace_templates"

// MarketPlaceTemplate is an object model for insert/update and collection/detail selects.
type MarketPlaceTemplate struct {
	Code                string         `json:"code" required:"true" primaryKey:"true"`
	MarketPlaceCode     string         `json:"marketplace_code" required:"true"`
	Name                string         `json:"name" required:"true"`
	Description         string         `json:"description"`
	TitleTemplate       string         `json:"title_template"`
	DescriptionTemplate string         `json:"description_template"`
	Attrs               map[string]any `json:"attrs" required:"true"`
	IsDefault           bool           `json:"is_default" required:"true"`
	IsActive            bool           `json:"is_active" required:"true"`
	SortOrder           int            `json:"sort_order" required:"true"`
	CreatedAt           time.Time      `json:"created_at"`
	UpdatedAt           time.Time      `json:"updated_at"`
}

func (m MarketPlaceTemplate) Relation() string {
	return marketPlaceTemplateRelation
}

func (m MarketPlaceTemplate) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

// MarketPlaceTemplateKey is used for detail/update/delete WHERE clauses.
type MarketPlaceTemplateKey struct {
	Code string `json:"code" primaryKey:"true" required:"true"`
}

func (m MarketPlaceTemplateKey) Relation() string {
	return marketPlaceTemplateRelation
}

type UpdateMarketPlaceTemplateRequest struct {
	Code  string
	Input modelbind.ModelInput[*MarketPlaceTemplate]
}
