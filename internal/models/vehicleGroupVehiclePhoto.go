package models

import (
	"encoding/json"
	"time"
)

// VehicleGroupPhotoVehicle is a persisted photo variant. Its ID survives source
// body edits, removal and reappearance; photos belong to the requested group.
// Selected subgroups without covered bodies use their own production years.
type VehicleGroupPhotoVehicle struct {
	ID                   int    `json:"id"`
	GlassKind            string `json:"glass_kind"`
	SourceVariantID      int    `json:"source_variant_id"`
	SourceVehicleGroupID int    `json:"source_vehicle_group_id"`
	RegionCode           string `json:"region_code"`
	RestylingNums        []int  `json:"restyling_nums"`
	BodyTypeID           *int   `json:"body_type_id"`
	BodyTypeName         string `json:"body_type_name"`
	Signature            string `json:"signature"`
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
	VehicleGroupID   int                          `json:"vehicle_group_id"`
	GlassKind        string                       `json:"glass_kind"`
	GlassCaption     string                       `json:"glass_caption"`
	GlassKinds       []VehicleGroupPhotoGlassKind `json:"glass_kinds"`
	Article          string                       `json:"article"`
	Brand            string                       `json:"brand"`
	Vehicles         []VehicleGroupPhotoVehicle   `json:"vehicles"`
	Photos           []VehicleGroupVehiclePhoto   `json:"photos"`
	AllSourceItemIDs []int64                      `json:"all_source_item_ids"`
	ArchivedVehicles []VehicleGroupPhotoVehicle   `json:"archived_vehicles"`
	ArchivedPhotos   []VehicleGroupVehiclePhoto   `json:"archived_photos"`
}

type VehicleGroupPhotoGlassKind struct {
	Code string `json:"code"`
	Name string `json:"name"`
}
