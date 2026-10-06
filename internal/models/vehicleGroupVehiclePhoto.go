package models

import (
	"encoding/json"
	"time"
)

// VehicleGroupPhotoVehicle is one distinct expanded Bodies vehicle. ID is the
// persistent source body ID, while photos belong to the requested owner group.
type VehicleGroupPhotoVehicle struct {
	ID                   int    `json:"id"`
	SourceVariantID      int    `json:"source_variant_id"`
	SourceVehicleGroupID int    `json:"source_vehicle_group_id"`
	Name                 string `json:"name"`
	CarName              string `json:"car_name"`
	RussianName          string `json:"russian_name"`
	YearFrom             int    `json:"year_from"`
	YearTo               *int   `json:"year_to"`
}

type VehicleGroupVehiclePhoto struct {
	VehicleID     int                     `json:"vehicle_id"`
	Slot          string                  `json:"slot"`
	MediaAssetID  string                  `json:"media_asset_id"`
	SourceItemID  *int64                  `json:"source_item_id"`
	Logo          bool                    `json:"logo"`
	ImageURL      string                  `json:"image_url"`
	PreviewURL    string                  `json:"preview_url"`
	Texts         []string                `json:"texts"`
	TemplateCode  *string                 `json:"template_code"`
	Template      *MediaBankEntryResponse `json:"template"`
	Settings      json.RawMessage         `json:"settings"`
	NeedsReview   bool                    `json:"needs_review"`
	ReviewReasons []string                `json:"review_reasons"`
	GeneratedAt   time.Time               `json:"generated_at"`
}

type VehicleGroupVehiclePhotos struct {
	VehicleGroupID int                        `json:"vehicle_group_id"`
	Article        string                     `json:"article"`
	Brand          string                     `json:"brand"`
	Vehicles       []VehicleGroupPhotoVehicle `json:"vehicles"`
	Photos         []VehicleGroupVehiclePhoto `json:"photos"`
}
