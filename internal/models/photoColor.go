package models

type PhotoColor string

const (
	PhotoColorClear    PhotoColor = "clear"
	PhotoColorBlue     PhotoColor = "blue"
	PhotoColorGreen    PhotoColor = "green"
	PhotoColorAthermal PhotoColor = "athermal"
	PhotoColorGray     PhotoColor = "gray"
	PhotoColorBronze   PhotoColor = "bronze"
)

func PhotoColorValues() []string {
	return []string{
		string(PhotoColorClear),
		string(PhotoColorBlue),
		string(PhotoColorGreen),
		string(PhotoColorAthermal),
		string(PhotoColorGray),
		string(PhotoColorBronze),
	}
}

func (v PhotoColor) IsValid() bool {
	switch v {
	case PhotoColorClear, PhotoColorBlue, PhotoColorGreen,
		PhotoColorAthermal, PhotoColorGray, PhotoColorBronze:
		return true
	default:
		return false
	}
}

func (v PhotoColor) String() string {
	return string(v)
}
