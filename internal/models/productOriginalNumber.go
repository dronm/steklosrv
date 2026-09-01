package models

import (
	"time"

	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const productOriginalNumberRelation = "public.product_original_numbers"
const productOriginalNumberListRelation = "public.product_original_numbers_list"

// ProductOriginalNumber stores the user-entered simplified OEM article together
// with the persisted vehicle-brand-specific formatted representation.
type ProductOriginalNumber struct {
	ID                  int       `json:"id" primaryKey:"true" srvCalc:"true"`
	ProductID           int       `json:"product_id" required:"true"`
	VehicleBrandID      int       `json:"vehicle_brand_id" required:"true"`
	ArticleNum          string    `json:"article_num" required:"true"`
	ArticleNumFormatted string    `json:"article_num_formatted" srvCalc:"true"`
	FormatRuleID        *int      `json:"format_rule_id" srvCalc:"true"`
	IsPrimary           bool      `json:"is_primary" required:"true"`
	SortOrder           int       `json:"sort_order" required:"true"`
	CreatedAt           time.Time `json:"created_at" srvCalc:"true"`
	UpdatedAt           time.Time `json:"updated_at" srvCalc:"true"`
}

func (m ProductOriginalNumber) Relation() string {
	return productOriginalNumberRelation
}

func (m ProductOriginalNumber) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

type ProductOriginalNumberList struct {
	ID                  int       `json:"id" primaryKey:"true" srvCalc:"true"`
	ProductID           int       `json:"product_id"`
	Product             Ref       `json:"product"`
	VehicleBrandID      int       `json:"vehicle_brand_id"`
	VehicleBrand        Ref       `json:"vehicle_brand"`
	ArticleNum          string    `json:"article_num"`
	ArticleNumFormatted string    `json:"article_num_formatted"`
	FormatRuleID        *int      `json:"format_rule_id"`
	FormatRule          *Ref      `json:"format_rule"`
	IsPrimary           bool      `json:"is_primary"`
	SortOrder           int       `json:"sort_order"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

func (m ProductOriginalNumberList) Relation() string {
	return productOriginalNumberListRelation
}

func (m ProductOriginalNumberList) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

type ProductOriginalNumberKey struct {
	ID int `json:"id" primaryKey:"true" required:"true"`
}

func (m ProductOriginalNumberKey) Relation() string {
	return productOriginalNumberRelation
}

type UpdateProductOriginalNumberRequest struct {
	ID    int
	Input modelbind.ModelInput[*ProductOriginalNumber]
}
