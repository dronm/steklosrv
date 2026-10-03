package models

import "time"

type VehicleGroupSubgroupPhoto struct {
	VariantID    int                     `json:"variant_id"`
	Slot         string                  `json:"slot"`
	MediaAssetID string                  `json:"media_asset_id"`
	SourceItemID *int64                  `json:"source_item_id"`
	Logo         bool                    `json:"logo"`
	ImageURL     string                  `json:"image_url"`
	PreviewURL   string                  `json:"preview_url"`
	Texts        []string                `json:"texts"`
	TemplateCode *string                 `json:"template_code"`
	Template     *MediaBankEntryResponse `json:"template"`
	GeneratedAt  time.Time               `json:"generated_at"`
}

type VehicleGroupSubgroupPhotos struct {
	Article     string                      `json:"article"`
	Brand       string                      `json:"brand"`
	RussianName string                      `json:"russian_name"`
	Variants    []VehicleGroupGlassVariant  `json:"variants"`
	Photos      []VehicleGroupSubgroupPhoto `json:"photos"`
}
