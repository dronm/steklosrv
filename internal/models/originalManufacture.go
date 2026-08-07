package models

import (
	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const originalManufactureRelation = "public.original_manufactures"

// OriginalManufacture maps an original article number to its manufacturer brand.
type OriginalManufacture struct {
	ArticleNum     string `json:"article_num" primaryKey:"true" required:"true"`
	ProductBrandID int    `json:"product_brand_id" required:"true"`
}

func (m OriginalManufacture) Relation() string {
	return originalManufactureRelation
}

func (m OriginalManufacture) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

// OriginalManufactureKey is used for detail/update/delete WHERE clauses.
type OriginalManufactureKey struct {
	ArticleNum string `json:"article_num" primaryKey:"true" required:"true"`
}

func (m OriginalManufactureKey) Relation() string {
	return originalManufactureRelation
}

type UpdateOriginalManufactureRequest struct {
	ArticleNum string
	Input      modelbind.ModelInput[*OriginalManufacture]
}
