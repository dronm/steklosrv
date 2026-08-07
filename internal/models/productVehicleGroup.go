package models

import (
	"time"

	wmodels "github.com/dronm/webapp/models"
)

const productVehicleGroupRelation = "public.product_vehicle_groups"

// ProductVehicleGroup is an object model for insert/update and collection/detail selects.
type ProductVehicleGroup struct {
	ID             int       `json:"id" primaryKey:"true" srvCalc:"true"`
	DistributionID int       `json:"distribution_id" required:"true"`
	LineNum        int       `json:"line_num" required:"true"`
	ProductID      int       `json:"product_id" required:"true"`
	VehicleGroupID int       `json:"vehicle_group_id" required:"true"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (m ProductVehicleGroup) Relation() string {
	return productVehicleGroupRelation
}

func (m ProductVehicleGroup) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

// ProductVehicleGroupKey is used for detail/update/delete WHERE clauses.
type ProductVehicleGroupKey struct {
	ID int `json:"id" primaryKey:"true" required:"true"`
}

func (m ProductVehicleGroupKey) Relation() string {
	return productVehicleGroupRelation
}
