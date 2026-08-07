package models

import (
	"time"

	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const vehicleGroupVariantTwinRelation = "public.vehicle_group_variant_twins"

type VehicleGroupVariantTwin struct {
	VariantIDA          int       `json:"variant_id_a" primaryKey:"true" required:"true"`
	VariantIDB          int       `json:"variant_id_b" primaryKey:"true" required:"true"`
	CreatedByArticleNum *string   `json:"created_by_article_num"`
	CreatedAt           time.Time `json:"created_at"`
}

func (m VehicleGroupVariantTwin) Relation() string {
	return vehicleGroupVariantTwinRelation
}

func (m VehicleGroupVariantTwin) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

type VehicleGroupVariantTwinKey struct {
	VariantIDA int `json:"variant_id_a" primaryKey:"true" required:"true"`
	VariantIDB int `json:"variant_id_b" primaryKey:"true" required:"true"`
}

func (m VehicleGroupVariantTwinKey) Relation() string {
	return vehicleGroupVariantTwinRelation
}

type UpdateVehicleGroupVariantTwinRequest struct {
	VariantIDA int
	VariantIDB int
	Input      modelbind.ModelInput[*VehicleGroupVariantTwin]
}
