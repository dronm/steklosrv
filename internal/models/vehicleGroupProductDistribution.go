package models

import (
	"time"

	wmodels "github.com/dronm/webapp/models"
)

const vehicleGroupProductDistributionListRelation = "public.vehicle_group_product_distributions_list"

type VehicleGroupProductDistributionList struct {
	ID                     int       `json:"id" primaryKey:"true" srvCalc:"true"`
	VehicleGroupID         int       `json:"vehicle_group_id"`
	VehicleGroup           Ref       `json:"vehicle_group"`
	WholeGroupSelected     bool      `json:"whole_group_selected"`
	VehicleGroupVariantIDs []int     `json:"vehicle_group_variant_ids"`
	VehicleGroupBodyIDs    []int     `json:"vehicle_group_body_ids"`
	ProductIDs             []int     `json:"product_ids"`
	ProductCount           int       `json:"product_count"`
	CreatedBy              *int      `json:"created_by"`
	CreatedByName          *string   `json:"created_by_name"`
	CreatedAt              time.Time `json:"created_at"`
}

func (m VehicleGroupProductDistributionList) Relation() string {
	return vehicleGroupProductDistributionListRelation
}

func (m VehicleGroupProductDistributionList) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

type VehicleGroupProductDistributionKey struct {
	ID int `json:"id" primaryKey:"true" required:"true"`
}

func (m VehicleGroupProductDistributionKey) Relation() string {
	return vehicleGroupProductDistributionListRelation
}
