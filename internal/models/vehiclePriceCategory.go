package models

import (
	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const vehiclePriceCategoryRelation = "public.vehicle_price_categories"

// VehiclePriceCategory is an object model for insert/update and collection/detail selects.
type VehiclePriceCategory struct {
	ID        int      `json:"id" primaryKey:"true" srvCalc:"true"`
	PriceFrom *float64 `json:"price_from"`
	PriceTo   *float64 `json:"price_to"`
}

func (m VehiclePriceCategory) Relation() string {
	return vehiclePriceCategoryRelation
}

func (m VehiclePriceCategory) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

// VehiclePriceCategoryKey is used for detail/update/delete WHERE clauses.
type VehiclePriceCategoryKey struct {
	ID int `json:"id" primaryKey:"true" required:"true"`
}

func (m VehiclePriceCategoryKey) Relation() string {
	return vehiclePriceCategoryRelation
}

type UpdateVehiclePriceCategoryRequest struct {
	ID    int
	Input modelbind.ModelInput[*VehiclePriceCategory]
}
