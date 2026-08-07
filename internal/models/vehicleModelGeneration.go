package models

import (
	"time"

	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const vehicleModelGenerationRelation = "public.vehicle_model_generations"

// VehicleModelGeneration is an object model for insert/update and collection/detail selects.
type VehicleModelGeneration struct {
	ID             int       `json:"id" primaryKey:"true" srvCalc:"true"`
	VehicleModelID *int      `json:"vehicle_model_id"`
	GenerationNum  string    `json:"generation_num" required:"true"`
	YearFrom       *int      `json:"year_from"`
	YearTo         *int      `json:"year_to"`
	RestylingCode  *string    `json:"restyling_code"`
	RegionCode     *string    `json:"region_code"`
	DisplayName    *string    `json:"display_name"`
	AvitoTitleName *string    `json:"avito_title_name"`
	IsActive       bool      `json:"is_active" required:"true"`
	SortOrder      int       `json:"sort_order" required:"true"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (m VehicleModelGeneration) Relation() string {
	return vehicleModelGenerationRelation
}

func (m VehicleModelGeneration) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

// VehicleModelGenerationKey is used for detail/update/delete WHERE clauses.
type VehicleModelGenerationKey struct {
	ID int `json:"id" primaryKey:"true" required:"true"`
}

func (m VehicleModelGenerationKey) Relation() string {
	return vehicleModelGenerationRelation
}

type UpdateVehicleModelGenerationRequest struct {
	ID    int
	Input modelbind.ModelInput[*VehicleModelGeneration]
}
