package models

import (
	"time"

	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const vehicleGroupRelation = "public.vehicle_groups"

// VehicleGroup is a normalized vehicle generation-level group.
type VehicleGroup struct {
	ID                     int                           `json:"id" primaryKey:"true" srvCalc:"true"`
	VehicleModelID         int                           `json:"vehicle_model_id" required:"true"`
	BrandDefaultName       VehicleDefaultName            `json:"brand_default_name" required:"true" enum:"vehicle_default_name"`
	ModelDefaultName       VehicleDefaultName            `json:"model_default_name" required:"true" enum:"vehicle_default_name"`
	GenerationNum          *int                          `json:"generation_num"`
	GenerationNumRoman     *string                       `json:"generation_num_roman" srvCalc:"true"`
	GenerationCode         *string                       `json:"generation_code"`
	GenerationNumDescrType VehicleGenerationNumDescrType `json:"generation_num_descr_type" required:"true" enum:"vehicle_generation_num_descr_type"`
	GenerationDescrType    VehicleGenerationDescrType    `json:"generation_descr_type" required:"true" enum:"vehicle_generation_descr_type"`
	Eurocode               *string                       `json:"eurocode"`
	ArticleNum             string                        `json:"article_num" required:"true"`
	IsActive               bool                          `json:"is_active" required:"true"`
	NameCache              string                        `json:"name_cache"`
	CreatedAt              time.Time                     `json:"created_at"`
	UpdatedAt              time.Time                     `json:"updated_at"`
}

func (m VehicleGroup) Relation() string {
	return vehicleGroupRelation
}

func (m VehicleGroup) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

type VehicleGroupKey struct {
	ID int `json:"id" primaryKey:"true" required:"true"`
}

func (m VehicleGroupKey) Relation() string {
	return vehicleGroupRelation
}

type UpdateVehicleGroupRequest struct {
	ID    int
	Input modelbind.ModelInput[*VehicleGroup]
}

type VehicleGroupBaseVariantInput struct {
	ArticleNum   string  `json:"article_num"`
	YearFrom     int     `json:"year_from"`
	YearTo       *int    `json:"year_to"`
	RegionCode   *string `json:"region_code"`
	RestylingNum int     `json:"restyling_num"`
	NameCache    string  `json:"name_cache"`
	IsActive     bool    `json:"is_active"`
}

type VehicleGroupCreateInput struct {
	VehicleModelID      int                           `json:"vehicle_model_id"`
	GenerationNum       *int                          `json:"generation_num"`
	GenerationCode      *string                       `json:"generation_code"`
	GenerationDescrType VehicleGenerationDescrType    `json:"generation_descr_type"`
	Eurocode            *string                       `json:"eurocode"`
	ArticleNum          string                        `json:"article_num"`
	IsActive            bool                          `json:"is_active"`
	NameCache           string                        `json:"name_cache"`
	BaseVariant         *VehicleGroupBaseVariantInput `json:"base_variant"`
}
