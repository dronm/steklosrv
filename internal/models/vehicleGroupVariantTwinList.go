package models

import (
	"time"

	wmodels "github.com/dronm/webapp/models"
)

const vehicleGroupVariantTwinListRelation = "public.vehicle_group_variant_twins_list"

type VehicleGroupVariantTwinList struct {
	VariantIDA          int       `json:"variant_id_a" primaryKey:"true"`
	VariantIDB          int       `json:"variant_id_b" primaryKey:"true"`
	VariantA            *Ref      `json:"variant_a"`
	VariantB            *Ref      `json:"variant_b"`
	CreatedByArticleNum *string   `json:"created_by_article_num"`
	CreatedAt           time.Time `json:"created_at"`
}

func (m VehicleGroupVariantTwinList) Relation() string {
	return vehicleGroupVariantTwinListRelation
}

func (m VehicleGroupVariantTwinList) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}
