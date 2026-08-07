package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/dronm/ds/v4"
	"github.com/dronm/modelbind"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/steklomarket/internal/productoverride"
	"github.com/dronm/steklomarket/internal/productstore"
	"github.com/dronm/webapp"
)

type productUpdatePlan struct {
	setClauses            []string
	args                  []any
	hasParserOwnedChanges bool
}

func applyProductUpdateWithOverrides(
	ctx context.Context,
	conn ds.Conn,
	productID int,
	input modelbind.ModelInput[*models.Product],
	userID *int,
) (int64, error) {
	if input.Model == nil {
		return 0, webapp.BadRequest("product input is required", nil)
	}

	if err := rejectSourceControlledProductFields(input); err != nil {
		return 0, err
	}

	var lockedID int
	if err := conn.QueryRow(
		ctx,
		`SELECT id FROM public.products WHERE id = $1 FOR UPDATE`,
		productID,
	).Scan(&lockedID); err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return 0, webapp.NotFound("product not found", map[string]any{"id": productID})
		}
		return 0, fmt.Errorf("lock product %d: %w", productID, err)
	}

	plan := productUpdatePlan{args: []any{productID}}
	model := input.Model

	add := func(column string, value any) {
		plan.args = append(plan.args, value)
		plan.setClauses = append(
			plan.setClauses,
			fmt.Sprintf("%s = $%d", column, len(plan.args)),
		)
	}

	addOverride := func(
		field models.ProductOverrideField,
		column string,
		databaseValue any,
		jsonValue any,
	) error {
		data, err := json.Marshal(jsonValue)
		if err != nil {
			return fmt.Errorf("encode product %d %s override: %w", productID, field, err)
		}
		if _, err := productoverride.UpsertField(
			ctx,
			conn,
			productID,
			field,
			data,
			userID,
		); err != nil {
			return err
		}
		add(column, databaseValue)
		plan.hasParserOwnedChanges = true
		return nil
	}

	if input.IsPresent("product_class") {
		data, err := json.Marshal(model.ProductClass)
		if err != nil {
			return 0, fmt.Errorf("encode product class: %w", err)
		}
		if err := addOverride(
			models.ProductOverrideFieldProductClass,
			"product_class",
			json.RawMessage(data),
			model.ProductClass,
		); err != nil {
			return 0, err
		}
	}
	if input.IsPresent("product_brand_id") {
		if err := addOverride(
			models.ProductOverrideFieldProductBrandID,
			"product_brand_id",
			model.ProductBrandID,
			model.ProductBrandID,
		); err != nil {
			return 0, err
		}
	}
	if input.IsPresent("original_product_brand_id") {
		if err := addOverride(
			models.ProductOverrideFieldOriginalProductBrandID,
			"original_product_brand_id",
			model.OriginalProductBrandID,
			model.OriginalProductBrandID,
		); err != nil {
			return 0, err
		}
	}
	if input.IsPresent("supplier_id") {
		if err := addOverride(
			models.ProductOverrideFieldSupplierID,
			"supplier_id",
			model.SupplierID,
			model.SupplierID,
		); err != nil {
			return 0, err
		}
	}
	if input.IsPresent("features") {
		if err := productoverride.ReplaceFeatures(
			ctx,
			conn,
			productID,
			model.Features,
			userID,
		); err != nil {
			return 0, err
		}
		data, err := json.Marshal(model.Features)
		if err != nil {
			return 0, fmt.Errorf("encode product features: %w", err)
		}
		add("features", json.RawMessage(data))
		plan.hasParserOwnedChanges = true
	}
	if input.IsPresent("description") {
		if err := addOverride(
			models.ProductOverrideFieldDescription,
			"description",
			model.Description,
			model.Description,
		); err != nil {
			return 0, err
		}
	}
	if input.IsPresent("product_kind_id") {
		if err := addOverride(
			models.ProductOverrideFieldProductKindID,
			"product_kind_id",
			model.ProductKindID,
			model.ProductKindID,
		); err != nil {
			return 0, err
		}
	}
	if input.IsPresent("eurocode_glass_type_code") {
		if err := addOverride(
			models.ProductOverrideFieldEurocodeGlassTypeCode,
			"eurocode_glass_type_code",
			model.EurocodeGlassTypeCode,
			model.EurocodeGlassTypeCode,
		); err != nil {
			return 0, err
		}
	}
	if input.IsPresent("glass_manufacturing_type_code") {
		if err := addOverride(
			models.ProductOverrideFieldGlassManufacturingTypeCode,
			"glass_manufacturing_type_code",
			model.GlassManufacturingTypeCode,
			model.GlassManufacturingTypeCode,
		); err != nil {
			return 0, err
		}
	}
	if input.IsPresent("glass_mount_type_code") {
		if err := addOverride(
			models.ProductOverrideFieldGlassMountTypeCode,
			"glass_mount_type_code",
			model.GlassMountTypeCode,
			model.GlassMountTypeCode,
		); err != nil {
			return 0, err
		}
	}
	if input.IsPresent("product_width") {
		if err := addOverride(
			models.ProductOverrideFieldProductWidth,
			"product_width",
			model.ProductWidth,
			model.ProductWidth,
		); err != nil {
			return 0, err
		}
	}
	if input.IsPresent("product_height") {
		if err := addOverride(
			models.ProductOverrideFieldProductHeight,
			"product_height",
			model.ProductHeight,
			model.ProductHeight,
		); err != nil {
			return 0, err
		}
	}
	if input.IsPresent("product_weight") {
		if err := addOverride(
			models.ProductOverrideFieldProductWeight,
			"product_weight",
			model.ProductWeight,
			model.ProductWeight,
		); err != nil {
			return 0, err
		}
	}
	if input.IsPresent("vehicle_steering_position_code") {
		if err := addOverride(
			models.ProductOverrideFieldVehicleSteeringPosition,
			"vehicle_steering_position_code",
			model.VehicleSteeringPositionCode,
			model.VehicleSteeringPositionCode,
		); err != nil {
			return 0, err
		}
	}
	if input.IsPresent("glass_property") {
		properties := models.GlassPropertyList(
			append([]models.GlassProperty(nil), model.GlassProperty...),
		)
		if err := addOverride(
			models.ProductOverrideFieldGlassProperty,
			"glass_property",
			properties,
			model.GlassProperty,
		); err != nil {
			return 0, err
		}
	}
	if input.IsPresent("glass_color_code") {
		if err := addOverride(
			models.ProductOverrideFieldGlassColorCode,
			"glass_color_code",
			model.GlassColorCode,
			model.GlassColorCode,
		); err != nil {
			return 0, err
		}
	}
	if input.IsPresent("sun_strip_color_code") {
		if err := addOverride(
			models.ProductOverrideFieldSunStripColorCode,
			"sun_strip_color_code",
			model.SunStripColorCode,
			model.SunStripColorCode,
		); err != nil {
			return 0, err
		}
	}
	if input.IsPresent("source_tech_data") {
		if err := addOverride(
			models.ProductOverrideFieldSourceTechData,
			"source_tech_data",
			model.SourceTechData,
			model.SourceTechData,
		); err != nil {
			return 0, err
		}
	}
	if input.IsPresent("source_features") {
		if err := addOverride(
			models.ProductOverrideFieldSourceFeatures,
			"source_features",
			model.SourceFeatures,
			model.SourceFeatures,
		); err != nil {
			return 0, err
		}
	}
	if input.IsPresent("eurocode_features") {
		if err := addOverride(
			models.ProductOverrideFieldEurocodeFeatures,
			"eurocode_features",
			model.EurocodeFeatures,
			model.EurocodeFeatures,
		); err != nil {
			return 0, err
		}
	}
	if input.IsPresent("glass_change_code") {
		if err := addOverride(
			models.ProductOverrideFieldGlassChangeCode,
			"glass_change_code",
			model.GlassChangeCode,
			model.GlassChangeCode,
		); err != nil {
			return 0, err
		}
	}
	if input.IsPresent("sens_camera_window") {
		if err := addOverride(
			models.ProductOverrideFieldSensCameraWindow,
			"sens_camera_window",
			model.SensCameraWindow,
			model.SensCameraWindow,
		); err != nil {
			return 0, err
		}
	}

	// These fields are not parser-owned and remain ordinary product edits.
	if input.IsPresent("primary_original_num") {
		add("primary_original_num", model.PrimaryOriginalNum)
	}
	if input.IsPresent("normalized_original_nums") {
		add("normalized_original_nums", model.NormalizedOriginalNums)
	}
	if input.IsPresent("source_original_nums") {
		add("source_original_nums", model.SourceOriginalNums)
	}
	if input.IsPresent("processing_comment") {
		add("processing_comment", model.ProcessingComment)
	}
	if input.IsPresent("is_active") {
		add("is_active", model.IsActive)
	}

	if len(plan.setClauses) == 0 {
		return 0, webapp.BadRequest("no product fields were supplied", nil)
	}

	query := fmt.Sprintf(
		"UPDATE public.products SET %s, updated_at = now() WHERE id = $1",
		strings.Join(plan.setClauses, ", "),
	)
	tag, err := conn.Exec(ctx, query, plan.args...)
	if err != nil {
		return 0, fmt.Errorf("update product %d: %w", productID, err)
	}
	if tag.RowsAffected() == 0 {
		return 0, webapp.NotFound("product not found", map[string]any{"id": productID})
	}

	if plan.hasParserOwnedChanges {
		parsed, err := productoverride.LoadLatestParsedCandidate(ctx, conn, productID)
		if err == nil {
			effective, err := productoverride.Apply(ctx, conn, productID, parsed)
			if err != nil {
				return 0, err
			}
			id, err := productstore.Upsert(ctx, conn, effective)
			if err != nil {
				return 0, err
			}
			if id != productID {
				return 0, fmt.Errorf(
					"effective product upsert returned id %d instead of %d",
					id,
					productID,
				)
			}
			if err := productstore.SyncParsedBrandArticles(ctx, conn, productID, effective); err != nil {
				return 0, err
			}
		} else if !errors.Is(err, productoverride.ErrParsedCandidateNotFound) {
			return 0, err
		} else if input.IsPresent("features") {
			if err := rebuildFeatureParameterValues(ctx, conn, productID); err != nil {
				return 0, err
			}
		}
	}

	return tag.RowsAffected(), nil
}

func rejectSourceControlledProductFields(
	input modelbind.ModelInput[*models.Product],
) error {
	fields := []string{
		"product_source",
		"product_source_code",
		"article_num",
		"created_at",
		"updated_at",
	}
	for _, field := range fields {
		if input.IsPresent(field) {
			return webapp.BadRequest(
				fmt.Sprintf("product field %q is controlled by its source", field),
				map[string]any{"field": field},
			)
		}
	}

	if input.IsPresent("eurocode") {
		return webapp.BadRequest(
			"use the dedicated product Eurocode change operation",
			map[string]any{"field": "eurocode"},
		)
	}

	return nil
}
