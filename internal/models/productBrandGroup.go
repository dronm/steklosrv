package models

import (
	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const productBrandGroupRelation = "public.product_brand_groups"

// ProductBrandGroup describes a product brand classification group.
type ProductBrandGroup struct {
	ID   int    `json:"id" primaryKey:"true" srvCalc:"true"`
	Name string `json:"name" required:"true"`
}

func (m ProductBrandGroup) Relation() string {
	return productBrandGroupRelation
}

func (m ProductBrandGroup) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

// ProductBrandGroupKey is used for detail/update/delete WHERE clauses.
type ProductBrandGroupKey struct {
	ID int `json:"id" primaryKey:"true" required:"true"`
}

func (m ProductBrandGroupKey) Relation() string {
	return productBrandGroupRelation
}

type UpdateProductBrandGroupRequest struct {
	ID    int
	Input modelbind.ModelInput[*ProductBrandGroup]
}
