// Package productoverride applies persistent manual decisions after product
// parsing and before canonical product persistence.
package productoverride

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
	"github.com/dronm/steklomarket/internal/productfeatureparam"
	"github.com/dronm/steklomarket/internal/productresolver"
)

var ErrParsedCandidateNotFound = errors.New("parsed product candidate not found")

// Apply returns the effective candidate: the parser candidate plus all current
// field and feature overrides for productID.
func Apply(
	ctx context.Context,
	conn ds.Conn,
	productID int,
	parsed productresolver.Candidate,
) (productresolver.Candidate, error) {
	effective := cloneCandidate(parsed)
	if productID <= 0 {
		return effective, nil
	}

	rows, err := conn.Query(
		ctx,
		`
			SELECT
				field_name,
				value
			FROM public.product_field_overrides
			WHERE product_id = $1
			ORDER BY id
		`,
		productID,
	)
	if err != nil {
		return effective, fmt.Errorf("query product %d field overrides: %w", productID, err)
	}
	defer rows.Close()

	for rows.Next() {
		var fieldName string
		var value []byte
		if err := rows.Scan(&fieldName, &value); err != nil {
			return effective, fmt.Errorf("scan product %d field override: %w", productID, err)
		}

		if err := ApplyFieldValue(
			&effective,
			models.ProductOverrideField(fieldName),
			json.RawMessage(value),
		); err != nil {
			return effective, fmt.Errorf("apply product %d field override: %w", productID, err)
		}
	}
	if err := rows.Err(); err != nil {
		return effective, fmt.Errorf("iterate product %d field overrides: %w", productID, err)
	}

	// Close the field-override result set before issuing the feature and
	// feature-parameter queries on the same ds.Conn.
	rows.Close()

	features, err := applyFeatureOverrides(ctx, conn, productID, effective.Features)
	if err != nil {
		return effective, err
	}
	effective.Features = features

	parameterValues, err := productfeatureparam.ApplyOverrides(
		ctx,
		conn,
		productID,
		featureCodes(effective.Features),
		effective.FeatureParameterValues,
	)
	if err != nil {
		return effective, err
	}
	effective.FeatureParameterValues = parameterValues

	return effective, nil
}

// ApplyFieldValue validates and assigns one typed override to candidate.
func ApplyFieldValue(
	candidate *productresolver.Candidate,
	field models.ProductOverrideField,
	value json.RawMessage,
) error {
	if candidate == nil {
		return fmt.Errorf("candidate is required")
	}
	if !field.IsValid() {
		return fmt.Errorf("unsupported product override field %q", field)
	}
	if len(bytes.TrimSpace(value)) == 0 {
		return fmt.Errorf("override value for %q is required", field)
	}

	var err error
	switch field {
	case models.ProductOverrideFieldProductClass:
		err = json.Unmarshal(value, &candidate.ProductClass)
	case models.ProductOverrideFieldProductBrandID:
		err = json.Unmarshal(value, &candidate.ProductBrandID)
		if err == nil && candidate.ProductBrandID <= 0 {
			err = fmt.Errorf("value must be positive")
		}
	case models.ProductOverrideFieldOriginalProductBrandID:
		err = json.Unmarshal(value, &candidate.OriginalProductBrandID)
	case models.ProductOverrideFieldSupplierID:
		err = json.Unmarshal(value, &candidate.SupplierID)
		if err == nil && candidate.SupplierID <= 0 {
			err = fmt.Errorf("value must be positive")
		}
	case models.ProductOverrideFieldDescription:
		err = json.Unmarshal(value, &candidate.Description)
	case models.ProductOverrideFieldProductKindID:
		err = json.Unmarshal(value, &candidate.ProductKindID)
		if err == nil && candidate.ProductKindID <= 0 {
			err = fmt.Errorf("value must be positive")
		}
	case models.ProductOverrideFieldEurocodeGlassTypeCode:
		err = json.Unmarshal(value, &candidate.EurocodeGlassType)
	case models.ProductOverrideFieldGlassManufacturingTypeCode:
		err = json.Unmarshal(value, &candidate.GlassManufacturingTypeCode)
	case models.ProductOverrideFieldGlassMountTypeCode:
		err = json.Unmarshal(value, &candidate.GlassMountTypeCode)
	case models.ProductOverrideFieldProductWidth:
		err = json.Unmarshal(value, &candidate.ProductWidthMM)
	case models.ProductOverrideFieldProductHeight:
		err = json.Unmarshal(value, &candidate.ProductHeightMM)
	case models.ProductOverrideFieldProductWeight:
		err = json.Unmarshal(value, &candidate.ProductWeightKG)
	case models.ProductOverrideFieldVehicleSteeringPosition:
		err = json.Unmarshal(value, &candidate.VehicleSteeringPositionCode)
	case models.ProductOverrideFieldGlassProperty:
		err = json.Unmarshal(value, &candidate.GlassProperty)
		if err == nil {
			for _, property := range candidate.GlassProperty {
				if !property.IsValid() {
					err = fmt.Errorf("invalid glass property %q", property)
					break
				}
			}
		}
	case models.ProductOverrideFieldGlassColorCode:
		err = json.Unmarshal(value, &candidate.GlassColorCode)
	case models.ProductOverrideFieldSunStripColorCode:
		err = json.Unmarshal(value, &candidate.SunStripColorCode)
	case models.ProductOverrideFieldSourceTechData:
		err = json.Unmarshal(value, &candidate.SourceTechData)
	case models.ProductOverrideFieldSourceFeatures:
		err = json.Unmarshal(value, &candidate.SourceFeatures)
	case models.ProductOverrideFieldEurocodeFeatures:
		err = json.Unmarshal(value, &candidate.EurocodeFeatures)
	case models.ProductOverrideFieldGlassChangeCode:
		err = json.Unmarshal(value, &candidate.GlassChangeCode)
	case models.ProductOverrideFieldSensCameraWindow:
		err = json.Unmarshal(value, &candidate.SensCameraWindow)
	}
	if err != nil {
		return fmt.Errorf("invalid %s override value %s: %w", field, string(value), err)
	}

	return nil
}

func applyFeatureOverrides(
	ctx context.Context,
	conn ds.Conn,
	productID int,
	parsed []productresolver.Feature,
) ([]productresolver.Feature, error) {
	result := append([]productresolver.Feature(nil), parsed...)
	positions := make(map[string]int, len(result))
	for index, feature := range result {
		positions[feature.GlassFeatureCode] = index
	}

	rows, err := conn.Query(
		ctx,
		`
			SELECT
				glass_feature_code,
				value,
				is_removed
			FROM public.product_feature_overrides
			WHERE product_id = $1
			ORDER BY glass_feature_code
		`,
		productID,
	)
	if err != nil {
		return nil, fmt.Errorf("query product %d feature overrides: %w", productID, err)
	}
	defer rows.Close()

	removed := make(map[string]struct{})
	manualOnly := make([]productresolver.Feature, 0)

	for rows.Next() {
		var code string
		var rawValue []byte
		var isRemoved bool
		if err := rows.Scan(&code, &rawValue, &isRemoved); err != nil {
			return nil, fmt.Errorf("scan product %d feature override: %w", productID, err)
		}

		code = strings.TrimSpace(code)
		if isRemoved {
			removed[code] = struct{}{}
			continue
		}

		value, err := decodeJSONValue(rawValue)
		if err != nil {
			return nil, fmt.Errorf("decode product %d feature %q override: %w", productID, code, err)
		}

		manual := productresolver.Feature{
			GlassFeatureCode: code,
			Value:            value,
			Source:           productresolver.DecisionSourceManual,
			Rule:             "manual feature override",
		}
		if index, exists := positions[code]; exists {
			// A manual value override changes the effective value, but it does not
			// change which option letters are physically present in the Eurocode.
			manual.EurocodeOptionCodes = append(
				[]string(nil),
				result[index].EurocodeOptionCodes...,
			)
			result[index] = manual
		} else {
			manualOnly = append(manualOnly, manual)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate product %d feature overrides: %w", productID, err)
	}

	filtered := result[:0]
	for _, feature := range result {
		if _, exists := removed[feature.GlassFeatureCode]; exists {
			continue
		}
		filtered = append(filtered, feature)
	}

	sort.Slice(manualOnly, func(i, j int) bool {
		return manualOnly[i].GlassFeatureCode < manualOnly[j].GlassFeatureCode
	})
	filtered = append(filtered, manualOnly...)

	return filtered, nil
}

// LoadLatestParsedCandidate returns the latest parser-only candidate that had
// no blocking issues, even when a later failed or rejected parse became current.
func LoadLatestParsedCandidate(
	ctx context.Context,
	conn ds.Conn,
	productID int,
) (productresolver.Candidate, error) {
	var data []byte
	if err := conn.QueryRow(
		ctx,
		`
			SELECT candidate_snapshot
			FROM public.product_parse_results
			WHERE product_id = $1
				AND candidate_snapshot IS NOT NULL
				AND NOT EXISTS (
					SELECT 1
					FROM public.product_parse_issues AS issue
					WHERE issue.product_parse_result_id = product_parse_results.id
						AND issue.blocking
				)
			ORDER BY id DESC
			LIMIT 1
		`,
		productID,
	).Scan(&data); err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return productresolver.Candidate{}, ErrParsedCandidateNotFound
		}
		return productresolver.Candidate{}, fmt.Errorf(
			"load latest parsed candidate for product %d: %w",
			productID,
			err,
		)
	}

	candidate := productresolver.Candidate{}
	if err := json.Unmarshal(data, &candidate); err != nil {
		return productresolver.Candidate{}, fmt.Errorf(
			"decode latest parsed candidate for product %d: %w",
			productID,
			err,
		)
	}

	return candidate, nil
}

func featureCodes(features []productresolver.Feature) []string {
	result := make([]string, 0, len(features))
	for _, feature := range features {
		result = append(result, feature.GlassFeatureCode)
	}
	return result
}

func cloneCandidate(value productresolver.Candidate) productresolver.Candidate {
	result := value
	result.ProductClass = append([]productresolver.ProductClass(nil), value.ProductClass...)
	result.Features = make([]productresolver.Feature, len(value.Features))
	for index, feature := range value.Features {
		result.Features[index] = feature
		result.Features[index].EurocodeOptionCodes = append(
			[]string(nil),
			feature.EurocodeOptionCodes...,
		)
	}
	result.FeatureParameterValues = make(
		[]models.ProductFeatureParameterResolvedValue,
		len(value.FeatureParameterValues),
	)
	for index, parameterValue := range value.FeatureParameterValues {
		result.FeatureParameterValues[index] = parameterValue
		result.FeatureParameterValues[index].CatalogueValueCodes = append(
			[]string(nil),
			parameterValue.CatalogueValueCodes...,
		)
	}
	result.GlassProperty = append([]models.GlassProperty(nil), value.GlassProperty...)
	return result
}

func decodeJSONValue(data []byte) (any, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()

	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, err
	}
	return value, nil
}
