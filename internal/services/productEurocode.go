package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/dronm/ds/v4"
	"github.com/jackc/pgx/v5"

	"github.com/dronm/steklomarket/internal/apperrors"
	"github.com/dronm/steklomarket/internal/eurocode"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/steklomarket/internal/productoverride"
	"github.com/dronm/steklomarket/internal/productparse"
	"github.com/dronm/steklomarket/internal/productresolver"
	"github.com/dronm/steklomarket/internal/productsource"
	"github.com/dronm/steklomarket/internal/productstore"

	"github.com/dronm/webapp"
)

type productEurocodeSource struct {
	ProductSource     models.ProductSource
	ProductSourceCode string
	Eurocode          *string
	ArticleNum        string
	ProductBrandCode  string
	SupplierName      string
	Description       string
	SourceTechData    string
	SourceFeatures    string
	ProductKindName   string
	GlassColorCode    string
	ProductWidth      *float64
	ProductHeight     *float64
	ProductWeight     *float64
}

// ChangeEurocode replaces a product Eurocode, archives the previous value, and
// recalculates every field derived from Eurocode in one transaction.
func (s *ProductService) ChangeEurocode(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.ProductKey, *models.ProductEurocodeChange],
) (*models.ProductDetail, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if input.Keys == nil || input.Keys.ID <= 0 {
		return nil, webapp.BadRequest("product id is required", nil)
	}
	if input.Input.Model == nil || !input.Input.IsPresent("eurocode") {
		return nil, webapp.BadRequest("eurocode is required", nil)
	}

	newEurocode := strings.TrimSpace(input.Input.Model.Eurocode)
	if newEurocode == "" {
		return nil, webapp.BadRequest("eurocode must not be empty", nil)
	}

	userID, err := loggedUserID(s.Session)
	if err != nil {
		return nil, err
	}

	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, fmt.Errorf("get primary connection for product %d: %w", input.Keys.ID, err)
	}
	released := false
	defer func() {
		if !released {
			s.DB.Release(poolConn, connID)
		}
	}()
	conn := poolConn.Conn()

	err = withProductParseTransaction(ctx, conn, func() error {
		current, err := fetchProductEurocodeSource(ctx, conn, input.Keys.ID)
		if err != nil {
			return err
		}

		source, err := loadCurrentProductSource(ctx, conn, current, input.Keys.ID)
		if err != nil {
			return err
		}
		source = withEffectiveEurocode(source, newEurocode)

		resolver, err := productresolver.NewPostgreSQL(ctx, conn)
		if err != nil {
			return fmt.Errorf("create Eurocode resolver for product %d: %w", input.Keys.ID, err)
		}

		result, err := resolver.Resolve(ctx, source)
		if err != nil {
			if isEurocodeFormatError(err) {
				return webapp.BadRequest("eurocode has an invalid format", map[string]any{
					"eurocode": newEurocode,
					"error":    err.Error(),
				})
			}

			return fmt.Errorf("resolve replacement Eurocode for product %d: %w", input.Keys.ID, err)
		}
		if result.Product.Eurocode == nil {
			return webapp.BadRequest("eurocode could not be parsed", map[string]any{
				"eurocode": newEurocode,
			})
		}
		if productparse.HasBlockingIssues(result.Issues) {
			return webapp.BadRequest("eurocode parsing produced blocking issues", map[string]any{
				"eurocode": *result.Product.Eurocode,
				"issues":   result.Issues,
			})
		}

		oldEurocode := ""
		if current.Eurocode != nil {
			oldEurocode = strings.TrimSpace(*current.Eurocode)
		}
		if oldEurocode != "" && strings.EqualFold(oldEurocode, *result.Product.Eurocode) {
			return webapp.BadRequest("new eurocode is the same as the current eurocode", map[string]any{
				"eurocode": *result.Product.Eurocode,
			})
		}

		if oldEurocode != "" {
			if _, err := conn.Exec(
				ctx,
				`
					INSERT INTO public.product_eurocode_history (
						product_id,
						eurocode,
						created_by
					)
					VALUES ($1, $2, $3)
				`,
				input.Keys.ID,
				oldEurocode,
				userID,
			); err != nil {
				return fmt.Errorf("archive old Eurocode for product %d: %w", input.Keys.ID, err)
			}
		}

		if _, err := conn.Exec(
			ctx,
			`
				INSERT INTO public.product_eurocode_overrides (
					product_id,
					eurocode,
					created_by,
					updated_by
				)
				VALUES ($1, $2, $3, $3)
				ON CONFLICT (product_id) DO UPDATE
				SET eurocode = EXCLUDED.eurocode,
					updated_by = EXCLUDED.updated_by,
					updated_at = now()
			`,
			input.Keys.ID,
			*result.Product.Eurocode,
			userID,
		); err != nil {
			return fmt.Errorf("store Eurocode override for product %d: %w", input.Keys.ID, err)
		}

		effectiveCandidate, err := productoverride.Apply(
			ctx,
			conn,
			input.Keys.ID,
			result.Product,
		)
		if err != nil {
			return err
		}

		if err := productstore.UpdateEurocodeDerivedFields(
			ctx,
			conn,
			input.Keys.ID,
			effectiveCandidate,
		); err != nil {
			return err
		}

		productID := input.Keys.ID
		if _, err := productparse.StoreTx(
			ctx,
			conn,
			result.StoreInput(source, &productID, productParserVersion),
		); err != nil {
			return fmt.Errorf("store manual Eurocode parse result for product %d: %w", input.Keys.ID, err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	s.DB.Release(poolConn, connID)
	released = true

	return s.Detail(ctx, input.Keys.ID)
}

func loadLatestProductSourceSnapshot(
	ctx context.Context,
	conn ds.Conn,
	productID int,
) (*productsource.Product, error) {
	var data []byte
	if err := conn.QueryRow(
		ctx,
		`
			SELECT source_snapshot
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
		if errors.Is(err, ds.ErrNoRows) || errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf(
			"load latest source snapshot for product %d: %w",
			productID,
			err,
		)
	}

	result := productsource.Product{}
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf(
			"decode latest source snapshot for product %d: %w",
			productID,
			err,
		)
	}

	return &result, nil
}

func loadCurrentProductSource(
	ctx context.Context,
	conn ds.Conn,
	current productEurocodeSource,
	productID int,
) (productsource.Product, error) {
	if current.ProductSource == models.ProductSourceAgcCatalogue {
		var attrsData []byte
		err := conn.QueryRow(
			ctx,
			`SELECT attrs FROM public.products_agc WHERE agc_code = $1`,
			current.ProductSourceCode,
		).Scan(&attrsData)
		if err == nil {
			attrs := models.ProductAgcAttrs{}
			if err := json.Unmarshal(attrsData, &attrs); err != nil {
				return productsource.Product{}, fmt.Errorf(
					"decode AGC source for product %d: %w",
					productID,
					err,
				)
			}

			source := productsource.FromAGC(attrs)
			source.SourceCode = current.ProductSourceCode
			source.ArticleNum = current.ProductSourceCode
			return source, nil
		}
		if !errors.Is(err, ds.ErrNoRows) && !errors.Is(err, pgx.ErrNoRows) {
			return productsource.Product{}, fmt.Errorf(
				"load AGC source for product %d: %w",
				productID,
				err,
			)
		}
	}

	parsedSource, err := loadLatestProductSourceSnapshot(ctx, conn, productID)
	if err != nil {
		return productsource.Product{}, err
	}
	if parsedSource != nil {
		return *parsedSource, nil
	}

	return current.toProductSource(), nil
}

func loadProductEurocodeOverride(
	ctx context.Context,
	conn ds.Conn,
	productID int,
) (*string, error) {
	var value string
	if err := conn.QueryRow(
		ctx,
		`SELECT eurocode FROM public.product_eurocode_overrides WHERE product_id = $1`,
		productID,
	).Scan(&value); err != nil {
		if errors.Is(err, ds.ErrNoRows) || errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("load Eurocode override for product %d: %w", productID, err)
	}

	value = strings.TrimSpace(value)
	return &value, nil
}

func loadProductEurocodeAlternatives(
	ctx context.Context,
	conn ds.Conn,
	productID int,
	currentEurocode *string,
) ([]string, error) {
	current := ""
	if currentEurocode != nil {
		current = strings.TrimSpace(*currentEurocode)
	}

	rows, err := conn.Query(
		ctx,
		`
			SELECT alternative.eurocode
			FROM (
				SELECT DISTINCT ON (lower(btrim(history.eurocode)))
					history.id,
					history.eurocode
				FROM public.product_eurocode_history AS history
				WHERE history.product_id = $1
					AND ($2 = '' OR lower(btrim(history.eurocode)) <> lower($2))
				ORDER BY lower(btrim(history.eurocode)), history.id
			) AS alternative
			ORDER BY alternative.id
		`,
		productID,
		current,
	)
	if err != nil {
		return nil, fmt.Errorf("load Eurocode alternatives for product %d: %w", productID, err)
	}
	defer rows.Close()

	result := make([]string, 0)
	for rows.Next() {
		var value string
		if err := rows.Scan(&value); err != nil {
			return nil, fmt.Errorf("scan Eurocode alternative for product %d: %w", productID, err)
		}
		value = strings.TrimSpace(value)
		if value != "" {
			result = append(result, value)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate Eurocode alternatives for product %d: %w", productID, err)
	}

	return result, nil
}

func withEffectiveEurocode(
	source productsource.Product,
	rawEurocode string,
) productsource.Product {
	source.Eurocode = strings.TrimSpace(rawEurocode)
	if source.Source == models.ProductSourceAgcCatalogue {
		source.Eurocode = productsource.NormalizeAGCEurocode(source.Eurocode)
	}
	return source
}

func fetchProductEurocodeSource(
	ctx context.Context,
	conn ds.Conn,
	productID int,
) (productEurocodeSource, error) {
	result := productEurocodeSource{}

	err := conn.QueryRow(
		ctx,
		`
			SELECT
				product.product_source,
				product.product_source_code,
				product.eurocode,
				product.article_num,
				product_brand.code,
				supplier.name,
				COALESCE(product.description, ''),
				COALESCE(product.source_tech_data, ''),
				COALESCE(product.source_features, ''),
				product_kind.name,
				COALESCE(glass_color.code, ''),
				product.product_width,
				product.product_height,
				product.product_weight
			FROM public.products AS product
			JOIN public.product_brands AS product_brand
				ON product_brand.id = product.product_brand_id
			JOIN public.suppliers AS supplier
				ON supplier.id = product.supplier_id
			JOIN public.product_kinds AS product_kind
				ON product_kind.id = product.product_kind_id
			LEFT JOIN public.glass_colors AS glass_color
				ON glass_color.id = product.glass_color_id
			WHERE product.id = $1
			FOR UPDATE OF product
		`,
		productID,
	).Scan(
		&result.ProductSource,
		&result.ProductSourceCode,
		&result.Eurocode,
		&result.ArticleNum,
		&result.ProductBrandCode,
		&result.SupplierName,
		&result.Description,
		&result.SourceTechData,
		&result.SourceFeatures,
		&result.ProductKindName,
		&result.GlassColorCode,
		&result.ProductWidth,
		&result.ProductHeight,
		&result.ProductWeight,
	)
	if errors.Is(err, ds.ErrNoRows) || errors.Is(err, pgx.ErrNoRows) {
		return result, webapp.NotFound("product not found", map[string]any{
			"id": productID,
		})
	}
	if err != nil {
		return result, fmt.Errorf("fetch product %d for Eurocode change: %w", productID, err)
	}

	return result, nil
}

func (p productEurocodeSource) toProductSource() productsource.Product {
	rawEurocode := ""
	if p.Eurocode != nil {
		rawEurocode = strings.TrimSpace(*p.Eurocode)
	}
	parsedEurocode := rawEurocode
	if p.ProductSource == models.ProductSourceAgcCatalogue {
		parsedEurocode = productsource.NormalizeAGCEurocode(parsedEurocode)
	}

	return productsource.Product{
		Source:        p.ProductSource,
		SourceCode:    p.ProductSourceCode,
		ArticleNum:    p.ArticleNum,
		Supplier:      p.SupplierName,
		RawEurocode:   strings.TrimSpace(rawEurocode),
		Eurocode:      parsedEurocode,
		Brand:         p.ProductBrandCode,
		Description:   p.Description,
		TechnicalData: p.SourceTechData,
		Options:       splitProductSourceFeatures(p.SourceFeatures),
		ProductType:   p.ProductKindName,
		Color:         p.GlassColorCode,
		WidthMM:       p.ProductWidth,
		HeightMM:      p.ProductHeight,
		WeightKG:      p.ProductWeight,
	}
}

func splitProductSourceFeatures(value string) []string {
	parts := strings.FieldsFunc(value, func(char rune) bool {
		return char == ',' || char == ';'
	})
	if len(parts) == 0 {
		return nil
	}

	result := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			result = append(result, part)
		}
	}
	if len(result) == 0 {
		return nil
	}

	return result
}

func isEurocodeFormatError(err error) bool {
	return errors.Is(err, eurocode.ErrTooShort) ||
		errors.Is(err, eurocode.ErrInvalidCharacter) ||
		errors.Is(err, eurocode.ErrUnsupportedLetter) ||
		errors.Is(err, eurocode.ErrInvalidGeneration) ||
		errors.Is(err, eurocode.ErrUnsupportedGlassType) ||
		errors.Is(err, eurocode.ErrInvalidColorCode) ||
		errors.Is(err, eurocode.ErrInvalidOptionCode) ||
		errors.Is(err, eurocode.ErrInvalidSideGlassCode) ||
		errors.Is(err, eurocode.ErrTooManyOptions) ||
		errors.Is(err, eurocode.ErrInvalidSunStripCode)
}
