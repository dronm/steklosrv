package models

import (
	"time"

	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const productRelation = "public.products"

type ProductClassList struct {
	IsSelected bool   `json:"is_selected"`
	Code       string `json:"code"`
}

type ProductFeature struct {
	GlassFeatureCode    string   `json:"glass_feature_code"`
	Value               any      `json:"value"`
	EurocodeOptionCodes []string `json:"eurocode_option_codes,omitempty"`
}

type ProductFeatureList []ProductFeature

func (p ProductFeatureList) CodeExists(code string) bool {
	for _, feature := range p {
		if feature.GlassFeatureCode == code {
			return true
		}
	}

	return false
}

// Product is the unified canonical product model.
type Product struct {
	ID                          int                `json:"id" primaryKey:"true" srvCalc:"true"`
	ProductSource               ProductSource      `json:"product_source" required:"true" enum:"product_source"`
	ProductSourceCode           string             `json:"product_source_code" required:"true"`
	Eurocode                    *string            `json:"eurocode"`
	EurocodeGlassTypeCode       *string            `json:"eurocode_glass_type_code"`
	ArticleNum                  string             `json:"article_num" required:"true"`
	ProductBrandID              int                `json:"product_brand_id" required:"true"`
	OriginalProductBrandID      *int               `json:"original_product_brand_id"`
	PrimaryOriginalNum          *string            `json:"primary_original_num"`
	NormalizedOriginalNums      []string           `json:"normalized_original_nums"`
	SourceOriginalNums          []string           `json:"source_original_nums"`
	ProcessingComment           *string            `json:"processing_comment"`
	ProductClass                []ProductClassList `json:"product_class" required:"true"`
	SupplierID                  int                `json:"supplier_id" required:"true"`
	Features                    []ProductFeature   `json:"features"`
	Description                 *string            `json:"description"`
	ProductKindID               int                `json:"product_kind_id" required:"true"`
	GlassManufacturingTypeCode  *string            `json:"glass_manufacturing_type_code"`
	GlassMountTypeCode          *string            `json:"glass_mount_type_code"`
	ProductWidth                *float64           `json:"product_width"`
	ProductHeight               *float64           `json:"product_height"`
	ProductWeight               *float64           `json:"product_weight"`
	VehicleSteeringPositionCode *string            `json:"vehicle_steering_position_code"`
	GlassProperty               GlassPropertyList  `json:"glass_property"`
	GlassColorCode              *string            `json:"glass_color_code"`
	SunStripColorCode           *string            `json:"sun_strip_color_code"`
	SourceTechData              *string            `json:"source_tech_data"`
	SourceFeatures              *string            `json:"source_features"`
	EurocodeFeatures            *string            `json:"eurocode_features"`
	GlassChangeCode             *string            `json:"glass_change_code"`
	SensCameraWindow            bool               `json:"sens_camera_window"`
	IsActive                    bool               `json:"is_active" required:"true"`
	CreatedAt                   time.Time          `json:"created_at"`
	UpdatedAt                   time.Time          `json:"updated_at"`
}

// ProductDetail extends the canonical product with read-only Eurocode history
// used by the VehicleGroup Glasses editor.
type ProductDetail struct {
	Product
	EurocodeAlternatives []string `json:"eurocode_alternatives"`
}

func (m Product) Relation() string {
	return productRelation
}

func (m Product) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

// ProductKey is used for detail/update/delete WHERE clauses.
type ProductKey struct {
	ID int `json:"id" primaryKey:"true" required:"true"`
}

func (m ProductKey) Relation() string {
	return productRelation
}

type UpdateProductRequest struct {
	ID    int
	Input modelbind.ModelInput[*Product]
}

// ProductEurocodeChange contains the manually supplied replacement Eurocode.
// It uses the products relation so the standard update-by-path binder can be
// reused without exposing the general Product update model.
type ProductEurocodeChange struct {
	Eurocode string `json:"eurocode" required:"true"`
}

func (m ProductEurocodeChange) Relation() string {
	return productRelation
}
