package models

import (
	"time"

	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const vehicleModelRelation = "public.vehicle_models"

// VehicleModel is an object model for insert/update and collection/detail selects.
type VehicleModel struct {
	ID               int                `json:"id" primaryKey:"true" srvCalc:"true"`
	VehicleBrandID   *int               `json:"vehicle_brand_id"`
	Name             string             `json:"name" required:"true"`
	NameShort        *string            `json:"name_short"`
	NameRus          string             `json:"name_rus" required:"true"`
	DefaultName      VehicleDefaultName `json:"default_name" required:"true" enum:"vehicle_default_name"`
	NameVariants     string             `json:"name_variants"`
	PopularityTypeID *int               `json:"popularity_type_id"`
	VehicleTypeID    *int               `json:"vehicle_type_id"`
	IsActive         bool               `json:"is_active" required:"true"`
	CreatedAt        time.Time          `json:"created_at"`
	UpdatedAt        time.Time          `json:"updated_at"`
}

func (m VehicleModel) Relation() string {
	return vehicleModelRelation
}

func (m VehicleModel) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

// VehicleModelKey is used for detail/update/delete WHERE clauses.
type VehicleModelKey struct {
	ID int `json:"id" primaryKey:"true" required:"true"`
}

func (m VehicleModelKey) Relation() string {
	return vehicleModelRelation
}

type UpdateVehicleModelRequest struct {
	ID    int
	Input modelbind.ModelInput[*VehicleModel]
}
