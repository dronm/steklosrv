package models

import (
	"time"

	wmodels "github.com/dronm/webapp/models"
)

const vehicleModelListRelation = "public.vehicle_models_list"

type VehicleModelList struct {
	ID               int                `json:"id" primaryKey:"true" srvCalc:"true"`
	VehicleBrandID   *int               `json:"vehicle_brand_id"`
	VehicleBrand     *Ref               `json:"vehicle_brand"`
	Name             string             `json:"name" required:"true"`
	NameShort        *string            `json:"name_short"`
	NameRus          string             `json:"name_rus" required:"true"`
	DefaultName      VehicleDefaultName `json:"default_name"`
	NameVariants     *string            `json:"name_variants"`
	PopularityType   *Ref               `json:"popularity_type"`
	PopularityTypeID *int               `json:"popularity_type_id"`
	VehicleType      *Ref               `json:"vehicle_type"`
	VehicleTypeID    *int               `json:"vehicle_type_id"`
	IsActive         bool               `json:"is_active" required:"true"`
	CreatedAt        time.Time          `json:"created_at"`
	UpdatedAt        time.Time          `json:"updated_at"`
}

func (m VehicleModelList) Relation() string {
	return vehicleModelListRelation
}

func (m VehicleModelList) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}
