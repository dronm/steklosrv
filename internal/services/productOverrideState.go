package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/dronm/ds/v4"

	"github.com/dronm/steklomarket/internal/apperrors"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/steklomarket/internal/productoverride"
	"github.com/dronm/steklomarket/internal/productresolver"
	"github.com/dronm/webapp"
)

// ProductOverrideStateResponse exposes both parser-only suggestions and active
// manual decisions so clients can show provenance and reset controls.
type ProductOverrideStateResponse struct {
	ProductID                 int                                       `json:"product_id"`
	HasParsedCandidate        bool                                      `json:"has_parsed_candidate"`
	ParsedCandidate           *productresolver.Candidate                `json:"parsed_candidate"`
	FieldOverrides            []*models.ProductFieldOverride            `json:"field_overrides"`
	FeatureOverrides          []*models.ProductFeatureOverride          `json:"feature_overrides"`
	FeatureParameterOverrides []*models.ProductFeatureParameterOverride `json:"feature_parameter_overrides"`
}

func (s *ProductService) OverrideState(
	ctx context.Context,
	productID int,
) (*ProductOverrideStateResponse, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if productID <= 0 {
		return nil, webapp.BadRequest("product id is required", nil)
	}

	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, fmt.Errorf("get primary connection for product %d: %w", productID, err)
	}
	defer s.DB.Release(poolConn, connID)
	conn := poolConn.Conn()

	var existingID int
	if err := conn.QueryRow(
		ctx,
		`SELECT id FROM public.products WHERE id = $1`,
		productID,
	).Scan(&existingID); err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("product not found", map[string]any{"id": productID})
		}
		return nil, fmt.Errorf("fetch product %d: %w", productID, err)
	}

	result := &ProductOverrideStateResponse{
		ProductID:                 productID,
		FieldOverrides:            make([]*models.ProductFieldOverride, 0),
		FeatureOverrides:          make([]*models.ProductFeatureOverride, 0),
		FeatureParameterOverrides: make([]*models.ProductFeatureParameterOverride, 0),
	}

	parsedCandidate, err := productoverride.LoadLatestParsedCandidate(ctx, conn, productID)
	if err == nil {
		result.HasParsedCandidate = true
		result.ParsedCandidate = &parsedCandidate
	} else if !errors.Is(err, productoverride.ErrParsedCandidateNotFound) {
		return nil, err
	}

	fieldRows, err := conn.Query(
		ctx,
		`
			SELECT
				id,
				product_id,
				field_name,
				value,
				created_by,
				updated_by,
				created_at,
				updated_at
			FROM public.product_field_overrides
			WHERE product_id = $1
			ORDER BY field_name
		`,
		productID,
	)
	if err != nil {
		return nil, fmt.Errorf("query product %d field overrides: %w", productID, err)
	}
	for fieldRows.Next() {
		item := &models.ProductFieldOverride{}
		var value []byte
		if err := fieldRows.Scan(
			&item.ID,
			&item.ProductID,
			&item.FieldName,
			&value,
			&item.CreatedBy,
			&item.UpdatedBy,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			fieldRows.Close()
			return nil, fmt.Errorf("scan product %d field override: %w", productID, err)
		}
		item.Value = append(models.JSONValue(nil), value...)
		result.FieldOverrides = append(result.FieldOverrides, item)
	}
	if err := fieldRows.Err(); err != nil {
		fieldRows.Close()
		return nil, fmt.Errorf("iterate product %d field overrides: %w", productID, err)
	}
	fieldRows.Close()

	featureRows, err := conn.Query(
		ctx,
		`
			SELECT
				id,
				product_id,
				glass_feature_code,
				value,
				is_removed,
				created_by,
				updated_by,
				created_at,
				updated_at
			FROM public.product_feature_overrides
			WHERE product_id = $1
			ORDER BY glass_feature_code
		`,
		productID,
	)
	if err != nil {
		return nil, fmt.Errorf("query product %d feature overrides: %w", productID, err)
	}
	defer featureRows.Close()

	for featureRows.Next() {
		item := &models.ProductFeatureOverride{}
		var value []byte
		if err := featureRows.Scan(
			&item.ID,
			&item.ProductID,
			&item.GlassFeatureCode,
			&value,
			&item.IsRemoved,
			&item.CreatedBy,
			&item.UpdatedBy,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan product %d feature override: %w", productID, err)
		}
		item.Value = append(models.JSONValue(nil), value...)
		result.FeatureOverrides = append(result.FeatureOverrides, item)
	}
	if err := featureRows.Err(); err != nil {
		return nil, fmt.Errorf("iterate product %d feature overrides: %w", productID, err)
	}
	featureRows.Close()

	parameterRows, err := conn.Query(
		ctx,
		`
			SELECT
				id,
				product_id,
				parameter_code,
				value,
				is_removed,
				created_by,
				updated_by,
				created_at,
				updated_at
			FROM public.product_feature_parameter_overrides
			WHERE product_id = $1
			ORDER BY parameter_code
		`,
		productID,
	)
	if err != nil {
		return nil, fmt.Errorf("query product %d feature parameter overrides: %w", productID, err)
	}
	defer parameterRows.Close()

	for parameterRows.Next() {
		item := &models.ProductFeatureParameterOverride{}
		var value []byte
		if err := parameterRows.Scan(
			&item.ID,
			&item.ProductID,
			&item.ParameterCode,
			&value,
			&item.IsRemoved,
			&item.CreatedBy,
			&item.UpdatedBy,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan product %d feature parameter override: %w", productID, err)
		}
		if value != nil {
			item.Value = append(models.JSONValue(nil), value...)
		}
		result.FeatureParameterOverrides = append(result.FeatureParameterOverrides, item)
	}
	if err := parameterRows.Err(); err != nil {
		return nil, fmt.Errorf("iterate product %d feature parameter overrides: %w", productID, err)
	}

	return result, nil
}
