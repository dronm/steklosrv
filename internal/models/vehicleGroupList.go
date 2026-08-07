package models

import (
	"time"

	wmodels "github.com/dronm/webapp/models"
)

const vehicleGroupListRelation = "public.vehicle_groups_list"

type VehicleGroupList struct {
	ID                     int                           `json:"id" primaryKey:"true" srvCalc:"true"`
	VehicleModelID         int                           `json:"vehicle_model_id"`
	VehicleBrandID         int                           `json:"vehicle_brand_id"`
	VehicleBrand           *Ref                          `json:"vehicle_brand"`
	VehicleModel           *Ref                          `json:"vehicle_model"`
	GenerationNum          *int                          `json:"generation_num"`
	GenerationNumRoman     *string                       `json:"generation_num_roman"`
	GenerationCode         *string                       `json:"generation_code"`
	GenerationNumDescrType VehicleGenerationNumDescrType `json:"generation_num_descr_type"`
	GenerationDescrType    VehicleGenerationDescrType    `json:"generation_descr_type"`
	Eurocode               *string                       `json:"eurocode"`
	ArticleNum             string                        `json:"article_num"`
	BaseVariant            *Ref                          `json:"base_variant"`
	VariantCount           int                           `json:"variant_count"`
	BodyCount              int                           `json:"body_count"`
	IsActive               bool                          `json:"is_active"`
	NameCache              string                        `json:"name_cache"`
	CreatedAt              time.Time                     `json:"created_at"`
	UpdatedAt              time.Time                     `json:"updated_at"`
}

func (m VehicleGroupList) Relation() string {
	return vehicleGroupListRelation
}

func (m VehicleGroupList) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}
