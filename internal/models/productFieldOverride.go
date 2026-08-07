package models

import (
	"time"

	wmodels "github.com/dronm/webapp/models"
)

const productFieldOverrideRelation = "public.product_field_overrides"

type ProductOverrideField string

const (
	ProductOverrideFieldProductClass               ProductOverrideField = "product_class"
	ProductOverrideFieldProductBrandID             ProductOverrideField = "product_brand_id"
	ProductOverrideFieldOriginalProductBrandID     ProductOverrideField = "original_product_brand_id"
	ProductOverrideFieldSupplierID                 ProductOverrideField = "supplier_id"
	ProductOverrideFieldDescription                ProductOverrideField = "description"
	ProductOverrideFieldProductKindID              ProductOverrideField = "product_kind_id"
	ProductOverrideFieldEurocodeGlassTypeCode      ProductOverrideField = "eurocode_glass_type_code"
	ProductOverrideFieldGlassManufacturingTypeCode ProductOverrideField = "glass_manufacturing_type_code"
	ProductOverrideFieldGlassMountTypeCode         ProductOverrideField = "glass_mount_type_code"
	ProductOverrideFieldProductWidth               ProductOverrideField = "product_width"
	ProductOverrideFieldProductHeight              ProductOverrideField = "product_height"
	ProductOverrideFieldProductWeight              ProductOverrideField = "product_weight"
	ProductOverrideFieldVehicleSteeringPosition    ProductOverrideField = "vehicle_steering_position_code"
	ProductOverrideFieldGlassProperty              ProductOverrideField = "glass_property"
	ProductOverrideFieldGlassColorCode             ProductOverrideField = "glass_color_code"
	ProductOverrideFieldSunStripColorCode          ProductOverrideField = "sun_strip_color_code"
	ProductOverrideFieldSourceTechData             ProductOverrideField = "source_tech_data"
	ProductOverrideFieldSourceFeatures             ProductOverrideField = "source_features"
	ProductOverrideFieldEurocodeFeatures           ProductOverrideField = "eurocode_features"
	ProductOverrideFieldGlassChangeCode            ProductOverrideField = "glass_change_code"
	ProductOverrideFieldSensCameraWindow           ProductOverrideField = "sens_camera_window"
)

func ProductOverrideFieldValues() []string {
	return []string{
		string(ProductOverrideFieldProductClass),
		string(ProductOverrideFieldProductBrandID),
		string(ProductOverrideFieldOriginalProductBrandID),
		string(ProductOverrideFieldSupplierID),
		string(ProductOverrideFieldDescription),
		string(ProductOverrideFieldProductKindID),
		string(ProductOverrideFieldEurocodeGlassTypeCode),
		string(ProductOverrideFieldGlassManufacturingTypeCode),
		string(ProductOverrideFieldGlassMountTypeCode),
		string(ProductOverrideFieldProductWidth),
		string(ProductOverrideFieldProductHeight),
		string(ProductOverrideFieldProductWeight),
		string(ProductOverrideFieldVehicleSteeringPosition),
		string(ProductOverrideFieldGlassProperty),
		string(ProductOverrideFieldGlassColorCode),
		string(ProductOverrideFieldSunStripColorCode),
		string(ProductOverrideFieldSourceTechData),
		string(ProductOverrideFieldSourceFeatures),
		string(ProductOverrideFieldEurocodeFeatures),
		string(ProductOverrideFieldGlassChangeCode),
		string(ProductOverrideFieldSensCameraWindow),
	}
}

func (v ProductOverrideField) IsValid() bool {
	switch v {
	case ProductOverrideFieldProductClass,
		ProductOverrideFieldProductBrandID,
		ProductOverrideFieldOriginalProductBrandID,
		ProductOverrideFieldSupplierID,
		ProductOverrideFieldDescription,
		ProductOverrideFieldProductKindID,
		ProductOverrideFieldEurocodeGlassTypeCode,
		ProductOverrideFieldGlassManufacturingTypeCode,
		ProductOverrideFieldGlassMountTypeCode,
		ProductOverrideFieldProductWidth,
		ProductOverrideFieldProductHeight,
		ProductOverrideFieldProductWeight,
		ProductOverrideFieldVehicleSteeringPosition,
		ProductOverrideFieldGlassProperty,
		ProductOverrideFieldGlassColorCode,
		ProductOverrideFieldSunStripColorCode,
		ProductOverrideFieldSourceTechData,
		ProductOverrideFieldSourceFeatures,
		ProductOverrideFieldEurocodeFeatures,
		ProductOverrideFieldGlassChangeCode,
		ProductOverrideFieldSensCameraWindow:
		return true
	default:
		return false
	}
}

type ProductFieldOverride struct {
	ID        int                  `json:"id" primaryKey:"true" srvCalc:"true"`
	ProductID int                  `json:"product_id" required:"true"`
	FieldName ProductOverrideField `json:"field_name" required:"true"`
	Value     JSONValue            `json:"value"`
	CreatedBy *int                 `json:"created_by" srvCalc:"true"`
	UpdatedBy *int                 `json:"updated_by" srvCalc:"true"`
	CreatedAt time.Time            `json:"created_at" srvCalc:"true"`
	UpdatedAt time.Time            `json:"updated_at" srvCalc:"true"`
}

func (m ProductFieldOverride) Relation() string {
	return productFieldOverrideRelation
}

func (m ProductFieldOverride) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

type ProductFieldOverrideKey struct {
	ID int `json:"id" primaryKey:"true" required:"true"`
}

func (m ProductFieldOverrideKey) Relation() string {
	return productFieldOverrideRelation
}
