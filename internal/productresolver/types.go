// Package productresolver combines normalized supplier data, parsed Eurocode
// facts, and reference dictionaries into a canonical product candidate.
package productresolver

import (
	"github.com/dronm/steklomarket/internal/eurocode"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/steklomarket/internal/productparse"
)

type IssueSeverity = productparse.IssueSeverity

const (
	IssueSeverityWarning = productparse.IssueSeverityWarning
	IssueSeverityError   = productparse.IssueSeverityError
)

type IssueCode = productparse.IssueCode

const (
	IssueCodeProductTypeConflict          IssueCode = "product_type_conflict"
	IssueCodeUnknownSourceProductType     IssueCode = "unknown_source_product_type"
	IssueCodeUnknownGlassColor            IssueCode = "unknown_glass_color"
	IssueCodeUnknownSunStripColor         IssueCode = "unknown_sun_strip_color"
	IssueCodeUnknownGlassChange           IssueCode = "unknown_glass_change"
	IssueCodeSteeringEvidenceConflict     IssueCode = "steering_evidence_conflict"
	IssueCodeSteeringGenerationUnresolved IssueCode = "steering_generation_unresolved"
	IssueCodeEurocodeOptionConflict       IssueCode = "eurocode_option_conflict"
	IssueCodeFeatureOptionMissing         IssueCode = "feature_option_missing"
	IssueCodeFeatureDescriptionMissing    IssueCode = "feature_description_missing"
)

const (
	IssueFieldEurocodeFeatures = "eurocode_features"
	IssueFieldDescription      = "description"
)

type DecisionSource string

const (
	DecisionSourceSourceData   DecisionSource = "source_data"
	DecisionSourceEurocode     DecisionSource = "eurocode"
	DecisionSourceReference    DecisionSource = "reference"
	DecisionSourceCombinedRule DecisionSource = "combined_rule"
	DecisionSourceDefault      DecisionSource = "default"
	DecisionSourceManual       DecisionSource = "manual"
)

type Confidence string

const (
	ConfidenceHigh   Confidence = "high"
	ConfidenceMedium Confidence = "medium"
	ConfidenceLow    Confidence = "low"
)

type Issue = productparse.Issue

type Decision struct {
	Field      string
	Source     DecisionSource
	Rule       string
	Value      any
	Evidence   []string
	Confidence Confidence
}

type ProductClass struct {
	IsSelected bool   `json:"is_selected"`
	Code       string `json:"code"`
}

type Feature struct {
	GlassFeatureCode    string         `json:"glass_feature_code"`
	Value               any            `json:"value"`
	EurocodeOptionCodes []string       `json:"eurocode_option_codes,omitempty"`
	Source              DecisionSource `json:"source"`
	Rule                string         `json:"rule"`
}

// Candidate contains canonical values resolved so far. Nullable fields remain
// nil when a value is not applicable or cannot be resolved safely.
type Candidate struct {
	ProductSource               models.ProductSource                          `json:"product_source"`
	ProductSourceCode           string                                        `json:"product_source_code"`
	Eurocode                    *string                                       `json:"eurocode"`
	EurocodeGlassType           *eurocode.GlassType                           `json:"eurocode_glass_type,omitempty"`
	ArticleNum                  string                                        `json:"article_num"`
	ProductBrandID              int                                           `json:"product_brand_id"`
	ProductBrandCode            string                                        `json:"product_brand_code"`
	OriginalProductBrandID      *int                                          `json:"original_product_brand_id"`
	ProductClass                []ProductClass                                `json:"product_class"`
	SupplierID                  int                                           `json:"supplier_id"`
	Features                    []Feature                                     `json:"features"`
	FeatureParameterValues      []models.ProductFeatureParameterResolvedValue `json:"feature_parameter_values"`
	Description                 *string                                       `json:"description"`
	ProductKindID               int                                           `json:"product_kind_id"`
	ProductKindCode             eurocode.ProductKind                          `json:"product_kind_code"`
	GlassManufacturingTypeCode  *string                                       `json:"glass_manufacturing_type_code"`
	GlassMountTypeCode          *string                                       `json:"glass_mount_type_code"`
	ProductWidthMM              *float64                                      `json:"product_width"`
	ProductHeightMM             *float64                                      `json:"product_height"`
	ProductWeightKG             *float64                                      `json:"product_weight"`
	VehicleSteeringPositionCode *string                                       `json:"vehicle_steering_position_code"`
	GlassProperty               []models.GlassProperty                        `json:"glass_property"`
	GlassColorID                *int                                          `json:"glass_color_id"`
	SunStripColorID             *int                                          `json:"sun_strip_color_id"`
	SourceTechData              *string                                       `json:"source_tech_data"`
	SourceFeatures              *string                                       `json:"source_features"`
	EurocodeFeatures            *string                                       `json:"eurocode_features"`
	GlassChangeCode             *string                                       `json:"glass_change_code"`
	SensCameraWindow            bool                                          `json:"sens_camera_window"`
	IsActive                    bool                                          `json:"is_active"`
}

type Result struct {
	Facts     eurocode.Facts
	Product   Candidate
	Decisions []Decision
	Issues    []Issue
}

type ProductBrandReference struct {
	ID                         int
	Code                       string
	Name                       string
	BrandGroupID               int
	GlassManufacturingTypeCode *string
	ProductClassCodeMain       string
	ProductClassCodeAlt        *string
}

type SupplierReference struct {
	ID   int
	Name string
}

type ProductKindReference struct {
	ID   int
	Code eurocode.ProductKind
	Name string
}

// CameraCalibrationResolution is the catalogue value selected by an active
// AGC calibration resolution rule. VehicleBrandID is nil for a generic rule.
type CameraCalibrationResolution struct {
	ValueCode               string
	RuleID                  int
	VehicleBrandID          *int
	AGCCalibrationSubstring string
}
