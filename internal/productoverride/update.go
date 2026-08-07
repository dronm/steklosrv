package productoverride

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/dronm/ds/v4"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/steklomarket/internal/productresolver"
)

// UpdateFieldColumn applies one validated override directly to the effective
// products row. It is used only when no parser snapshot exists yet.
func UpdateFieldColumn(
	ctx context.Context,
	conn ds.Conn,
	productID int,
	field models.ProductOverrideField,
	value json.RawMessage,
) error {
	candidate := productresolver.Candidate{}
	if err := ApplyFieldValue(&candidate, field, value); err != nil {
		return err
	}

	column := ""
	var databaseValue any

	switch field {
	case models.ProductOverrideFieldProductClass:
		column = "product_class"
		data, err := json.Marshal(candidate.ProductClass)
		if err != nil {
			return fmt.Errorf("encode product class override: %w", err)
		}
		databaseValue = json.RawMessage(data)
	case models.ProductOverrideFieldProductBrandID:
		column = "product_brand_id"
		databaseValue = candidate.ProductBrandID
	case models.ProductOverrideFieldOriginalProductBrandID:
		column = "original_product_brand_id"
		databaseValue = candidate.OriginalProductBrandID
	case models.ProductOverrideFieldSupplierID:
		column = "supplier_id"
		databaseValue = candidate.SupplierID
	case models.ProductOverrideFieldDescription:
		column = "description"
		databaseValue = candidate.Description
	case models.ProductOverrideFieldProductKindID:
		column = "product_kind_id"
		databaseValue = candidate.ProductKindID
	case models.ProductOverrideFieldEurocodeGlassTypeCode:
		column = "eurocode_glass_type_code"
		databaseValue = candidate.EurocodeGlassType
	case models.ProductOverrideFieldGlassManufacturingTypeCode:
		column = "glass_manufacturing_type_code"
		databaseValue = candidate.GlassManufacturingTypeCode
	case models.ProductOverrideFieldGlassMountTypeCode:
		column = "glass_mount_type_code"
		databaseValue = candidate.GlassMountTypeCode
	case models.ProductOverrideFieldProductWidth:
		column = "product_width"
		databaseValue = candidate.ProductWidthMM
	case models.ProductOverrideFieldProductHeight:
		column = "product_height"
		databaseValue = candidate.ProductHeightMM
	case models.ProductOverrideFieldProductWeight:
		column = "product_weight"
		databaseValue = candidate.ProductWeightKG
	case models.ProductOverrideFieldVehicleSteeringPosition:
		column = "vehicle_steering_position_code"
		databaseValue = candidate.VehicleSteeringPositionCode
	case models.ProductOverrideFieldGlassProperty:
		column = "glass_property"
		databaseValue = models.GlassPropertyList(candidate.GlassProperty)
	case models.ProductOverrideFieldGlassColorCode:
		column = "glass_color_code"
		databaseValue = candidate.GlassColorCode
	case models.ProductOverrideFieldSunStripColorCode:
		column = "sun_strip_color_code"
		databaseValue = candidate.SunStripColorCode
	case models.ProductOverrideFieldSourceTechData:
		column = "source_tech_data"
		databaseValue = candidate.SourceTechData
	case models.ProductOverrideFieldSourceFeatures:
		column = "source_features"
		databaseValue = candidate.SourceFeatures
	case models.ProductOverrideFieldEurocodeFeatures:
		column = "eurocode_features"
		databaseValue = candidate.EurocodeFeatures
	case models.ProductOverrideFieldGlassChangeCode:
		column = "glass_change_code"
		databaseValue = candidate.GlassChangeCode
	case models.ProductOverrideFieldSensCameraWindow:
		column = "sens_camera_window"
		databaseValue = candidate.SensCameraWindow
	default:
		return fmt.Errorf("unsupported product override field %q", field)
	}

	tag, err := conn.Exec(
		ctx,
		fmt.Sprintf(
			"UPDATE public.products SET %s = $2, updated_at = now() WHERE id = $1",
			column,
		),
		productID,
		databaseValue,
	)
	if err != nil {
		return fmt.Errorf("apply product %d field %q override: %w", productID, field, err)
	}
	if tag.RowsAffected() == 0 {
		return ds.ErrNoRows
	}

	return nil
}
