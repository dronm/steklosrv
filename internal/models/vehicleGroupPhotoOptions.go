package models

// VehicleGroupPhotoOptionContext describes only products with a current
// distribution target in this group. Product IDs explain each option's scope;
// Signature captures the semantics used to process option-dependent photos.
type VehicleGroupPhotoOptionContext struct {
	GlassKind       string                           `json:"glass_kind"`
	VehicleGroupID  int                              `json:"vehicle_group_id"`
	ProductCount    int                              `json:"product_count"`
	FirstProductID  *int                             `json:"first_product_id"`
	Signature       string                           `json:"signature"`
	Options         []VehicleGroupPhotoOption        `json:"options"`
	SummaryOptions  []VehicleGroupPhotoSummaryOption `json:"summary_options"`
	EquipmentLabels []string                         `json:"equipment_labels"`
	BrandProfiles   []VehicleGroupPhotoBrandProfile  `json:"brand_profiles"`
}

// VehicleGroupPhotoSummaryOption projects the first distributed product through
// the same option columns and display rules as the Glasses summary table.
type VehicleGroupPhotoSummaryOption struct {
	Code  string `json:"code"`
	Label string `json:"label"`
	Value string `json:"value"`
}

type VehicleGroupPhotoOption struct {
	Code         string `json:"code"`
	Label        string `json:"label"`
	ProductIDs   []int  `json:"product_ids"`
	ProductCount int    `json:"product_count"`
	AllProducts  bool   `json:"all_products"`
}

type VehicleGroupPhotoBrandProfile struct {
	Selection    VehicleGroupBrandPhotoSelection `json:"selection"`
	BrandName    string                          `json:"brand_name"`
	BrandCode    string                          `json:"brand_code"`
	ProductIDs   []int                           `json:"product_ids"`
	ProductCount int                             `json:"product_count"`
}

// PhotoOptionDependency is stored inside a processed photo's existing settings.
// It permits live review without replacing its pixels or deleting its sources.
type PhotoOptionDependency struct {
	Mode      string                           `json:"mode"`
	Signature string                           `json:"signature,omitempty"`
	Labels    []string                         `json:"labels,omitempty"`
	Brand     *VehicleGroupBrandPhotoSelection `json:"brand,omitempty"`
}
