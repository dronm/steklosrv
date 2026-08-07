package models

import (
	"time"

	wmodels "github.com/dronm/webapp/models"
)

const vehicleGroupVariantListRelation = "public.vehicle_group_variants_list"

type VehicleGroupVariantList struct {
	ID              int       `json:"id" primaryKey:"true" srvCalc:"true"`
	VehicleGroupID  int       `json:"vehicle_group_id"`
	VehicleGroup    *Ref      `json:"vehicle_group"`
	ArticleNum      string    `json:"article_num"`
	IsBase          bool      `json:"is_base"`
	YearFrom        int       `json:"year_from"`
	YearTo          *int      `json:"year_to"`
	RegionCode      *string   `json:"region_code"`
	RegionName      *string   `json:"region_name"`
	RestylingNum    int       `json:"restyling_num"`
	BodyCount       int       `json:"body_count"`
	TwinCount       int       `json:"twin_count"`
	NameCache       string    `json:"name_cache"`
	IsActive        bool      `json:"is_active"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
	RegionShortName *string   `json:"region_short_name"`
}

func (m VehicleGroupVariantList) Relation() string {
	return vehicleGroupVariantListRelation
}

func (m VehicleGroupVariantList) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}
