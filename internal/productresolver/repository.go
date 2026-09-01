package productresolver

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/dronm/ds/v4"
	"github.com/dronm/steklomarket/internal/eurocode"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/steklomarket/internal/productfeatureparam"
)

var (
	ErrProductBrandNotFound = errors.New("product brand not found")
	ErrSupplierNotFound     = errors.New("supplier not found")
	ErrProductKindNotFound  = errors.New("product kind not found")
)

// StandardSunStripCodes are the codes explicitly defined by the parsing rules.
// Database values are merged with this list when constructing a resolver so a
// missing dictionary row becomes a review issue rather than an option-parsing error.
var StandardSunStripCodes = []string{"BL", "BZ", "GN", "GY", "YD"}

// Querier is implemented by ds connections, transactions, and ds.Conn.
type Querier interface {
	Query(ctx context.Context, sql string, args ...any) (ds.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) ds.Row
}

type PostgreSQLRepository struct {
	conn Querier
}

func NewPostgreSQLRepository(conn Querier) (*PostgreSQLRepository, error) {
	if conn == nil {
		return nil, errors.New("database connection is required")
	}

	return &PostgreSQLRepository{conn: conn}, nil
}

// NewPostgreSQL creates a resolver backed by PostgreSQL reference dictionaries.
func NewPostgreSQL(ctx context.Context, conn Querier) (*Resolver, error) {
	repository, err := NewPostgreSQLRepository(conn)
	if err != nil {
		return nil, err
	}

	databaseCodes, err := repository.listSunStripCodes(ctx)
	if err != nil {
		return nil, err
	}
	glassTypeDefinitions, err := repository.listEurocodeGlassTypeDefinitions(ctx)
	if err != nil {
		return nil, err
	}

	decoder, err := eurocode.NewDecoderWithGlassTypes(
		mergeStrings(StandardSunStripCodes, databaseCodes),
		glassTypeDefinitions,
	)
	if err != nil {
		return nil, fmt.Errorf("create Eurocode decoder: %w", err)
	}

	return New(decoder, repository)
}

func (r *PostgreSQLRepository) FindProductBrand(
	ctx context.Context,
	value string,
	glassManufacturingTypeCode *string,
) (ProductBrandReference, error) {
	value = strings.TrimSpace(value)
	result := ProductBrandReference{}

	err := r.conn.QueryRow(
		ctx,
		`
			SELECT
				id,
				code,
				name,
				brand_group_id,
				glass_manufacturing_type_code,
				product_class_code_main,
				product_class_code_alt
			FROM public.product_brands
			WHERE lower(code) = lower($1)
				OR lower(name) = lower($1)
			ORDER BY
				CASE
					WHEN $2::text IS NOT NULL
						AND glass_manufacturing_type_code = $2 THEN 0
					WHEN $2::text IS NULL
						AND glass_manufacturing_type_code IS NULL THEN 0
					WHEN glass_manufacturing_type_code IS NULL THEN 1
					ELSE 2
				END,
				CASE
					WHEN code = $1 THEN 0
					WHEN lower(code) = lower($1) THEN 1
					ELSE 2
				END,
				id
			LIMIT 1
		`,
		value,
		glassManufacturingTypeCode,
	).Scan(
		&result.ID,
		&result.Code,
		&result.Name,
		&result.BrandGroupID,
		&result.GlassManufacturingTypeCode,
		&result.ProductClassCodeMain,
		&result.ProductClassCodeAlt,
	)
	if errors.Is(err, ds.ErrNoRows) {
		return result, fmt.Errorf("%w: %q", ErrProductBrandNotFound, value)
	}
	if err != nil {
		return result, fmt.Errorf("query product brand %q: %w", value, err)
	}

	return result, nil
}

func (r *PostgreSQLRepository) FindOriginalProductBrandID(
	ctx context.Context,
	articleNum string,
) (*int, error) {
	articleNum = strings.TrimSpace(articleNum)
	if articleNum == "" {
		return nil, nil
	}

	var productBrandID int
	err := r.conn.QueryRow(
		ctx,
		`
			SELECT product_brand_id
			FROM public.original_manufactures
			WHERE article_num = $1
		`,
		articleNum,
	).Scan(&productBrandID)
	if errors.Is(err, ds.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf(
			"query original manufacture article %q: %w",
			articleNum,
			err,
		)
	}

	return &productBrandID, nil
}

func (r *PostgreSQLRepository) FindSupplier(
	ctx context.Context,
	value string,
) (SupplierReference, error) {
	value = strings.TrimSpace(value)
	result := SupplierReference{}

	err := r.conn.QueryRow(
		ctx,
		`
			SELECT id, name
			FROM public.suppliers
			WHERE lower(name) = lower($1)
			ORDER BY id
			LIMIT 1
		`,
		value,
	).Scan(&result.ID, &result.Name)
	if errors.Is(err, ds.ErrNoRows) {
		return result, fmt.Errorf("%w: %q", ErrSupplierNotFound, value)
	}
	if err != nil {
		return result, fmt.Errorf("query supplier %q: %w", value, err)
	}

	return result, nil
}

func (r *PostgreSQLRepository) FindProductKind(
	ctx context.Context,
	code eurocode.ProductKind,
) (ProductKindReference, error) {
	result := ProductKindReference{}
	var databaseCode string

	err := r.conn.QueryRow(
		ctx,
		`
			SELECT id, code, name
			FROM public.product_kinds
			WHERE code = $1
				AND is_active
		`,
		string(code),
	).Scan(&result.ID, &databaseCode, &result.Name)
	if errors.Is(err, ds.ErrNoRows) {
		return result, fmt.Errorf("%w: %q", ErrProductKindNotFound, code)
	}
	if err != nil {
		return result, fmt.Errorf("query product kind %q: %w", code, err)
	}

	result.Code = eurocode.ProductKind(databaseCode)
	return result, nil
}

func (r *PostgreSQLRepository) FindGlassColorID(
	ctx context.Context,
	code string,
	productGroupID int,
	glassType eurocode.GlassType,
) (*int, error) {
	var id int
	err := r.conn.QueryRow(
		ctx,
		`
			SELECT id
			FROM public.glass_colors
			WHERE code = $1
				AND product_group_id = $2
				AND eurocode_glass_type_code = $3
		`,
		code,
		productGroupID,
		string(glassType),
	).Scan(&id)
	if errors.Is(err, ds.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf(
			"query glass color %q for product group %d and glass type %q: %w",
			code,
			productGroupID,
			glassType,
			err,
		)
	}

	return &id, nil
}

func (r *PostgreSQLRepository) FindSunStripColorID(
	ctx context.Context,
	code string,
	productBrandGroupID int,
	glassType eurocode.GlassType,
) (*int, error) {
	var id int
	err := r.conn.QueryRow(
		ctx,
		`
			SELECT id
			FROM public.sun_strip_colors
			WHERE code = $1
				AND product_brand_group_id = $2
				AND eurocode_glass_type_code = $3
		`,
		code,
		productBrandGroupID,
		string(glassType),
	).Scan(&id)
	if errors.Is(err, ds.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf(
			"query sun-strip color %q for product brand group %d and glass type %q: %w",
			code,
			productBrandGroupID,
			glassType,
			err,
		)
	}

	return &id, nil
}

func (r *PostgreSQLRepository) GlassChangeExists(
	ctx context.Context,
	code string,
) (bool, error) {
	return r.referenceExists(ctx, "glass_changes", code)
}

func (r *PostgreSQLRepository) ResolveCameraCalibration(
	ctx context.Context,
	rawCalibration string,
	eurocodeValue string,
) (*CameraCalibrationResolution, error) {
	rawCalibration = strings.TrimSpace(rawCalibration)
	if rawCalibration == "" {
		return nil, nil
	}

	result := CameraCalibrationResolution{}
	err := r.conn.QueryRow(
		ctx,
		`
			WITH matching_vehicle_brands AS (
				SELECT DISTINCT
					brand.id AS vehicle_brand_id,
					brand.name,
					brand.name_rus,
					brand.name_variants
				FROM public.vehicle_groups AS vehicle_group
				JOIN public.vehicle_models AS model
					ON model.id = vehicle_group.vehicle_model_id
				JOIN public.vehicle_brands AS brand
					ON brand.id = model.vehicle_brand_id
				WHERE btrim($2) <> ''
					AND vehicle_group.eurocode IS NOT NULL
					AND length(btrim(vehicle_group.eurocode)) >= 4
					AND length(btrim($2)) >= 4
					AND left(upper(btrim(vehicle_group.eurocode)), 4)
						= left(upper(btrim($2)), 4)
			),
			matching_rules AS (
				SELECT
					rule.*,
					CASE
						WHEN rule.vehicle_brand_id IS NOT NULL
							AND EXISTS (
								SELECT 1
								FROM matching_vehicle_brands AS brand
								WHERE brand.vehicle_brand_id = rule.vehicle_brand_id
							)
						THEN 3
						WHEN rule.vehicle_brand_id IS NULL
							AND rule.vehicle_brand_name IS NOT NULL
							AND EXISTS (
								SELECT 1
								FROM matching_vehicle_brands AS brand
								WHERE lower(btrim(brand.name)) = lower(btrim(rule.vehicle_brand_name))
									OR lower(btrim(COALESCE(brand.name_rus, ''))) = lower(btrim(rule.vehicle_brand_name))
									OR strpos(
										lower(COALESCE(brand.name_variants, '')),
										lower(btrim(rule.vehicle_brand_name))
									) > 0
							)
						THEN 2
						WHEN rule.vehicle_brand_id IS NULL
							AND rule.vehicle_brand_name IS NULL
						THEN 1
						ELSE 0
					END AS brand_specificity
				FROM public.camera_calibration_resolution_rules AS rule
				WHERE rule.is_active
					AND strpos(
						regexp_replace(lower(btrim($1)), '\s+', ' ', 'g'),
						regexp_replace(lower(btrim(rule.agc_calibration_substring)), '\s+', ' ', 'g')
					) > 0
			)
			SELECT
				value.code,
				rule.id,
				rule.vehicle_brand_id,
				rule.agc_calibration_substring
			FROM matching_rules AS rule
			JOIN public.glass_feature_parameter_values AS value
				ON value.id = rule.calibration_value_id
			WHERE value.is_active
				AND value.parameter_code = 'camera_calibration'
				AND rule.brand_specificity > 0
			ORDER BY
				rule.brand_specificity DESC,
				rule.priority DESC,
				length(regexp_replace(btrim(rule.agc_calibration_substring), '\s+', ' ', 'g')) DESC,
				rule.id
			LIMIT 1
		`,
		rawCalibration,
		eurocodeValue,
	).Scan(
		&result.ValueCode,
		&result.RuleID,
		&result.VehicleBrandID,
		&result.AGCCalibrationSubstring,
	)
	if errors.Is(err, ds.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("query camera calibration resolution for %q: %w", rawCalibration, err)
	}

	return &result, nil
}

func (r *PostgreSQLRepository) ValidateFeatureParameterValues(
	ctx context.Context,
	featureCodes []string,
	values []models.ProductFeatureParameterResolvedValue,
) error {
	return productfeatureparam.ValidateResolvedValues(ctx, r.conn, featureCodes, values)
}

func (r *PostgreSQLRepository) referenceExists(
	ctx context.Context,
	table string,
	code string,
) (bool, error) {
	var exists bool
	query := fmt.Sprintf(
		"SELECT EXISTS (SELECT 1 FROM public.%s WHERE code = $1)",
		table,
	)

	if err := r.conn.QueryRow(ctx, query, code).Scan(&exists); err != nil {
		return false, fmt.Errorf("query public.%s code %q: %w", table, code, err)
	}

	return exists, nil
}

func (r *PostgreSQLRepository) listEurocodeGlassTypeDefinitions(
	ctx context.Context,
) (map[eurocode.GlassType]eurocode.GlassTypeDefinition, error) {
	rows, err := r.conn.Query(
		ctx,
		`
			SELECT
				code,
				product_kind_code,
				is_glass,
				is_fitting
			FROM public.eurocode_glass_types
			ORDER BY sort_order, code
		`,
	)
	if err != nil {
		return nil, fmt.Errorf("query Eurocode glass type definitions: %w", err)
	}
	defer rows.Close()

	result := make(map[eurocode.GlassType]eurocode.GlassTypeDefinition)
	for rows.Next() {
		var code string
		var productKindCode string
		var isGlass bool
		var isFitting bool
		if err := rows.Scan(&code, &productKindCode, &isGlass, &isFitting); err != nil {
			return nil, fmt.Errorf("scan Eurocode glass type definition: %w", err)
		}

		result[eurocode.GlassType(code)] = eurocode.GlassTypeDefinition{
			Kind:      eurocode.ProductKind(productKindCode),
			IsGlass:   isGlass,
			IsFitting: isFitting,
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate Eurocode glass type definitions: %w", err)
	}
	if len(result) == 0 {
		return nil, errors.New("Eurocode glass type dictionary is empty")
	}

	return result, nil
}

func (r *PostgreSQLRepository) listSunStripCodes(ctx context.Context) ([]string, error) {
	rows, err := r.conn.Query(
		ctx,
		`
			SELECT DISTINCT code
			FROM public.sun_strip_colors
			ORDER BY code
		`,
	)
	if err != nil {
		return nil, fmt.Errorf("query sun-strip color codes: %w", err)
	}
	defer rows.Close()

	result := make([]string, 0)
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			return nil, fmt.Errorf("scan sun-strip color code: %w", err)
		}
		result = append(result, code)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate sun-strip color codes: %w", err)
	}

	return result, nil
}

func mergeStrings(groups ...[]string) []string {
	result := make([]string, 0)
	seen := make(map[string]struct{})

	for _, group := range groups {
		for _, rawValue := range group {
			value := strings.ToUpper(strings.TrimSpace(rawValue))
			if value == "" {
				continue
			}
			if _, exists := seen[value]; exists {
				continue
			}

			seen[value] = struct{}{}
			result = append(result, value)
		}
	}

	return result
}
