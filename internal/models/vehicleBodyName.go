package models

import (
	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const vehicleBodyNameRelation = "public.vehicle_body_names"

// VehicleBodyName stores custom vehicle body names used by autocomplete.
type VehicleBodyName struct {
	ID   int    `json:"id" primaryKey:"true" srvCalc:"true"`
	Name string `json:"name" required:"true"`
}

func (m VehicleBodyName) Relation() string {
	return vehicleBodyNameRelation
}

func (m VehicleBodyName) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

// VehicleBodyNameKey is used for detail/update/delete WHERE clauses.
type VehicleBodyNameKey struct {
	ID int `json:"id" primaryKey:"true" required:"true"`
}

func (m VehicleBodyNameKey) Relation() string {
	return vehicleBodyNameRelation
}

type UpdateVehicleBodyNameRequest struct {
	ID    int
	Input modelbind.ModelInput[*VehicleBodyName]
}
