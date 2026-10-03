package models

import "time"

// VehicleGroupPhotoSlot is a saved result, not a live choice from the bank.
type VehicleGroupPhotoSlot struct {
	MediaAssetID string    `json:"media_asset_id"`
	ImageURL     string    `json:"image_url"`
	PreviewURL   string    `json:"preview_url"`
	SourceCode   string    `json:"source_code"`
	SourceKind   string    `json:"source_kind"`
	GeneratedAt  time.Time `json:"generated_at"`
}

type VehicleGroupCertificateBinding struct {
	BindingID      int                    `json:"binding_id"`
	ProductID      int                    `json:"product_id"`
	Article        string                 `json:"article"`
	AGCCode        string                 `json:"agc_code"`
	HasCertificate bool                   `json:"has_certificate"`
	Photo          *VehicleGroupPhotoSlot `json:"photo"`
}

type VehicleGroupPhotos struct {
	VehicleGroupID      int                              `json:"vehicle_group_id"`
	Logo                bool                             `json:"logo"`
	Comparison          *VehicleGroupPhotoSlot           `json:"comparison"`
	Packaging           *VehicleGroupPhotoSlot           `json:"packaging"`
	Certificate         *VehicleGroupPhotoSlot           `json:"certificate"`
	CertificateBindings []VehicleGroupCertificateBinding `json:"certificate_bindings"`
}

type VehicleGroupPhotoSettingsRequest struct {
	VehicleGroupID int   `json:"-"`
	Logo           *bool `json:"logo"`
}

type VehicleGroupPhotoActionRequest struct {
	VehicleGroupID int    `json:"-"`
	Slot           string `json:"-"`
	BindingID      int    `json:"binding_id,omitempty"`
}
