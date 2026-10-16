package models

import (
	"time"

	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const vehicleGroupBodyRelation = "public.vehicle_group_bodies"

type VehicleGroupBody struct {
	ID                    int       `json:"id" primaryKey:"true" srvCalc:"true"`
	VehicleGroupVariantID int       `json:"vehicle_group_variant_id" required:"true"`
	VehicleBodyTypeID     *int      `json:"vehicle_body_type_id" min:"1" max:"2147483647"`
	SeriesCodes           []string  `json:"series_codes"`
	IndexCodes            []string  `json:"index_codes"`
	YearFrom              int       `json:"year_from" required:"true"`
	YearTo                *int      `json:"year_to"`
	Name                  *string   `json:"name"`
	DescrCache            string    `json:"descr_cache"`
	IsActive              bool      `json:"is_active" required:"true"`
	CreatedAt             time.Time `json:"created_at"`
	UpdatedAt             time.Time `json:"updated_at"`
}

func (m VehicleGroupBody) Relation() string {
	return vehicleGroupBodyRelation
}

func (m VehicleGroupBody) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

type VehicleGroupBodyKey struct {
	ID int `json:"id" primaryKey:"true" required:"true"`
}

func (m VehicleGroupBodyKey) Relation() string {
	return vehicleGroupBodyRelation
}

type UpdateVehicleGroupBodyRequest struct {
	ID    int
	Input modelbind.ModelInput[*VehicleGroupBody]
}
