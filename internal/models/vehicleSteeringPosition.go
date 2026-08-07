package models

import (
	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const vehicleSteeringPositionRelation = "public.vehicle_steering_positions"

// VehicleSteeringPosition is an editable reference catalogue entry.
type VehicleSteeringPosition struct {
	Code string `json:"code" primaryKey:"true" required:"true"`
	Name string `json:"name" required:"true"`
}

func (m VehicleSteeringPosition) Relation() string {
	return vehicleSteeringPositionRelation
}

func (m VehicleSteeringPosition) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

// VehicleSteeringPositionKey is used for detail/update/delete WHERE clauses.
type VehicleSteeringPositionKey struct {
	Code string `json:"code" primaryKey:"true" required:"true"`
}

func (m VehicleSteeringPositionKey) Relation() string {
	return vehicleSteeringPositionRelation
}

type UpdateVehicleSteeringPositionRequest struct {
	Code  string
	Input modelbind.ModelInput[*VehicleSteeringPosition]
}
