package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/dronm/ds/v4"
	"github.com/dronm/modelbind"
	"github.com/dronm/session"
	"github.com/dronm/steklomarket/internal/apperrors"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/steklomarket/internal/productfeatureparam"
	"github.com/dronm/steklomarket/internal/productoverride"
	"github.com/dronm/webapp"
	wmodels "github.com/dronm/webapp/models"
)

type ProductFeatureParameterService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewProductFeatureParameterService(ctx webapp.ServiceContext) any {
	return &ProductFeatureParameterService{DB: ctx.DB, Session: ctx.Session, QueryID: ctx.QueryID}
}

func RegisterProductFeatureParameterService() {
	webapp.MustRegisterService(
		"ProductFeatureParameter",
		&ProductFeatureParameterService{},
		NewProductFeatureParameterService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *ProductFeatureParameterService) List(
	ctx context.Context,
	productID int,
) ([]models.ProductFeatureParameterState, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if s.DB == nil {
		return nil, webapp.Internal("database is not initialized", nil)
	}
	if productID <= 0 {
		return nil, webapp.BadRequest("product id is required", nil)
	}

	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, fmt.Errorf("get primary connection: %w", err)
	}
	defer s.DB.Release(poolConn, connID)
	conn := poolConn.Conn()

	var exists bool
	if err := conn.QueryRow(
		ctx,
		`SELECT EXISTS (SELECT 1 FROM public.products WHERE id = $1)`,
		productID,
	).Scan(&exists); err != nil {
		return nil, fmt.Errorf("check product %d: %w", productID, err)
	}
	if !exists {
		return nil, webapp.NotFound("product not found", map[string]any{"id": productID})
	}

	rows, err := conn.Query(
		ctx,
		`
			WITH product_features AS (
				SELECT DISTINCT feature.value->>'glass_feature_code' AS code
				FROM public.products AS product
				CROSS JOIN LATERAL jsonb_array_elements(
					CASE
						WHEN jsonb_typeof(product.features) = 'array' THEN product.features
						ELSE '[]'::jsonb
					END
				) AS feature(value)
				WHERE product.id = $1
			)
			SELECT
				parameter.code,
				parameter.name_short,
				parameter.name,
				parameter.description,
				parameter.value_type,
				parameter.allows_multiple,
				parameter.is_always_applicable,
				parameter.integer_min,
				parameter.integer_max,
				parameter.sort_order,
				COALESCE(applicable.features, '[]'::jsonb),
				COALESCE(catalogue.values, '[]'::jsonb),
				COALESCE(effective.catalogue_codes, '[]'::jsonb),
				effective.integer_value,
				effective.boolean_value,
				effective.text_value,
				effective.source,
				EXISTS (
					SELECT 1
					FROM public.product_feature_parameter_overrides AS override
					WHERE override.product_id = $1
						AND override.parameter_code = parameter.code
				) AS has_manual_override,
				COALESCE((
					SELECT override.is_removed
					FROM public.product_feature_parameter_overrides AS override
					WHERE override.product_id = $1
						AND override.parameter_code = parameter.code
				), false) AS is_removed_override
			FROM public.glass_feature_parameters AS parameter
			LEFT JOIN LATERAL (
				SELECT jsonb_agg(mapping.glass_feature_code ORDER BY mapping.glass_feature_code) AS features
				FROM public.glass_feature_parameter_features AS mapping
				JOIN product_features AS feature
					ON feature.code = mapping.glass_feature_code
				WHERE mapping.parameter_code = parameter.code
			) AS applicable ON true
			LEFT JOIN LATERAL (
				SELECT jsonb_agg(
					jsonb_build_object(
						'id', value.id,
						'code', value.code,
						'name_short', value.name_short,
						'name', value.name,
						'description', value.description,
						'sort_order', value.sort_order
					)
					ORDER BY value.sort_order, value.id
				) AS values
				FROM public.glass_feature_parameter_values AS value
				WHERE value.parameter_code = parameter.code
					AND (
						value.is_active
						OR EXISTS (
							SELECT 1
							FROM public.product_feature_parameter_values AS current_value
							WHERE current_value.product_id = $1
								AND current_value.catalogue_value_id = value.id
						)
					)
			) AS catalogue ON true
			LEFT JOIN LATERAL (
				SELECT
					jsonb_agg(catalogue_value.code ORDER BY current_value.line_num, current_value.id)
						FILTER (WHERE catalogue_value.code IS NOT NULL) AS catalogue_codes,
					max(current_value.integer_value) AS integer_value,
					bool_or(current_value.boolean_value) FILTER (WHERE current_value.boolean_value IS NOT NULL) AS boolean_value,
					max(current_value.text_value) AS text_value,
					max(current_value.source) AS source
				FROM public.product_feature_parameter_values AS current_value
				LEFT JOIN public.glass_feature_parameter_values AS catalogue_value
					ON catalogue_value.id = current_value.catalogue_value_id
				WHERE current_value.product_id = $1
					AND current_value.parameter_code = parameter.code
			) AS effective ON true
			WHERE parameter.is_active
				AND (
					parameter.is_always_applicable
					OR jsonb_array_length(COALESCE(applicable.features, '[]'::jsonb)) > 0
					OR EXISTS (
						SELECT 1
						FROM public.product_feature_parameter_values AS current_value
						WHERE current_value.product_id = $1
							AND current_value.parameter_code = parameter.code
					)
				)
			ORDER BY parameter.sort_order, parameter.code
		`,
		productID,
	)
	if err != nil {
		return nil, fmt.Errorf("query product %d feature parameters: %w", productID, err)
	}
	defer rows.Close()

	result := make([]models.ProductFeatureParameterState, 0)
	for rows.Next() {
		item := models.ProductFeatureParameterState{}
		var featuresJSON []byte
		var catalogueJSON []byte
		var selectedJSON []byte
		var source *string
		if err := rows.Scan(
			&item.Code,
			&item.NameShort,
			&item.Name,
			&item.Description,
			&item.ValueType,
			&item.AllowsMultiple,
			&item.IsAlwaysApplicable,
			&item.IntegerMin,
			&item.IntegerMax,
			&item.SortOrder,
			&featuresJSON,
			&catalogueJSON,
			&selectedJSON,
			&item.IntegerValue,
			&item.BooleanValue,
			&item.TextValue,
			&source,
			&item.HasManualOverride,
			&item.IsRemovedOverride,
		); err != nil {
			return nil, fmt.Errorf("scan product %d feature parameter: %w", productID, err)
		}
		if source != nil {
			sourceValue := models.ProductFeatureParameterValueSource(*source)
			item.Source = &sourceValue
		}
		item.ApplicableFeatureCodes = make([]string, 0)
		item.CatalogueValues = make([]models.ProductFeatureParameterCatalogueValue, 0)
		item.SelectedCatalogueCodes = make([]string, 0)
		if err := json.Unmarshal(featuresJSON, &item.ApplicableFeatureCodes); err != nil {
			return nil, fmt.Errorf("decode applicable features for parameter %s: %w", item.Code, err)
		}
		if err := json.Unmarshal(catalogueJSON, &item.CatalogueValues); err != nil {
			return nil, fmt.Errorf("decode catalogue values for parameter %s: %w", item.Code, err)
		}
		if err := json.Unmarshal(selectedJSON, &item.SelectedCatalogueCodes); err != nil {
			return nil, fmt.Errorf("decode selected values for parameter %s: %w", item.Code, err)
		}
		result = append(result, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate product %d feature parameters: %w", productID, err)
	}
	return result, nil
}

func (s *ProductFeatureParameterService) Set(
	ctx context.Context,
	request models.ProductFeatureParameterSetRequest,
) ([]models.ProductFeatureParameterState, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if s.DB == nil {
		return nil, webapp.Internal("database is not initialized", nil)
	}
	if request.ProductID <= 0 || request.ParameterCode == "" {
		return nil, webapp.BadRequest("product id and parameter code are required", nil)
	}
	userID, err := loggedUserID(s.Session)
	if err != nil {
		return nil, err
	}
	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, fmt.Errorf("get primary connection: %w", err)
	}
	released := false
	defer func() {
		if !released {
			s.DB.Release(poolConn, connID)
		}
	}()
	conn := poolConn.Conn()

	err = withProductParseTransaction(ctx, conn, func() error {
		if err := lockProductForUpdate(ctx, conn, request.ProductID); err != nil {
			return err
		}
		definition, err := productfeatureparam.LoadDefinition(ctx, conn, request.ParameterCode)
		if err != nil {
			return webapp.BadRequest(err.Error(), nil)
		}
		if !definition.IsActive {
			return webapp.BadRequest("feature parameter is inactive", map[string]any{"parameter_code": request.ParameterCode})
		}
		featureCodes, err := loadProductFeatureCodes(ctx, conn, request.ProductID)
		if err != nil {
			return err
		}
		applicable, err := productfeatureparam.IsApplicable(
			ctx,
			conn,
			request.ParameterCode,
			featureCodes,
		)
		if err != nil {
			return err
		}
		if !applicable {
			return webapp.BadRequest(
				"feature parameter is not applicable to the product features",
				map[string]any{"parameter_code": request.ParameterCode},
			)
		}
		var value json.RawMessage
		if !request.Input.IsRemoved {
			value, err = productfeatureparam.EncodeSetInputForDefinition(request.Input, definition)
			if err != nil {
				return webapp.BadRequest(err.Error(), nil)
			}
		}
		if _, err := productfeatureparam.UpsertOverride(
			ctx,
			conn,
			request.ProductID,
			request.ParameterCode,
			value,
			request.Input.IsRemoved,
			userID,
		); err != nil {
			return webapp.BadRequest(err.Error(), nil)
		}
		return rebuildFeatureParameterValues(ctx, conn, request.ProductID)
	})
	if err != nil {
		return nil, err
	}

	s.DB.Release(poolConn, connID)
	released = true
	return s.List(ctx, request.ProductID)
}

func (s *ProductFeatureParameterService) Reset(
	ctx context.Context,
	request models.ProductFeatureParameterResetRequest,
) ([]models.ProductFeatureParameterState, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if s.DB == nil {
		return nil, webapp.Internal("database is not initialized", nil)
	}
	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, fmt.Errorf("get primary connection: %w", err)
	}
	released := false
	defer func() {
		if !released {
			s.DB.Release(poolConn, connID)
		}
	}()
	conn := poolConn.Conn()

	err = withProductParseTransaction(ctx, conn, func() error {
		if err := lockProductForUpdate(ctx, conn, request.ProductID); err != nil {
			return err
		}
		if _, err := productfeatureparam.DeleteOverride(
			ctx,
			conn,
			request.ProductID,
			request.ParameterCode,
		); err != nil {
			return err
		}
		return rebuildFeatureParameterValues(ctx, conn, request.ProductID)
	})
	if err != nil {
		return nil, err
	}

	s.DB.Release(poolConn, connID)
	released = true
	return s.List(ctx, request.ProductID)
}

func rebuildFeatureParameterValues(ctx context.Context, conn ds.Conn, productID int) error {
	featureCodes, err := loadProductFeatureCodes(ctx, conn, productID)
	if err != nil {
		return err
	}

	parsedValues := make([]models.ProductFeatureParameterResolvedValue, 0)
	parsed, err := productoverride.LoadLatestParsedCandidate(ctx, conn, productID)
	if err == nil {
		parsedValues = parsed.FeatureParameterValues
	} else if !errors.Is(err, productoverride.ErrParsedCandidateNotFound) {
		return err
	}

	effective, err := productfeatureparam.ApplyOverrides(
		ctx,
		conn,
		productID,
		featureCodes,
		parsedValues,
	)
	if err != nil {
		return err
	}
	return productfeatureparam.ReplaceEffectiveValues(
		ctx,
		conn,
		productID,
		featureCodes,
		effective,
	)
}

func loadProductFeatureCodes(ctx context.Context, conn ds.Conn, productID int) ([]string, error) {
	var rawFeatures []byte
	if err := conn.QueryRow(
		ctx,
		`SELECT COALESCE(to_jsonb(features), '[]'::jsonb) FROM public.products WHERE id = $1`,
		productID,
	).Scan(&rawFeatures); err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("product not found", map[string]any{"id": productID})
		}
		return nil, fmt.Errorf("load product %d features: %w", productID, err)
	}

	features := make(models.ProductFeatureList, 0)
	if err := json.Unmarshal(rawFeatures, &features); err != nil {
		return nil, fmt.Errorf("decode product %d features: %w", productID, err)
	}
	codes := make([]string, 0, len(features))
	for _, feature := range features {
		codes = append(codes, feature.GlassFeatureCode)
	}
	return codes, nil
}

func (s *ProductFeatureParameterService) ValueList(
	ctx context.Context,
	params modelbind.CollectionParams,
) (wmodels.CollectionResponse[*models.ProductFeatureParameterValueList], error) {
	if s.Session == nil {
		return wmodels.CollectionResponse[*models.ProductFeatureParameterValueList]{}, apperrors.SessionRequired()
	}
	if s.DB == nil {
		return wmodels.CollectionResponse[*models.ProductFeatureParameterValueList]{}, webapp.Internal("database is not initialized", nil)
	}
	rows, total, err := webapp.FetchCollectionModel(
		ctx,
		s.DB,
		&models.ProductFeatureParameterValueList{},
		params,
	)
	if err != nil {
		return wmodels.CollectionResponse[*models.ProductFeatureParameterValueList]{}, fmt.Errorf(
			"fetch product feature parameter value collection: %w",
			err,
		)
	}
	return wmodels.CollectionResponse[*models.ProductFeatureParameterValueList]{Rows: rows, Agg: total}, nil
}

func (s *ProductFeatureParameterService) ValueDetail(
	ctx context.Context,
	id int,
) (*models.ProductFeatureParameterValue, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if s.DB == nil {
		return nil, webapp.Internal("database is not initialized", nil)
	}
	result, err := webapp.FetchModel(
		ctx,
		s.DB,
		models.ProductFeatureParameterValueKey{ID: id},
		&models.ProductFeatureParameterValue{},
	)
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("product feature parameter value not found", map[string]any{"id": id})
		}
		return nil, fmt.Errorf("fetch product feature parameter value %d: %w", id, err)
	}
	return result, nil
}

type ProductFeatureParameterOverrideService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewProductFeatureParameterOverrideService(ctx webapp.ServiceContext) any {
	return &ProductFeatureParameterOverrideService{DB: ctx.DB, Session: ctx.Session, QueryID: ctx.QueryID}
}

func RegisterProductFeatureParameterOverrideService() {
	webapp.MustRegisterService(
		"ProductFeatureParameterOverride",
		&ProductFeatureParameterOverrideService{},
		NewProductFeatureParameterOverrideService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *ProductFeatureParameterOverrideService) List(
	ctx context.Context,
	params modelbind.CollectionParams,
) (wmodels.CollectionResponse[*models.ProductFeatureParameterOverride], error) {
	if s.Session == nil {
		return wmodels.CollectionResponse[*models.ProductFeatureParameterOverride]{}, apperrors.SessionRequired()
	}
	if s.DB == nil {
		return wmodels.CollectionResponse[*models.ProductFeatureParameterOverride]{}, webapp.Internal("database is not initialized", nil)
	}
	rows, total, err := webapp.FetchCollectionModel(ctx, s.DB, &models.ProductFeatureParameterOverride{}, params)
	if err != nil {
		return wmodels.CollectionResponse[*models.ProductFeatureParameterOverride]{}, fmt.Errorf("fetch product feature parameter override collection: %w", err)
	}
	return wmodels.CollectionResponse[*models.ProductFeatureParameterOverride]{Rows: rows, Agg: total}, nil
}

func (s *ProductFeatureParameterOverrideService) Detail(
	ctx context.Context,
	id int,
) (*models.ProductFeatureParameterOverride, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if s.DB == nil {
		return nil, webapp.Internal("database is not initialized", nil)
	}
	result, err := webapp.FetchModel(ctx, s.DB, models.ProductFeatureParameterOverrideKey{ID: id}, &models.ProductFeatureParameterOverride{})
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("product feature parameter override not found", map[string]any{"id": id})
		}
		return nil, fmt.Errorf("fetch product feature parameter override %d: %w", id, err)
	}
	return result, nil
}
