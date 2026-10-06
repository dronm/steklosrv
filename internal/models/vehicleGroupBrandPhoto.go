package models

type VehicleGroupBrandPhotoSelection struct {
	ProductBrandID  int        `json:"product_brand_id"`
	PhotoColor      PhotoColor `json:"photo_color"`
	IsAcoustic      bool       `json:"is_acoustic"`
	HasHUD          bool       `json:"has_hud"`
	HasFullHeatWire bool       `json:"has_full_heat_wire"`
}
