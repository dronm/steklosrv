package models

import (
	"time"

	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const productBrandRelation = "public.product_brands"

// ProductBrand describes a manufacturer brand used for unified products.
type ProductBrand struct {
	ID                         int       `json:"id" primaryKey:"true" srvCalc:"true"`
	Code                       string    `json:"code" required:"true"`
	Name                       string    `json:"name" required:"true"`
	CountryID                  int       `json:"country_id" required:"true"`
	ProductionCompany          string    `json:"production_company" required:"true"`
	ProductionCountryID        int       `json:"production_country_id" required:"true"`
	BrandGroupID               int       `json:"brand_group_id" required:"true"`
	GlassManufacturingTypeCode *string   `json:"glass_manufacturing_type_code"`
	ProductClassCodeMain       string    `json:"product_class_code_main" required:"true"`
	ProductClassCodeAlt        *string   `json:"product_class_code_alt"`
	IsActive                   bool      `json:"is_active" required:"true"`
	CreatedAt                  time.Time `json:"created_at"`
	UpdatedAt                  time.Time `json:"updated_at"`
}

func (m ProductBrand) Relation() string {
	return productBrandRelation
}

func (m ProductBrand) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

// ProductBrandKey is used for detail/update/delete WHERE clauses.
type ProductBrandKey struct {
	ID int `json:"id" primaryKey:"true" required:"true"`
}

func (m ProductBrandKey) Relation() string {
	return productBrandRelation
}

type UpdateProductBrandRequest struct {
	ID    int
	Input modelbind.ModelInput[*ProductBrand]
}
