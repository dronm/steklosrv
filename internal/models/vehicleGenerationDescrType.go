package models

type VehicleGenerationDescrType string

const (
	VehicleGenerationDescrTypeCode VehicleGenerationDescrType = "code"
	VehicleGenerationDescrTypeNum  VehicleGenerationDescrType = "num"
)

func VehicleGenerationDescrTypeValues() []string {
	return []string{
		string(VehicleGenerationDescrTypeCode),
		string(VehicleGenerationDescrTypeNum),
	}
}

func (v VehicleGenerationDescrType) IsValid() bool {
	switch v {
	case VehicleGenerationDescrTypeCode, VehicleGenerationDescrTypeNum:
		return true
	default:
		return false
	}
}

func (v VehicleGenerationDescrType) String() string {
	return string(v)
}
