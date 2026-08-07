package models

import (
	"time"

	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const productClassRelation = "public.product_classes"

// ProductClass describes a commercial or origin class such as OEM.
type ProductClass struct {
	ID               int       `json:"id" primaryKey:"true" srvCalc:"true"`
	Code             string    `json:"code" required:"true"`
	Name             string    `json:"name" required:"true"`
	Description      *string   `json:"description"`
	SummarySortOrder int       `json:"summary_sort_order" required:"true"`
	IsActive         bool      `json:"is_active" required:"true"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

func (m ProductClass) Relation() string {
	return productClassRelation
}

func (m ProductClass) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

// ProductClassKey is used for detail/update/delete WHERE clauses.
type ProductClassKey struct {
	ID int `json:"id" primaryKey:"true" required:"true"`
}

func (m ProductClassKey) Relation() string {
	return productClassRelation
}

type UpdateProductClassRequest struct {
	ID    int
	Input modelbind.ModelInput[*ProductClass]
}
