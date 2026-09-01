package models

import (
	"time"

	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const cardTemplateRelation = "public.card_templates"
const cardTemplateListRelation = "public.card_templates_list"

// CardTemplate defines one canonical or marketplace-specific card layout.
type CardTemplate struct {
	ID              int       `json:"id" primaryKey:"true" srvCalc:"true"`
	Code            string    `json:"code" required:"true"`
	Name            string    `json:"name" required:"true"`
	Description     string    `json:"description"`
	MarketPlaceCode *string   `json:"marketplace_code"`
	ProductKindID   *int      `json:"product_kind_id"`
	Revision        int64     `json:"revision" srvCalc:"true"`
	IsActive        bool      `json:"is_active" required:"true"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func (m CardTemplate) Relation() string {
	return cardTemplateRelation
}

type CardTemplateList struct {
	ID              int       `json:"id" primaryKey:"true" srvCalc:"true"`
	Code            string    `json:"code"`
	Name            string    `json:"name"`
	Description     string    `json:"description"`
	MarketPlaceCode *string   `json:"marketplace_code"`
	MarketPlace     *CodeRef  `json:"marketplace"`
	ProductKindID   *int      `json:"product_kind_id"`
	ProductKind     *Ref      `json:"product_kind"`
	Revision        int64     `json:"revision"`
	IsActive        bool      `json:"is_active"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
	SearchColumn    string    `json:"-" f:"search_column"`
}

func (m CardTemplateList) Relation() string {
	return cardTemplateListRelation
}

func (m CardTemplateList) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

type CardTemplateKey struct {
	ID int `json:"id" primaryKey:"true" required:"true"`
}

func (m CardTemplateKey) Relation() string {
	return cardTemplateRelation
}

type UpdateCardTemplateRequest struct {
	ID    int
	Input modelbind.ModelInput[*CardTemplate]
}
