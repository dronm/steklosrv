package models

import (
	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const vehicleGroupGlassSummaryColumnRelation = "public.vehicle_group_glass_summary_columns"

// VehicleGroupGlassSummaryColumn defines one server-owned column in the
// expanded subgroup glass summary. The catalogue controls the exact display
// order, label, and whether a condition can be attached to the column.
type VehicleGroupGlassSummaryColumn struct {
	Code            string `json:"code" primaryKey:"true" required:"true"`
	Label           string `json:"label" required:"true"`
	SortOrder       int    `json:"sort_order" required:"true"`
	IsConditionable bool   `json:"is_conditionable" required:"true"`
}

func (m VehicleGroupGlassSummaryColumn) Relation() string {
	return vehicleGroupGlassSummaryColumnRelation
}

func (m VehicleGroupGlassSummaryColumn) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

// VehicleGroupGlassSummaryColumnKey is used for detail/update/delete WHERE clauses.
type VehicleGroupGlassSummaryColumnKey struct {
	Code string `json:"code" primaryKey:"true" required:"true"`
}

func (m VehicleGroupGlassSummaryColumnKey) Relation() string {
	return vehicleGroupGlassSummaryColumnRelation
}

type UpdateVehicleGroupGlassSummaryColumnRequest struct {
	Code  string
	Input modelbind.ModelInput[*VehicleGroupGlassSummaryColumn]
}
