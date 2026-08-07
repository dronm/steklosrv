// Package productfeatureparam validates, persists, and applies typed feature
// parameter values using PostgreSQL catalogue definitions as the source of truth.
package productfeatureparam

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/dronm/ds/v4"
	"github.com/dronm/steklomarket/internal/models"
)

type Querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) ds.Row
}

type Definition struct {
	Code               string
	ValueType          models.GlassFeatureParameterValueType
	AllowsMultiple     bool
	IsAlwaysApplicable bool
	IntegerMin         *int
	IntegerMax         *int
	IsActive           bool
}

func LoadDefinition(
	ctx context.Context,
	conn Querier,
	parameterCode string,
) (Definition, error) {
	parameterCode = strings.TrimSpace(parameterCode)
	result := Definition{}
	if parameterCode == "" {
		return result, fmt.Errorf("feature parameter code is required")
	}

	if err := conn.QueryRow(
		ctx,
		`
			SELECT
				code,
				value_type,
				allows_multiple,
				is_always_applicable,
				integer_min,
				integer_max,
				is_active
			FROM public.glass_feature_parameters
			WHERE code = $1
		`,
		parameterCode,
	).Scan(
		&result.Code,
		&result.ValueType,
		&result.AllowsMultiple,
		&result.IsAlwaysApplicable,
		&result.IntegerMin,
		&result.IntegerMax,
		&result.IsActive,
	); err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return result, fmt.Errorf("feature parameter %q does not exist", parameterCode)
		}
		return result, fmt.Errorf("load feature parameter %q: %w", parameterCode, err)
	}

	return result, nil
}

func ValidateResolvedValues(
	ctx context.Context,
	conn Querier,
	featureCodes []string,
	values []models.ProductFeatureParameterResolvedValue,
) error {
	seen := make(map[string]struct{}, len(values))
	for index := range values {
		value := &values[index]
		value.ParameterCode = strings.TrimSpace(value.ParameterCode)
		if value.ParameterCode == "" {
			return fmt.Errorf("feature parameter code is required")
		}
		if _, exists := seen[value.ParameterCode]; exists {
			return fmt.Errorf("feature parameter %q is repeated", value.ParameterCode)
		}
		seen[value.ParameterCode] = struct{}{}

		definition, err := LoadDefinition(ctx, conn, value.ParameterCode)
		if err != nil {
			return err
		}
		if !definition.IsActive {
			return fmt.Errorf("feature parameter %q is inactive", value.ParameterCode)
		}
		applicable, err := IsApplicable(ctx, conn, value.ParameterCode, featureCodes)
		if err != nil {
			return err
		}
		if !applicable {
			return fmt.Errorf("feature parameter %q is not applicable to the product features", value.ParameterCode)
		}
		requireActive := value.Source != models.ProductFeatureParameterValueSourceManual
		if err := validateResolvedValue(ctx, conn, definition, value, requireActive); err != nil {
			return err
		}
	}

	return nil
}

func validateResolvedValue(
	ctx context.Context,
	conn Querier,
	definition Definition,
	value *models.ProductFeatureParameterResolvedValue,
	requireActiveCatalogueValue bool,
) error {
	switch definition.ValueType {
	case models.GlassFeatureParameterValueTypeCatalogue:
		if value.IntegerValue != nil || value.BooleanValue != nil || value.TextValue != nil {
			return fmt.Errorf("feature parameter %q accepts catalogue values only", definition.Code)
		}
		codes := normalizeCodes(value.CatalogueValueCodes)
		if len(codes) == 0 {
			return fmt.Errorf("feature parameter %q requires a catalogue value", definition.Code)
		}
		if !definition.AllowsMultiple && len(codes) != 1 {
			return fmt.Errorf("feature parameter %q accepts one catalogue value", definition.Code)
		}
		for _, code := range codes {
			var exists bool
			if err := conn.QueryRow(
				ctx,
				`
					SELECT EXISTS (
						SELECT 1
						FROM public.glass_feature_parameter_values
						WHERE parameter_code = $1
							AND code = $2
							AND (NOT $3 OR is_active)
					)
				`,
				definition.Code,
				code,
				requireActiveCatalogueValue,
			).Scan(&exists); err != nil {
				return fmt.Errorf("validate catalogue value %s.%s: %w", definition.Code, code, err)
			}
			if !exists {
				if requireActiveCatalogueValue {
					return fmt.Errorf("unknown active catalogue value %s.%s", definition.Code, code)
				}
				return fmt.Errorf("unknown catalogue value %s.%s", definition.Code, code)
			}
		}
		value.CatalogueValueCodes = codes
	case models.GlassFeatureParameterValueTypeInteger:
		if value.IntegerValue == nil || len(value.CatalogueValueCodes) != 0 || value.BooleanValue != nil || value.TextValue != nil {
			return fmt.Errorf("feature parameter %q requires an integer value", definition.Code)
		}
		if definition.IntegerMin != nil && *value.IntegerValue < *definition.IntegerMin {
			return fmt.Errorf("feature parameter %q must be at least %d", definition.Code, *definition.IntegerMin)
		}
		if definition.IntegerMax != nil && *value.IntegerValue > *definition.IntegerMax {
			return fmt.Errorf("feature parameter %q must not exceed %d", definition.Code, *definition.IntegerMax)
		}
	case models.GlassFeatureParameterValueTypeBoolean:
		if value.BooleanValue == nil || len(value.CatalogueValueCodes) != 0 || value.IntegerValue != nil || value.TextValue != nil {
			return fmt.Errorf("feature parameter %q requires a boolean value", definition.Code)
		}
	case models.GlassFeatureParameterValueTypeText:
		if value.TextValue == nil || len(value.CatalogueValueCodes) != 0 || value.IntegerValue != nil || value.BooleanValue != nil {
			return fmt.Errorf("feature parameter %q requires a text value", definition.Code)
		}
		trimmed := strings.TrimSpace(*value.TextValue)
		if trimmed == "" {
			return fmt.Errorf("feature parameter %q requires a non-empty text value", definition.Code)
		}
		value.TextValue = &trimmed
	default:
		return fmt.Errorf("feature parameter %q has unsupported value type %q", definition.Code, definition.ValueType)
	}

	if !value.Source.IsValid() {
		value.Source = models.ProductFeatureParameterValueSourceParsed
	}
	return nil
}

func ReplaceEffectiveValues(
	ctx context.Context,
	conn ds.Conn,
	productID int,
	featureCodes []string,
	values []models.ProductFeatureParameterResolvedValue,
) error {
	if productID <= 0 {
		return fmt.Errorf("product id is required")
	}
	if err := ValidateResolvedValues(ctx, conn, featureCodes, values); err != nil {
		return err
	}

	if _, err := conn.Exec(
		ctx,
		`DELETE FROM public.product_feature_parameter_values WHERE product_id = $1`,
		productID,
	); err != nil {
		return fmt.Errorf("clear product %d feature parameter values: %w", productID, err)
	}

	for _, value := range values {
		source := value.Source
		if !source.IsValid() {
			source = models.ProductFeatureParameterValueSourceParsed
		}
		if len(value.CatalogueValueCodes) != 0 {
			for lineNum, code := range value.CatalogueValueCodes {
				if _, err := conn.Exec(
					ctx,
					`
						INSERT INTO public.product_feature_parameter_values (
							product_id,
							parameter_code,
							catalogue_value_id,
							source,
							line_num
						)
						SELECT
							$1,
							$2,
							value.id,
							$4,
							$5
						FROM public.glass_feature_parameter_values AS value
						WHERE value.parameter_code = $2
							AND value.code = $3
					`,
					productID,
					value.ParameterCode,
					code,
					source,
					lineNum,
				); err != nil {
					return fmt.Errorf("store product %d parameter %s=%s: %w", productID, value.ParameterCode, code, err)
				}
			}
			continue
		}

		if _, err := conn.Exec(
			ctx,
			`
				INSERT INTO public.product_feature_parameter_values (
					product_id,
					parameter_code,
					integer_value,
					boolean_value,
					text_value,
					source,
					line_num
				)
				VALUES ($1, $2, $3, $4, $5, $6, 0)
			`,
			productID,
			value.ParameterCode,
			value.IntegerValue,
			value.BooleanValue,
			value.TextValue,
			source,
		); err != nil {
			return fmt.Errorf("store product %d parameter %s: %w", productID, value.ParameterCode, err)
		}
	}

	return nil
}

func ApplyOverrides(
	ctx context.Context,
	conn ds.Conn,
	productID int,
	featureCodes []string,
	parsed []models.ProductFeatureParameterResolvedValue,
) ([]models.ProductFeatureParameterResolvedValue, error) {
	result := cloneValues(parsed)
	positions := make(map[string]int, len(result))
	for index, value := range result {
		positions[value.ParameterCode] = index
	}

	type overrideRow struct {
		parameterCode string
		rawValue      []byte
		isRemoved     bool
	}

	rows, err := conn.Query(
		ctx,
		`
			SELECT
				parameter_code,
				value,
				is_removed
			FROM public.product_feature_parameter_overrides
			WHERE product_id = $1
			ORDER BY parameter_code
		`,
		productID,
	)
	if err != nil {
		return nil, fmt.Errorf("query product %d feature parameter overrides: %w", productID, err)
	}
	defer rows.Close()

	overrides := make([]overrideRow, 0)
	for rows.Next() {
		item := overrideRow{}
		if err := rows.Scan(&item.parameterCode, &item.rawValue, &item.isRemoved); err != nil {
			return nil, fmt.Errorf("scan product %d feature parameter override: %w", productID, err)
		}
		item.rawValue = bytes.Clone(item.rawValue)
		overrides = append(overrides, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate product %d feature parameter overrides: %w", productID, err)
	}

	// ds.Conn wraps a single PostgreSQL connection. Read and close the outer
	// result set before DecodeOverrideValue starts catalogue queries.
	rows.Close()

	removed := make(map[string]struct{})
	manualOnly := make([]models.ProductFeatureParameterResolvedValue, 0)
	for _, item := range overrides {
		if item.isRemoved {
			removed[item.parameterCode] = struct{}{}
			continue
		}

		manual, err := DecodeOverrideValue(ctx, conn, item.parameterCode, item.rawValue)
		if err != nil {
			return nil, fmt.Errorf("decode product %d parameter %q override: %w", productID, item.parameterCode, err)
		}
		manual.Source = models.ProductFeatureParameterValueSourceManual
		manual.Rule = "manual feature parameter override"
		if index, exists := positions[item.parameterCode]; exists {
			result[index] = manual
		} else {
			manualOnly = append(manualOnly, manual)
		}
	}

	filtered := result[:0]
	for _, value := range result {
		if _, exists := removed[value.ParameterCode]; exists {
			continue
		}
		filtered = append(filtered, value)
	}
	sort.Slice(manualOnly, func(i, j int) bool {
		return manualOnly[i].ParameterCode < manualOnly[j].ParameterCode
	})
	filtered = append(filtered, manualOnly...)

	applicable := make([]models.ProductFeatureParameterResolvedValue, 0, len(filtered))
	for _, value := range filtered {
		isApplicable, err := IsApplicable(ctx, conn, value.ParameterCode, featureCodes)
		if err != nil {
			return nil, err
		}
		if isApplicable {
			applicable = append(applicable, value)
		}
	}
	if err := ValidateResolvedValues(ctx, conn, featureCodes, applicable); err != nil {
		return nil, err
	}
	return applicable, nil
}

func IsApplicable(
	ctx context.Context,
	conn Querier,
	parameterCode string,
	featureCodes []string,
) (bool, error) {
	parameterCode = strings.TrimSpace(parameterCode)
	featureCodes = normalizeCodes(featureCodes)
	if parameterCode == "" {
		return false, nil
	}

	var applicable bool
	if err := conn.QueryRow(
		ctx,
		`
			SELECT EXISTS (
				SELECT 1
				FROM public.glass_feature_parameters AS parameter
				WHERE parameter.code = $1
					AND parameter.is_active
					AND (
						parameter.is_always_applicable
						OR EXISTS (
							SELECT 1
							FROM public.glass_feature_parameter_features AS mapping
							WHERE mapping.parameter_code = parameter.code
								AND mapping.glass_feature_code = ANY($2::text[])
						)
					)
			)
		`,
		parameterCode,
		featureCodes,
	).Scan(&applicable); err != nil {
		return false, fmt.Errorf("check feature parameter %q applicability: %w", parameterCode, err)
	}
	return applicable, nil
}

func EncodeSetInputForDefinition(
	input models.ProductFeatureParameterSetInput,
	definition Definition,
) (json.RawMessage, error) {
	present := 0
	if len(input.CatalogueValueCodes) != 0 {
		present++
	}
	if input.IntegerValue != nil {
		present++
	}
	if input.BooleanValue != nil {
		present++
	}
	if input.TextValue != nil {
		present++
	}
	if present != 1 {
		return nil, fmt.Errorf("exactly one feature parameter value is required")
	}

	var value any
	switch definition.ValueType {
	case models.GlassFeatureParameterValueTypeCatalogue:
		codes := normalizeCodes(input.CatalogueValueCodes)
		if len(codes) == 0 {
			return nil, fmt.Errorf("catalogue value is required")
		}
		if definition.AllowsMultiple {
			value = codes
		} else {
			if len(codes) != 1 {
				return nil, fmt.Errorf("feature parameter %q accepts one catalogue value", definition.Code)
			}
			value = codes[0]
		}
	case models.GlassFeatureParameterValueTypeInteger:
		if input.IntegerValue == nil {
			return nil, fmt.Errorf("integer value is required")
		}
		value = *input.IntegerValue
	case models.GlassFeatureParameterValueTypeBoolean:
		if input.BooleanValue == nil {
			return nil, fmt.Errorf("boolean value is required")
		}
		value = *input.BooleanValue
	case models.GlassFeatureParameterValueTypeText:
		if input.TextValue == nil {
			return nil, fmt.Errorf("text value is required")
		}
		value = strings.TrimSpace(*input.TextValue)
		if value == "" {
			return nil, fmt.Errorf("text value is required")
		}
	default:
		return nil, fmt.Errorf("unsupported parameter value type %q", definition.ValueType)
	}

	data, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("encode feature parameter value: %w", err)
	}
	return data, nil
}

func EncodeSetInput(input models.ProductFeatureParameterSetInput) (json.RawMessage, error) {
	definition := Definition{
		Code:      "value",
		ValueType: models.GlassFeatureParameterValueTypeCatalogue,
	}
	if input.IntegerValue != nil {
		definition.ValueType = models.GlassFeatureParameterValueTypeInteger
	} else if input.BooleanValue != nil {
		definition.ValueType = models.GlassFeatureParameterValueTypeBoolean
	} else if input.TextValue != nil {
		definition.ValueType = models.GlassFeatureParameterValueTypeText
	} else if len(input.CatalogueValueCodes) > 1 {
		definition.AllowsMultiple = true
	}
	return EncodeSetInputForDefinition(input, definition)
}

func DecodeOverrideValue(
	ctx context.Context,
	conn Querier,
	parameterCode string,
	rawValue []byte,
) (models.ProductFeatureParameterResolvedValue, error) {
	return decodeOverrideValue(ctx, conn, parameterCode, rawValue, false)
}

func decodeOverrideValue(
	ctx context.Context,
	conn Querier,
	parameterCode string,
	rawValue []byte,
	requireActiveCatalogueValue bool,
) (models.ProductFeatureParameterResolvedValue, error) {
	definition, err := LoadDefinition(ctx, conn, parameterCode)
	if err != nil {
		return models.ProductFeatureParameterResolvedValue{}, err
	}
	result := models.ProductFeatureParameterResolvedValue{
		ParameterCode: parameterCode,
		Source:        models.ProductFeatureParameterValueSourceManual,
	}

	decoder := json.NewDecoder(bytes.NewReader(rawValue))
	decoder.UseNumber()
	switch definition.ValueType {
	case models.GlassFeatureParameterValueTypeCatalogue:
		if definition.AllowsMultiple {
			if err := decoder.Decode(&result.CatalogueValueCodes); err != nil {
				return result, err
			}
		} else {
			var code string
			if err := decoder.Decode(&code); err != nil {
				return result, err
			}
			result.CatalogueValueCodes = []string{code}
		}
	case models.GlassFeatureParameterValueTypeInteger:
		var number json.Number
		if err := decoder.Decode(&number); err != nil {
			return result, err
		}
		integer, err := number.Int64()
		if err != nil {
			return result, err
		}
		value := int(integer)
		result.IntegerValue = &value
	case models.GlassFeatureParameterValueTypeBoolean:
		var value bool
		if err := decoder.Decode(&value); err != nil {
			return result, err
		}
		result.BooleanValue = &value
	case models.GlassFeatureParameterValueTypeText:
		var value string
		if err := decoder.Decode(&value); err != nil {
			return result, err
		}
		result.TextValue = &value
	default:
		return result, fmt.Errorf("unsupported parameter value type %q", definition.ValueType)
	}

	if err := validateResolvedValue(ctx, conn, definition, &result, requireActiveCatalogueValue); err != nil {
		return result, err
	}
	return result, nil
}

func UpsertOverride(
	ctx context.Context,
	conn ds.Conn,
	productID int,
	parameterCode string,
	value json.RawMessage,
	isRemoved bool,
	userID *int,
) (int, error) {
	if productID <= 0 {
		return 0, fmt.Errorf("product id is required")
	}
	parameterCode = strings.TrimSpace(parameterCode)
	if parameterCode == "" {
		return 0, fmt.Errorf("feature parameter code is required")
	}
	if isRemoved {
		value = nil
	} else {
		if len(value) == 0 {
			return 0, fmt.Errorf("feature parameter override value is required")
		}
		if _, err := decodeOverrideValue(ctx, conn, parameterCode, value, true); err != nil {
			return 0, err
		}
	}

	var id int
	if err := conn.QueryRow(
		ctx,
		`
			INSERT INTO public.product_feature_parameter_overrides (
				product_id,
				parameter_code,
				value,
				is_removed,
				created_by,
				updated_by
			)
			VALUES ($1, $2, $3, $4, $5, $5)
			ON CONFLICT (product_id, parameter_code) DO UPDATE
			SET
				value = EXCLUDED.value,
				is_removed = EXCLUDED.is_removed,
				updated_by = EXCLUDED.updated_by,
				updated_at = now()
			RETURNING id
		`,
		productID,
		parameterCode,
		value,
		isRemoved,
		userID,
	).Scan(&id); err != nil {
		return 0, fmt.Errorf("upsert product %d feature parameter %q override: %w", productID, parameterCode, err)
	}
	return id, nil
}

func DeleteOverride(
	ctx context.Context,
	conn ds.Conn,
	productID int,
	parameterCode string,
) (int64, error) {
	tag, err := conn.Exec(
		ctx,
		`
			DELETE FROM public.product_feature_parameter_overrides
			WHERE product_id = $1
				AND parameter_code = $2
		`,
		productID,
		parameterCode,
	)
	if err != nil {
		return 0, fmt.Errorf("delete product %d feature parameter %q override: %w", productID, parameterCode, err)
	}
	return tag.RowsAffected(), nil
}

func cloneValues(values []models.ProductFeatureParameterResolvedValue) []models.ProductFeatureParameterResolvedValue {
	result := make([]models.ProductFeatureParameterResolvedValue, len(values))
	for index, value := range values {
		result[index] = value
		result[index].CatalogueValueCodes = append([]string(nil), value.CatalogueValueCodes...)
	}
	return result
}

func normalizeCodes(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	result := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, exists := seen[value]; exists {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}
