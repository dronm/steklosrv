package models

import (
	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const vehicleTypeRelation = "public.vehicle_types"

// VehicleType is an object model for insert/update and collection/detail selects.
type VehicleType struct {
	ID   int    `json:"id" primaryKey:"true" srvCalc:"true"`
	Name string `json:"name" required:"true"`
	Code int    `json:"code" required:"true"`
}

func (m VehicleType) Relation() string {
	return vehicleTypeRelation
}

func (m VehicleType) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

// VehicleTypeKey is used for detail/update/delete WHERE clauses.
type VehicleTypeKey struct {
	ID int `json:"id" primaryKey:"true" required:"true"`
}

func (m VehicleTypeKey) Relation() string {
	return vehicleTypeRelation
}

type UpdateVehicleTypeRequest struct {
	ID    int
	Input modelbind.ModelInput[*VehicleType]
}
