package models

type VehicleDefaultName string

const (
	VehicleDefaultNameRus VehicleDefaultName = "rus"
	VehicleDefaultNameLat VehicleDefaultName = "lat"
)

func VehicleDefaultNameValues() []string {
	return []string{
		string(VehicleDefaultNameRus),
		string(VehicleDefaultNameLat),
	}
}

func (v VehicleDefaultName) IsValid() bool {
	switch v {
	case VehicleDefaultNameRus, VehicleDefaultNameLat:
		return true
	default:
		return false
	}
}

func (v VehicleDefaultName) String() string {
	return string(v)
}

func IsValidVehicleDefaultName(v VehicleDefaultName) bool {
	return v.IsValid()
}
