package models

import (
	"time"

	wmodels "github.com/dronm/webapp/models"
)

const vehicleGroupEffectiveBodyListRelation = "public.vehicle_group_effective_bodies_list"

type VehicleGroupEffectiveBodyList struct {
	ID                          int               `json:"id" primaryKey:"true" srvCalc:"true"`
	VehicleGroupVariantID       int               `json:"vehicle_group_variant_id"`
	VehicleGroupVariant         *Ref              `json:"vehicle_group_variant"`
	VehicleGroup                *Ref              `json:"vehicle_group"`
	SourceVehicleGroupVariantID int               `json:"source_vehicle_group_variant_id"`
	SourceVehicleGroupVariant   *Ref              `json:"source_vehicle_group_variant"`
	SourceArticleNum            string            `json:"source_article_num"`
	IsReference                 bool              `json:"is_reference"`
	BodyTypeCode                *string           `json:"body_type_code"`
	BodyType                    *CatalogueItemRef `json:"body_type"`
	SeriesCodes                 []string          `json:"series_codes"`
	IndexCodes                  []string          `json:"index_codes"`
	YearFrom                    int               `json:"year_from"`
	YearTo                      *int              `json:"year_to"`
	Name                        *string           `json:"name"`
	DescrCache                  string            `json:"descr_cache"`
	IsActive                    bool              `json:"is_active"`
	CreatedAt                   time.Time         `json:"created_at"`
	UpdatedAt                   time.Time         `json:"updated_at"`
}

func (m VehicleGroupEffectiveBodyList) Relation() string {
	return vehicleGroupEffectiveBodyListRelation
}

func (m VehicleGroupEffectiveBodyList) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}
