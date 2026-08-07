package models

import (
	"time"

	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const vehicleGroupVariantRelation = "public.vehicle_group_variants"

type VehicleGroupVariant struct {
	ID             int       `json:"id" primaryKey:"true" srvCalc:"true"`
	VehicleGroupID int       `json:"vehicle_group_id" required:"true"`
	ArticleNum     string    `json:"article_num" required:"true"`
	IsBase         bool      `json:"is_base" required:"true"`
	YearFrom       int       `json:"year_from" required:"true"`
	YearTo         *int      `json:"year_to"`
	RegionCode     *string   `json:"region_code"`
	RestylingNum   int       `json:"restyling_num" required:"true"`
	NameCache      string    `json:"name_cache"`
	IsActive       bool      `json:"is_active" required:"true"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (m VehicleGroupVariant) Relation() string {
	return vehicleGroupVariantRelation
}

func (m VehicleGroupVariant) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

type VehicleGroupVariantKey struct {
	ID int `json:"id" primaryKey:"true" required:"true"`
}

func (m VehicleGroupVariantKey) Relation() string {
	return vehicleGroupVariantRelation
}

type UpdateVehicleGroupVariantRequest struct {
	ID    int
	Input modelbind.ModelInput[*VehicleGroupVariant]
}

type VehicleGroupVariantMergeInput struct {
	TargetArticleNum string `json:"target_article_num"`
	OtherArticleNum  string `json:"other_article_num"`
}
