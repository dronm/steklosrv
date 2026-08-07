package models

type VehicleGenerationNumDescrType string

const (
	VehicleGenerationNumDescrTypeArab VehicleGenerationNumDescrType = "arab"
	VehicleGenerationNumDescrTypeRome VehicleGenerationNumDescrType = "rome"
)

func VehicleGenerationNumDescrTypeValues() []string {
	return []string{
		string(VehicleGenerationNumDescrTypeArab),
		string(VehicleGenerationNumDescrTypeRome),
	}
}

func (v VehicleGenerationNumDescrType) IsValid() bool {
	switch v {
	case VehicleGenerationNumDescrTypeArab, VehicleGenerationNumDescrTypeRome:
		return true
	default:
		return false
	}
}

func (v VehicleGenerationNumDescrType) String() string {
	return string(v)
}
