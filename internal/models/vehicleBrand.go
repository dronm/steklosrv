package models

import (
	"time"

	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const vehicleBrandRelation = "public.vehicle_brands"

// VehicleBrand is an object model for insert/update and collection/detail selects.
type VehicleBrand struct {
	ID               int                `json:"id" primaryKey:"true" srvCalc:"true"`
	Name             string             `json:"name" required:"true"`
	NameShort        *string            `json:"name_short" max:"16"`
	NameRus          string             `json:"name_rus" required:"true"`
	DefaultName      VehicleDefaultName `json:"default_name" required:"true" enum:"vehicle_default_name"`
	NameVariants     *string            `json:"name_variants"`
	PopularityTypeID *int               `json:"popularity_type_id"`
	CountryID        int                `json:"country_id" required:"true"`
	IsActive         bool               `json:"is_active" required:"true"`
	CreatedAt        time.Time          `json:"created_at"`
	UpdatedAt        time.Time          `json:"updated_at"`
}

func (m VehicleBrand) Relation() string {
	return vehicleBrandRelation
}

func (m VehicleBrand) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

// VehicleBrandKey is used for detail/update/delete WHERE clauses.
type VehicleBrandKey struct {
	ID int `json:"id" primaryKey:"true" required:"true"`
}

func (m VehicleBrandKey) Relation() string {
	return vehicleBrandRelation
}

type UpdateVehicleBrandRequest struct {
	ID    int
	Input modelbind.ModelInput[*VehicleBrand]
}
