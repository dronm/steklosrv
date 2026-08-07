package models

import (
	"time"

	wmodels "github.com/dronm/webapp/models"
)

const glassFeatureParameterRelation = "public.glass_feature_parameters"

type GlassFeatureParameterValueType string

const (
	GlassFeatureParameterValueTypeCatalogue GlassFeatureParameterValueType = "catalogue"
	GlassFeatureParameterValueTypeInteger   GlassFeatureParameterValueType = "integer"
	GlassFeatureParameterValueTypeBoolean   GlassFeatureParameterValueType = "boolean"
	GlassFeatureParameterValueTypeText      GlassFeatureParameterValueType = "text"
)

func GlassFeatureParameterValueTypeValues() []string {
	return []string{
		string(GlassFeatureParameterValueTypeCatalogue),
		string(GlassFeatureParameterValueTypeInteger),
		string(GlassFeatureParameterValueTypeBoolean),
		string(GlassFeatureParameterValueTypeText),
	}
}

func (v GlassFeatureParameterValueType) IsValid() bool {
	switch v {
	case GlassFeatureParameterValueTypeCatalogue,
		GlassFeatureParameterValueTypeInteger,
		GlassFeatureParameterValueTypeBoolean,
		GlassFeatureParameterValueTypeText:
		return true
	default:
		return false
	}
}

func (v GlassFeatureParameterValueType) String() string {
	return string(v)
}

type GlassFeatureParameter struct {
	Code               string                         `json:"code" primaryKey:"true" required:"true"`
	NameShort          string                         `json:"name_short" required:"true"`
	Name               string                         `json:"name" required:"true"`
	Description        string                         `json:"description" required:"true"`
	ValueType          GlassFeatureParameterValueType `json:"value_type" required:"true" enum:"glass_feature_parameter_value_type"`
	AllowsMultiple     bool                           `json:"allows_multiple" required:"true"`
	IsAlwaysApplicable bool                           `json:"is_always_applicable" required:"true"`
	IntegerMin         *int                           `json:"integer_min"`
	IntegerMax         *int                           `json:"integer_max"`
	SortOrder          int                            `json:"sort_order" required:"true"`
	IsActive           bool                           `json:"is_active" required:"true"`
}

func (m GlassFeatureParameter) Relation() string {
	return glassFeatureParameterRelation
}

func (m GlassFeatureParameter) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

type GlassFeatureParameterKey struct {
	Code string `json:"code" primaryKey:"true" required:"true"`
}

func (m GlassFeatureParameterKey) Relation() string {
	return glassFeatureParameterRelation
}

const glassFeatureParameterFeatureRelation = "public.glass_feature_parameter_features"
const glassFeatureParameterFeatureListRelation = "public.glass_feature_parameter_features_list"

type GlassFeatureParameterFeature struct {
	ID               int    `json:"id" primaryKey:"true" srvCalc:"true"`
	ParameterCode    string `json:"parameter_code" required:"true"`
	GlassFeatureCode string `json:"glass_feature_code" required:"true"`
	IsRequired       bool   `json:"is_required" required:"true"`
}

func (m GlassFeatureParameterFeature) Relation() string {
	return glassFeatureParameterFeatureRelation
}

func (m GlassFeatureParameterFeature) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

type GlassFeatureParameterFeatureList struct {
	ID               int                `json:"id" primaryKey:"true" srvCalc:"true"`
	ParameterCode    string             `json:"parameter_code"`
	Parameter        ProductListCodeRef `json:"parameter"`
	GlassFeatureCode string             `json:"glass_feature_code"`
	GlassFeature     ProductListCodeRef `json:"glass_feature"`
	IsRequired       bool               `json:"is_required"`
}

func (m GlassFeatureParameterFeatureList) Relation() string {
	return glassFeatureParameterFeatureListRelation
}

func (m GlassFeatureParameterFeatureList) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

type GlassFeatureParameterFeatureKey struct {
	ID int `json:"id" primaryKey:"true" required:"true"`
}

func (m GlassFeatureParameterFeatureKey) Relation() string {
	return glassFeatureParameterFeatureRelation
}

const glassFeatureParameterValueRelation = "public.glass_feature_parameter_values"
const glassFeatureParameterValueListRelation = "public.glass_feature_parameter_values_list"

type GlassFeatureParameterValue struct {
	ID            int    `json:"id" primaryKey:"true" srvCalc:"true"`
	ParameterCode string `json:"parameter_code" required:"true"`
	Code          string `json:"code" required:"true"`
	NameShort     string `json:"name_short" required:"true"`
	Name          string `json:"name" required:"true"`
	Description   string `json:"description" required:"true"`
	SortOrder     int    `json:"sort_order" required:"true"`
	IsActive      bool   `json:"is_active" required:"true"`
}

func (m GlassFeatureParameterValue) Relation() string {
	return glassFeatureParameterValueRelation
}

func (m GlassFeatureParameterValue) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

type GlassFeatureParameterValueList struct {
	ID            int                `json:"id" primaryKey:"true" srvCalc:"true"`
	ParameterCode string             `json:"parameter_code"`
	Parameter     ProductListCodeRef `json:"parameter"`
	Code          string             `json:"code"`
	NameShort     string             `json:"name_short"`
	Name          string             `json:"name"`
	Description   string             `json:"description"`
	SortOrder     int                `json:"sort_order"`
	IsActive      bool               `json:"is_active"`
}

func (m GlassFeatureParameterValueList) Relation() string {
	return glassFeatureParameterValueListRelation
}

func (m GlassFeatureParameterValueList) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

type GlassFeatureParameterValueKey struct {
	ID int `json:"id" primaryKey:"true" required:"true"`
}

func (m GlassFeatureParameterValueKey) Relation() string {
	return glassFeatureParameterValueRelation
}

type ProductFeatureParameterValueSource string

const (
	ProductFeatureParameterValueSourceParsed ProductFeatureParameterValueSource = "parsed"
	ProductFeatureParameterValueSourceManual ProductFeatureParameterValueSource = "manual"
)

func ProductFeatureParameterValueSourceValues() []string {
	return []string{
		string(ProductFeatureParameterValueSourceParsed),
		string(ProductFeatureParameterValueSourceManual),
	}
}

func (v ProductFeatureParameterValueSource) IsValid() bool {
	switch v {
	case ProductFeatureParameterValueSourceParsed,
		ProductFeatureParameterValueSourceManual:
		return true
	default:
		return false
	}
}

// ProductFeatureParameterResolvedValue is the parser/effective candidate shape.
// CatalogueValueCodes contains one value for single-valued catalogue parameters
// and may contain several values only when the parameter allows it.
type ProductFeatureParameterResolvedValue struct {
	ParameterCode       string                             `json:"parameter_code"`
	CatalogueValueCodes []string                           `json:"catalogue_value_codes,omitempty"`
	IntegerValue        *int                               `json:"integer_value,omitempty"`
	BooleanValue        *bool                              `json:"boolean_value,omitempty"`
	TextValue           *string                            `json:"text_value,omitempty"`
	Source              ProductFeatureParameterValueSource `json:"source"`
	Rule                string                             `json:"rule"`
}

const productFeatureParameterValueRelation = "public.product_feature_parameter_values"
const productFeatureParameterValueListRelation = "public.product_feature_parameter_values_list"

type ProductFeatureParameterValue struct {
	ID               int                                `json:"id" primaryKey:"true" srvCalc:"true"`
	ProductID        int                                `json:"product_id" required:"true"`
	ParameterCode    string                             `json:"parameter_code" required:"true"`
	CatalogueValueID *int                               `json:"catalogue_value_id"`
	IntegerValue     *int                               `json:"integer_value"`
	BooleanValue     *bool                              `json:"boolean_value"`
	TextValue        *string                            `json:"text_value"`
	Source           ProductFeatureParameterValueSource `json:"source" enum:"product_feature_parameter_value_source"`
	LineNum          int                                `json:"line_num"`
	CreatedAt        time.Time                          `json:"created_at" srvCalc:"true"`
	UpdatedAt        time.Time                          `json:"updated_at" srvCalc:"true"`
}

func (m ProductFeatureParameterValue) Relation() string {
	return productFeatureParameterValueRelation
}

func (m ProductFeatureParameterValue) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

type ProductFeatureParameterValueList struct {
	ID               int                                `json:"id" primaryKey:"true" srvCalc:"true"`
	ProductID        int                                `json:"product_id"`
	ParameterCode    string                             `json:"parameter_code"`
	Parameter        ProductListCodeRef                 `json:"parameter"`
	CatalogueValueID *int                               `json:"catalogue_value_id"`
	CatalogueValue   *Ref                               `json:"catalogue_value"`
	IntegerValue     *int                               `json:"integer_value"`
	BooleanValue     *bool                              `json:"boolean_value"`
	TextValue        *string                            `json:"text_value"`
	Source           ProductFeatureParameterValueSource `json:"source"`
	LineNum          int                                `json:"line_num"`
	CreatedAt        time.Time                          `json:"created_at"`
	UpdatedAt        time.Time                          `json:"updated_at"`
}

func (m ProductFeatureParameterValueList) Relation() string {
	return productFeatureParameterValueListRelation
}

func (m ProductFeatureParameterValueList) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

type ProductFeatureParameterValueKey struct {
	ID int `json:"id" primaryKey:"true" required:"true"`
}

func (m ProductFeatureParameterValueKey) Relation() string {
	return productFeatureParameterValueRelation
}

const productFeatureParameterOverrideRelation = "public.product_feature_parameter_overrides"

type ProductFeatureParameterOverride struct {
	ID            int       `json:"id" primaryKey:"true" srvCalc:"true"`
	ProductID     int       `json:"product_id" required:"true"`
	ParameterCode string    `json:"parameter_code" required:"true"`
	Value         JSONValue `json:"value"`
	IsRemoved     bool      `json:"is_removed"`
	CreatedBy     *int      `json:"created_by" srvCalc:"true"`
	UpdatedBy     *int      `json:"updated_by" srvCalc:"true"`
	CreatedAt     time.Time `json:"created_at" srvCalc:"true"`
	UpdatedAt     time.Time `json:"updated_at" srvCalc:"true"`
}

func (m ProductFeatureParameterOverride) Relation() string {
	return productFeatureParameterOverrideRelation
}

func (m ProductFeatureParameterOverride) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

type ProductFeatureParameterOverrideKey struct {
	ID int `json:"id" primaryKey:"true" required:"true"`
}

func (m ProductFeatureParameterOverrideKey) Relation() string {
	return productFeatureParameterOverrideRelation
}

// ProductFeatureParameterSetInput is used by the product-specific edit API.
// Exactly one value family is accepted according to the parameter definition.
type ProductFeatureParameterSetInput struct {
	CatalogueValueCodes []string `json:"catalogue_value_codes"`
	IntegerValue        *int     `json:"integer_value"`
	BooleanValue        *bool    `json:"boolean_value"`
	TextValue           *string  `json:"text_value"`
	IsRemoved           bool     `json:"is_removed"`
}

type ProductFeatureParameterSetRequest struct {
	ProductID     int
	ParameterCode string
	Input         ProductFeatureParameterSetInput
}

type ProductFeatureParameterResetRequest struct {
	ProductID     int
	ParameterCode string
}

type ProductFeatureParameterCatalogueValue struct {
	ID          int    `json:"id"`
	Code        string `json:"code"`
	NameShort   string `json:"name_short"`
	Name        string `json:"name"`
	Description string `json:"description"`
	SortOrder   int    `json:"sort_order"`
}

type ProductFeatureParameterState struct {
	Code                   string                                  `json:"code"`
	NameShort              string                                  `json:"name_short"`
	Name                   string                                  `json:"name"`
	Description            string                                  `json:"description"`
	ValueType              GlassFeatureParameterValueType          `json:"value_type"`
	AllowsMultiple         bool                                    `json:"allows_multiple"`
	IsAlwaysApplicable     bool                                    `json:"is_always_applicable"`
	IntegerMin             *int                                    `json:"integer_min"`
	IntegerMax             *int                                    `json:"integer_max"`
	SortOrder              int                                     `json:"sort_order"`
	ApplicableFeatureCodes []string                                `json:"applicable_feature_codes"`
	CatalogueValues        []ProductFeatureParameterCatalogueValue `json:"catalogue_values"`
	SelectedCatalogueCodes []string                                `json:"selected_catalogue_value_codes"`
	IntegerValue           *int                                    `json:"integer_value"`
	BooleanValue           *bool                                   `json:"boolean_value"`
	TextValue              *string                                 `json:"text_value"`
	Source                 *ProductFeatureParameterValueSource     `json:"source"`
	HasManualOverride      bool                                    `json:"has_manual_override"`
	IsRemovedOverride      bool                                    `json:"is_removed_override"`
}
