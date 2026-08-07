package models

import wmodels "github.com/dronm/webapp/models"

const glassFeaturePanelItemRelation = "public.glass_feature_panel_items_list"

// GlassFeaturePanelItem describes one fixed row in the compact glass-options
// panel layout. It is presentation metadata; it does not participate in
// Eurocode parsing or parameter applicability validation.
type GlassFeaturePanelItem struct {
	ID                 int     `json:"id" primaryKey:"true" srvCalc:"true"`
	PanelCode          string  `json:"panel_code"`
	PanelName          string  `json:"panel_name"`
	PanelSortOrder     int     `json:"panel_sort_order"`
	ItemType           string  `json:"item_type"`
	FeatureCode        *string `json:"feature_code"`
	ParameterCode      *string `json:"parameter_code"`
	StaticValue        *string `json:"static_value"`
	EurocodeOptionCode *string `json:"eurocode_option_code"`
	Label              string  `json:"label"`
	SortOrder          int     `json:"sort_order"`
}

func (m GlassFeaturePanelItem) Relation() string {
	return glassFeaturePanelItemRelation
}

func (m GlassFeaturePanelItem) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}
