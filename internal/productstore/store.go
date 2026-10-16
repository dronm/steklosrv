// Package productstore persists resolved canonical products.
package productstore

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/dronm/ds/v4"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/steklomarket/internal/productfeatureparam"
	"github.com/dronm/steklomarket/internal/productresolver"
)

// Upsert inserts or updates a resolved product and returns its database ID.
// The caller controls the surrounding transaction.
// Manually maintained fields such as original_brand and processing_comment are
// deliberately excluded from both the parser candidate and the conflict update.
func Upsert(
	ctx context.Context,
	conn ds.Conn,
	candidate productresolver.Candidate,
) (int, error) {
	productClass, err := marshalProductClass(candidate.ProductClass)
	if err != nil {
		return 0, err
	}
	features, err := marshalFeatures(candidate.Features)
	if err != nil {
		return 0, err
	}

	properties := models.GlassPropertyList(
		append([]models.GlassProperty(nil), candidate.GlassProperty...),
	)

	var productID int
	if err := conn.QueryRow(
		ctx,
		`
			INSERT INTO public.products (
				product_source,
				product_source_code,
				eurocode,
				eurocode_glass_type_code,
				article_num,
				product_class,
				product_brand_id,
				original_product_brand_id,
				supplier_id,
				features,
				description,
				product_kind_id,
				glass_manufacturing_type_code,
				glass_mount_type_code,
				product_width,
				product_height,
				product_weight,
				vehicle_steering_position_code,
				glass_property,
				glass_color_id,
				sun_strip_color_id,
				source_tech_data,
				source_features,
				eurocode_features,
				glass_change_code,
				sens_camera_window,
				is_active
			)
			VALUES (
				$1, $2, $3, $4, $5, $6, $7, $8, $9, $10,
				$11, $12, $13, $14, $15, $16, $17, $18, $19, $20,
				$21, $22, $23, $24, $25, $26, $27
			)
			ON CONFLICT (product_source, product_source_code) DO UPDATE
			SET
				eurocode = EXCLUDED.eurocode,
				eurocode_glass_type_code = EXCLUDED.eurocode_glass_type_code,
				article_num = EXCLUDED.article_num,
				product_class = EXCLUDED.product_class,
				product_brand_id = EXCLUDED.product_brand_id,
				original_product_brand_id = EXCLUDED.original_product_brand_id,
				supplier_id = EXCLUDED.supplier_id,
				features = EXCLUDED.features,
				description = EXCLUDED.description,
				product_kind_id = EXCLUDED.product_kind_id,
				glass_manufacturing_type_code = EXCLUDED.glass_manufacturing_type_code,
				glass_mount_type_code = EXCLUDED.glass_mount_type_code,
				product_width = EXCLUDED.product_width,
				product_height = EXCLUDED.product_height,
				product_weight = EXCLUDED.product_weight,
				vehicle_steering_position_code = EXCLUDED.vehicle_steering_position_code,
				glass_property = EXCLUDED.glass_property,
				glass_color_id = EXCLUDED.glass_color_id,
				sun_strip_color_id = EXCLUDED.sun_strip_color_id,
				source_tech_data = EXCLUDED.source_tech_data,
				source_features = EXCLUDED.source_features,
				eurocode_features = EXCLUDED.eurocode_features,
				glass_change_code = EXCLUDED.glass_change_code,
				sens_camera_window = EXCLUDED.sens_camera_window,
				updated_at = now()
			RETURNING id
		`,
		candidate.ProductSource,
		candidate.ProductSourceCode,
		candidate.Eurocode,
		candidate.EurocodeGlassType,
		candidate.ArticleNum,
		productClass,
		candidate.ProductBrandID,
		candidate.OriginalProductBrandID,
		candidate.SupplierID,
		features,
		candidate.Description,
		candidate.ProductKindID,
		candidate.GlassManufacturingTypeCode,
		candidate.GlassMountTypeCode,
		candidate.ProductWidthMM,
		candidate.ProductHeightMM,
		candidate.ProductWeightKG,
		candidate.VehicleSteeringPositionCode,
		properties,
		candidate.GlassColorID,
		candidate.SunStripColorID,
		candidate.SourceTechData,
		candidate.SourceFeatures,
		candidate.EurocodeFeatures,
		candidate.GlassChangeCode,
		candidate.SensCameraWindow,
		candidate.IsActive,
	).Scan(&productID); err != nil {
		return 0, fmt.Errorf(
			"сохранить товар источника %s с кодом %q: %w",
			candidate.ProductSource,
			candidate.ProductSourceCode,
			err,
		)
	}

	if err := productfeatureparam.ReplaceEffectiveValues(
		ctx,
		conn,
		productID,
		featureCodes(candidate.Features),
		candidate.FeatureParameterValues,
	); err != nil {
		return 0, fmt.Errorf("sync product %d feature parameter values: %w", productID, err)
	}

	return productID, nil
}

func featureCodes(features []productresolver.Feature) []string {
	result := make([]string, 0, len(features))
	for _, feature := range features {
		result = append(result, feature.GlassFeatureCode)
	}
	return result
}

func marshalProductClass(values []productresolver.ProductClass) (json.RawMessage, error) {
	result := make([]models.ProductClassList, len(values))
	for index, value := range values {
		result[index] = models.ProductClassList{
			IsSelected: value.IsSelected,
			Code:       value.Code,
		}
	}

	data, err := json.Marshal(result)
	if err != nil {
		return nil, fmt.Errorf("сериализовать классы товара: %w", err)
	}

	return json.RawMessage(data), nil
}

func marshalFeatures(values []productresolver.Feature) (json.RawMessage, error) {
	result := make(models.ProductFeatureList, len(values))
	for index, value := range values {
		result[index] = models.ProductFeature{
			GlassFeatureCode:    value.GlassFeatureCode,
			Value:               value.Value,
			EurocodeOptionCodes: append([]string(nil), value.EurocodeOptionCodes...),
		}
	}

	data, err := json.Marshal(result)
	if err != nil {
		return nil, fmt.Errorf("сериализовать характеристики товара: %w", err)
	}

	return json.RawMessage(data), nil
}

// UpdateEurocodeDerivedFields updates only fields recalculated from the
// replacement Eurocode. Source data and manually maintained product fields are
// deliberately left unchanged.
func UpdateEurocodeDerivedFields(
	ctx context.Context,
	conn ds.Conn,
	productID int,
	candidate productresolver.Candidate,
) error {
	if productID <= 0 {
		return fmt.Errorf("product id is required")
	}

	features, err := marshalFeatures(candidate.Features)
	if err != nil {
		return err
	}

	properties := models.GlassPropertyList(
		append([]models.GlassProperty(nil), candidate.GlassProperty...),
	)

	if _, err := conn.Exec(
		ctx,
		`
			UPDATE public.products
			SET
				eurocode = $2,
				eurocode_glass_type_code = $3,
				features = $4,
				product_kind_id = $5,
				glass_manufacturing_type_code = $6,
				glass_mount_type_code = $7,
				vehicle_steering_position_code = $8,
				glass_property = $9,
				glass_color_id = $10,
				sun_strip_color_id = $11,
				eurocode_features = $12,
				glass_change_code = $13,
				sens_camera_window = $14,
				updated_at = now()
			WHERE id = $1
		`,
		productID,
		candidate.Eurocode,
		candidate.EurocodeGlassType,
		features,
		candidate.ProductKindID,
		candidate.GlassManufacturingTypeCode,
		candidate.GlassMountTypeCode,
		candidate.VehicleSteeringPositionCode,
		properties,
		candidate.GlassColorID,
		candidate.SunStripColorID,
		candidate.EurocodeFeatures,
		candidate.GlassChangeCode,
		candidate.SensCameraWindow,
	); err != nil {
		return fmt.Errorf("update Eurocode-derived fields for product %d: %w", productID, err)
	}

	if err := productfeatureparam.ReplaceEffectiveValues(
		ctx,
		conn,
		productID,
		featureCodes(candidate.Features),
		candidate.FeatureParameterValues,
	); err != nil {
		return fmt.Errorf("sync product %d feature parameter values: %w", productID, err)
	}

	return nil
}
