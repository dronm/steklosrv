package models

import (
	"time"

	wmodels "github.com/dronm/webapp/models"
)

const vehicleGroupBodyListRelation = "public.vehicle_group_bodies_list"

type VehicleGroupBodyList struct {
	ID                    int               `json:"id" primaryKey:"true" srvCalc:"true"`
	VehicleGroupVariantID int               `json:"vehicle_group_variant_id"`
	VehicleGroupVariant   *Ref              `json:"vehicle_group_variant"`
	VehicleGroup          *Ref              `json:"vehicle_group"`
	BodyTypeCode          *string           `json:"body_type_code"`
	BodyType              *CatalogueItemRef `json:"body_type"`
	SeriesCodes           []string          `json:"series_codes"`
	IndexCodes            []string          `json:"index_codes"`
	YearFrom              int               `json:"year_from"`
	YearTo                *int              `json:"year_to"`
	Name                  *string           `json:"name"`
	DescrCache            string            `json:"descr_cache"`
	IsActive              bool              `json:"is_active"`
	CreatedAt             time.Time         `json:"created_at"`
	UpdatedAt             time.Time         `json:"updated_at"`
}

func (m VehicleGroupBodyList) Relation() string {
	return vehicleGroupBodyListRelation
}

func (m VehicleGroupBodyList) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}
