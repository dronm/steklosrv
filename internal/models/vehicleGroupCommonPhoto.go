package models

import (
	"encoding/json"
	"time"
)

type VehicleGroupCommonPhoto struct {
	GlassKind     string                  `json:"glass_kind"`
	Slot          string                  `json:"slot"`
	MediaAssetID  string                  `json:"media_asset_id"`
	SourceItemID  *int64                  `json:"source_item_id"`
	Logo          bool                    `json:"logo"`
	ImageURL      string                  `json:"image_url"`
	PreviewURL    string                  `json:"preview_url"`
	TemplateCode  *string                 `json:"template_code"`
	Template      *MediaBankEntryResponse `json:"template"`
	SourceItemIDs []int64                 `json:"source_item_ids"`
	Settings      json.RawMessage         `json:"settings"`
	NeedsReview   bool                    `json:"needs_review"`
	ReviewReasons []string                `json:"review_reasons"`
	GeneratedAt   time.Time               `json:"generated_at"`
}

type VehicleGroupCommonPhotos struct {
	VehicleGroupID  int                              `json:"vehicle_group_id"`
	GlassKind       string                           `json:"glass_kind"`
	Photos          []VehicleGroupCommonPhoto        `json:"photos"`
	EquipmentLabels []string                         `json:"equipment_labels"`
	BrandDefaults   *VehicleGroupBrandPhotoSelection `json:"brand_defaults"`
	OptionContext   *VehicleGroupPhotoOptionContext  `json:"option_context"`
}
