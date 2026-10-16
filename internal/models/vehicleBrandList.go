package models

import (
	"time"

	wmodels "github.com/dronm/webapp/models"
)

const vehicleBrandListRelation = "public.vehicle_brands_list"

type VehicleBrandList struct {
	ID               int                `json:"id" primaryKey:"true" srvCalc:"true"`
	Name             string             `json:"name" required:"true"`
	NameShort        *string            `json:"name_short"`
	NameRus          string             `json:"name_rus" required:"true"`
	DefaultName      VehicleDefaultName `json:"default_name"`
	NameVariants     *string            `json:"name_variants"`
	Logo             *string            `json:"logo"`
	PopularityType   *Ref               `json:"popularity_types_ref"`
	PopularityTypeID *int               `json:"popularity_type_id"`
	CountryID        int                `json:"country_id" required:"true"`
	Country          *Ref               `json:"countries_ref"`
	ModelCount       int                `json:"model_count"`
	IsActive         bool               `json:"is_active" required:"true"`
	CreatedAt        time.Time          `json:"created_at"`
	UpdatedAt        time.Time          `json:"updated_at"`
}

func (m VehicleBrandList) Relation() string {
	return vehicleBrandListRelation
}

func (m VehicleBrandList) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}
