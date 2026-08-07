package models

import (
	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const vehicleRegionRelation = "public.vehicle_regions"

// VehicleRegion is an editable vehicle market region catalogue entry.
type VehicleRegion struct {
	ID          int     `json:"id" primaryKey:"true" srvCalc:"true"`
	Code        string  `json:"code" required:"true"`
	Name        string  `json:"name" required:"true"`
	Description *string `json:"description"`
}

func (m VehicleRegion) Relation() string {
	return vehicleRegionRelation
}

func (m VehicleRegion) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

// VehicleRegionKey is used for detail/update/delete WHERE clauses.
type VehicleRegionKey struct {
	ID int `json:"id" primaryKey:"true" required:"true"`
}

func (m VehicleRegionKey) Relation() string {
	return vehicleRegionRelation
}

type UpdateVehicleRegionRequest struct {
	ID    int
	Input modelbind.ModelInput[*VehicleRegion]
}
