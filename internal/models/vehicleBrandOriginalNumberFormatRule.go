package models

import (
	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const vehicleBrandOriginalNumberFormatRuleRelation = "public.vehicle_brand_original_number_format_rules"
const vehicleBrandOriginalNumberFormatRuleListRelation = "public.vehicle_brand_original_number_format_rules_list"

// VehicleBrandOriginalNumberFormatRule formats a simplified OEM article for one vehicle brand.
// Manual-only rules mark brands where automatic formatting is intentionally unavailable.
type VehicleBrandOriginalNumberFormatRule struct {
	ID             int     `json:"id" primaryKey:"true" srvCalc:"true"`
	VehicleBrandID int     `json:"vehicle_brand_id" required:"true"`
	MatchPattern   *string `json:"match_pattern"`
	Replacement    *string `json:"replacement"`
	Priority       int     `json:"priority" required:"true"`
	Description    string  `json:"description" required:"true"`
	ManualOnly     bool    `json:"manual_only" required:"true"`
	IsActive       bool    `json:"is_active" required:"true"`
}

func (m VehicleBrandOriginalNumberFormatRule) Relation() string {
	return vehicleBrandOriginalNumberFormatRuleRelation
}

func (m VehicleBrandOriginalNumberFormatRule) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

type VehicleBrandOriginalNumberFormatRuleList struct {
	ID             int     `json:"id" primaryKey:"true" srvCalc:"true"`
	VehicleBrandID int     `json:"vehicle_brand_id"`
	VehicleBrand   Ref     `json:"vehicle_brand"`
	MatchPattern   *string `json:"match_pattern"`
	Replacement    *string `json:"replacement"`
	Priority       int     `json:"priority"`
	Description    string  `json:"description"`
	ManualOnly     bool    `json:"manual_only"`
	IsActive       bool    `json:"is_active"`
}

func (m VehicleBrandOriginalNumberFormatRuleList) Relation() string {
	return vehicleBrandOriginalNumberFormatRuleListRelation
}

func (m VehicleBrandOriginalNumberFormatRuleList) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

type VehicleBrandOriginalNumberFormatRuleKey struct {
	ID int `json:"id" primaryKey:"true" required:"true"`
}

func (m VehicleBrandOriginalNumberFormatRuleKey) Relation() string {
	return vehicleBrandOriginalNumberFormatRuleRelation
}

type UpdateVehicleBrandOriginalNumberFormatRuleRequest struct {
	ID    int
	Input modelbind.ModelInput[*VehicleBrandOriginalNumberFormatRule]
}
