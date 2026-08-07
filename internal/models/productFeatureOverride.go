package models

import (
	"time"

	wmodels "github.com/dronm/webapp/models"
)

const productFeatureOverrideRelation = "public.product_feature_overrides"

type ProductFeatureOverride struct {
	ID               int       `json:"id" primaryKey:"true" srvCalc:"true"`
	ProductID        int       `json:"product_id" required:"true"`
	GlassFeatureCode string    `json:"glass_feature_code" required:"true"`
	Value            JSONValue `json:"value"`
	IsRemoved        bool      `json:"is_removed"`
	CreatedBy        *int      `json:"created_by" srvCalc:"true"`
	UpdatedBy        *int      `json:"updated_by" srvCalc:"true"`
	CreatedAt        time.Time `json:"created_at" srvCalc:"true"`
	UpdatedAt        time.Time `json:"updated_at" srvCalc:"true"`
}

func (m ProductFeatureOverride) Relation() string {
	return productFeatureOverrideRelation
}

func (m ProductFeatureOverride) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

type ProductFeatureOverrideKey struct {
	ID int `json:"id" primaryKey:"true" required:"true"`
}

func (m ProductFeatureOverrideKey) Relation() string {
	return productFeatureOverrideRelation
}
