package models

// VehicleGroupBodyAnalogueListRequest identifies the vehicle group whose
// subgroup analogue summaries must be calculated.
type VehicleGroupBodyAnalogueListRequest struct {
	VehicleGroupID int `json:"vehicle_group_id"`
}

// VehicleGroupBodyAnalogue contains the compact analogue name shown below a
// subgroup body table and the expanded marketplace/search descriptions.
type VehicleGroupBodyAnalogue struct {
	VehicleGroupVariantID int      `json:"vehicle_group_variant_id"`
	Analogue              string   `json:"analogue"`
	Vehicles              []string `json:"vehicles"`
	// PhotoVehicles shares the expanded Bodies projection without changing its API.
	PhotoVehicles []VehicleGroupPhotoVehicle `json:"-"`
}
