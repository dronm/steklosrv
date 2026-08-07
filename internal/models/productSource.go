package models

type ProductSource string

const (
	ProductSourceAgcCatalogue ProductSource = "agc_catalogue"
)

func ProductSourceValues() []string {
	return []string{
		string(ProductSourceAgcCatalogue),
	}
}

func (v ProductSource) IsValid() bool {
	switch v {
	case ProductSourceAgcCatalogue:
		return true
	default:
		return false
	}
}

func (v ProductSource) String() string {
	return string(v)
}
