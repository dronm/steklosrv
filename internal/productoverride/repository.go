package productoverride

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/dronm/ds/v4"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/steklomarket/internal/productresolver"
)

func UpsertField(
	ctx context.Context,
	conn ds.Conn,
	productID int,
	field models.ProductOverrideField,
	value json.RawMessage,
	userID *int,
) (int, error) {
	if productID <= 0 {
		return 0, fmt.Errorf("product id is required")
	}
	if !field.IsValid() {
		return 0, fmt.Errorf("unsupported product override field %q", field)
	}

	candidate := productresolver.Candidate{}
	if err := ApplyFieldValue(&candidate, field, value); err != nil {
		return 0, err
	}

	var id int
	if err := conn.QueryRow(
		ctx,
		`
			INSERT INTO public.product_field_overrides (
				product_id,
				field_name,
				value,
				created_by,
				updated_by
			)
			VALUES ($1, $2, $3, $4, $4)
			ON CONFLICT (product_id, field_name) DO UPDATE
			SET
				value = EXCLUDED.value,
				updated_by = EXCLUDED.updated_by,
				updated_at = now()
			RETURNING id
		`,
		productID,
		field,
		value,
		userID,
	).Scan(&id); err != nil {
		return 0, fmt.Errorf("upsert product %d field %q override: %w", productID, field, err)
	}

	return id, nil
}

func DeleteField(
	ctx context.Context,
	conn ds.Conn,
	overrideID int,
) (int, models.ProductOverrideField, error) {
	var productID int
	var field models.ProductOverrideField
	if err := conn.QueryRow(
		ctx,
		`
			DELETE FROM public.product_field_overrides
			WHERE id = $1
			RETURNING product_id, field_name
		`,
		overrideID,
	).Scan(&productID, &field); err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return 0, "", ds.ErrNoRows
		}
		return 0, "", fmt.Errorf("delete product field override %d: %w", overrideID, err)
	}

	return productID, field, nil
}

func UpsertFeature(
	ctx context.Context,
	conn ds.Conn,
	productID int,
	featureCode string,
	value json.RawMessage,
	isRemoved bool,
	userID *int,
) (int, error) {
	featureCode = strings.TrimSpace(featureCode)
	if productID <= 0 {
		return 0, fmt.Errorf("product id is required")
	}
	if featureCode == "" {
		return 0, fmt.Errorf("glass feature code is required")
	}
	if isRemoved {
		value = nil
	} else if len(value) == 0 {
		return 0, fmt.Errorf("feature override value is required")
	}

	var id int
	if err := conn.QueryRow(
		ctx,
		`
			INSERT INTO public.product_feature_overrides (
				product_id,
				glass_feature_code,
				value,
				is_removed,
				created_by,
				updated_by
			)
			VALUES ($1, $2, $3, $4, $5, $5)
			ON CONFLICT (product_id, glass_feature_code) DO UPDATE
			SET
				value = EXCLUDED.value,
				is_removed = EXCLUDED.is_removed,
				updated_by = EXCLUDED.updated_by,
				updated_at = now()
			RETURNING id
		`,
		productID,
		featureCode,
		value,
		isRemoved,
		userID,
	).Scan(&id); err != nil {
		return 0, fmt.Errorf("upsert product %d feature %q override: %w", productID, featureCode, err)
	}

	return id, nil
}

func DeleteFeature(
	ctx context.Context,
	conn ds.Conn,
	overrideID int,
) (int, string, error) {
	var productID int
	var featureCode string
	if err := conn.QueryRow(
		ctx,
		`
			DELETE FROM public.product_feature_overrides
			WHERE id = $1
			RETURNING product_id, glass_feature_code
		`,
		overrideID,
	).Scan(&productID, &featureCode); err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return 0, "", ds.ErrNoRows
		}
		return 0, "", fmt.Errorf("delete product feature override %d: %w", overrideID, err)
	}

	return productID, featureCode, nil
}

// ReplaceFeatures converts a complete user-edited effective feature list into
// minimal per-feature differences from the latest parser-only candidate.
func ReplaceFeatures(
	ctx context.Context,
	conn ds.Conn,
	productID int,
	features []models.ProductFeature,
	userID *int,
) error {
	seen := make(map[string]any, len(features))
	for _, feature := range features {
		code := strings.TrimSpace(feature.GlassFeatureCode)
		if code == "" {
			return fmt.Errorf("glass feature code is required")
		}
		if _, exists := seen[code]; exists {
			return fmt.Errorf("glass feature %q is repeated", code)
		}
		seen[code] = feature.Value
	}

	parsed := productresolver.Candidate{}
	parsedCandidate, err := LoadLatestParsedCandidate(ctx, conn, productID)
	if err == nil {
		parsed = parsedCandidate
	} else if !errors.Is(err, ErrParsedCandidateNotFound) {
		return err
	}

	if _, err := conn.Exec(
		ctx,
		`DELETE FROM public.product_feature_overrides WHERE product_id = $1`,
		productID,
	); err != nil {
		return fmt.Errorf("clear product %d feature overrides: %w", productID, err)
	}

	parsedValues := make(map[string]any, len(parsed.Features))
	for _, feature := range parsed.Features {
		parsedValues[feature.GlassFeatureCode] = feature.Value
		userValue, exists := seen[feature.GlassFeatureCode]
		if !exists {
			if _, err := UpsertFeature(
				ctx,
				conn,
				productID,
				feature.GlassFeatureCode,
				nil,
				true,
				userID,
			); err != nil {
				return err
			}
			continue
		}
		if reflect.DeepEqual(normalizeJSONValue(feature.Value), normalizeJSONValue(userValue)) {
			continue
		}

		value, err := json.Marshal(userValue)
		if err != nil {
			return fmt.Errorf("encode feature %q override: %w", feature.GlassFeatureCode, err)
		}
		if _, err := UpsertFeature(
			ctx,
			conn,
			productID,
			feature.GlassFeatureCode,
			value,
			false,
			userID,
		); err != nil {
			return err
		}
	}

	for code, value := range seen {
		if _, exists := parsedValues[code]; exists {
			continue
		}
		data, err := json.Marshal(value)
		if err != nil {
			return fmt.Errorf("encode feature %q override: %w", code, err)
		}
		if _, err := UpsertFeature(ctx, conn, productID, code, data, false, userID); err != nil {
			return err
		}
	}

	return nil
}

func normalizeJSONValue(value any) any {
	data, err := json.Marshal(value)
	if err != nil {
		return value
	}
	decoded, err := decodeJSONValue(data)
	if err != nil {
		return value
	}
	return decoded
}
