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
				glass_manufacturing_type_code,
				product_class_code_main,
				product_class_code_alt
			FROM public.product_brands
			WHERE lower(code) = lower($1)
				OR lower(name) = lower($1)
			ORDER BY
				CASE
					WHEN code = $1 THEN 0
					WHEN lower(code) = lower($1) THEN 1
					ELSE 2
				END,
				id
			LIMIT 1
		`,
		value,
	).Scan(
		&result.ID,
		&result.Code,
		&result.Name,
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

func (r *PostgreSQLRepository) GlassColorExists(
	ctx context.Context,
	code string,
) (bool, error) {
	return r.referenceExists(ctx, "glass_colors", code)
}

func (r *PostgreSQLRepository) SunStripColorExists(
	ctx context.Context,
	code string,
) (bool, error) {
	return r.referenceExists(ctx, "sun_strip_colors", code)
}

func (r *PostgreSQLRepository) GlassChangeExists(
	ctx context.Context,
	code string,
) (bool, error) {
	return r.referenceExists(ctx, "glass_changes", code)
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
			SELECT code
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
