package models

import (
	"time"

	wmodels "github.com/dronm/webapp/models"
)

const productVehicleGroupListRelation = "public.product_vehicle_groups_list"

type ProductVehicleGroupList struct {
	ID             int       `json:"id" primaryKey:"true" srvCalc:"true"`
	DistributionID int       `json:"distribution_id"`
	LineNum        int       `json:"line_num"`
	ProductID      int       `json:"product_id"`
	VehicleGroupID int       `json:"vehicle_group_id"`
	Product        Ref       `json:"product"`
	VehicleGroup   Ref       `json:"vehicle_group"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (m ProductVehicleGroupList) Relation() string {
	return productVehicleGroupListRelation
}

func (m ProductVehicleGroupList) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}
