package models

import "time"

type VehicleGroupCommonPhoto struct {
	Slot         string                  `json:"slot"`
	MediaAssetID string                  `json:"media_asset_id"`
	SourceItemID *int64                  `json:"source_item_id"`
	Logo         bool                    `json:"logo"`
	ImageURL     string                  `json:"image_url"`
	PreviewURL   string                  `json:"preview_url"`
	TemplateCode *string                 `json:"template_code"`
	Template     *MediaBankEntryResponse `json:"template"`
	GeneratedAt  time.Time               `json:"generated_at"`
}

type VehicleGroupCommonPhotos struct {
	VehicleGroupID int                       `json:"vehicle_group_id"`
	Photos         []VehicleGroupCommonPhoto `json:"photos"`
}
