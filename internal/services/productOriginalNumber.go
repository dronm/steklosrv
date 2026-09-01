package services

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"github.com/dronm/ds/v4"
	"github.com/dronm/modelbind"
	"github.com/dronm/session"
	"github.com/dronm/steklomarket/internal/apperrors"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
	wmodels "github.com/dronm/webapp/models"
)

type ProductOriginalNumberService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewProductOriginalNumberService(ctx webapp.ServiceContext) any {
	return &ProductOriginalNumberService{DB: ctx.DB, Session: ctx.Session, QueryID: ctx.QueryID}
}

func RegisterProductOriginalNumberService() {
	webapp.MustRegisterService("ProductOriginalNumber", &ProductOriginalNumberService{}, NewProductOriginalNumberService, webapp.WithCRUDNotifications())
}

func (s *ProductOriginalNumberService) Create(ctx context.Context, input modelbind.ModelInput[*models.ProductOriginalNumber]) (map[string]any, error) {
	if err := s.require(); err != nil {
		return nil, err
	}
	if input.Model == nil {
		return nil, webapp.BadRequest("product original number input is required", nil)
	}
	model := input.Model
	if model.ProductID <= 0 {
		return nil, webapp.BadRequest("product_id is required", nil)
	}
	if model.VehicleBrandID <= 0 {
		return nil, webapp.BadRequest("vehicle_brand_id is required", nil)
	}
	article, err := normalizeOriginalArticleNumber(model.ArticleNum)
	if err != nil {
		return nil, err
	}
	if model.SortOrder <= 0 {
		model.SortOrder = 1000
	}

	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, fmt.Errorf("get primary connection for product original number: %w", err)
	}
	defer s.DB.Release(poolConn, connID)
	tx, err := poolConn.Conn().Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin product original number create: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := validateProductOriginalNumberReferences(ctx, tx, model.ProductID, model.VehicleBrandID); err != nil {
		return nil, err
	}
	if err := ensureOriginalArticleNumberUnique(ctx, tx, 0, model.ProductID, model.VehicleBrandID, article); err != nil {
		return nil, err
	}
	formatted, ruleID, err := formatOriginalArticleNumber(ctx, tx, model.VehicleBrandID, article)
	if err != nil {
		return nil, err
	}

	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM public.product_original_numbers WHERE product_id = $1)`, model.ProductID).Scan(&exists); err != nil {
		return nil, fmt.Errorf("check existing product original numbers: %w", err)
	}
	isPrimary := model.IsPrimary || !exists
	if isPrimary {
		if _, err := tx.Exec(ctx, `UPDATE public.product_original_numbers SET is_primary = false, updated_at = now() WHERE product_id = $1 AND is_primary`, model.ProductID); err != nil {
			return nil, fmt.Errorf("clear primary product original number: %w", err)
		}
	}

	var id int
	if err := tx.QueryRow(ctx, `
		INSERT INTO public.product_original_numbers (
			product_id, vehicle_brand_id, article_num, article_num_formatted,
			format_rule_id, is_primary, sort_order
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`, model.ProductID, model.VehicleBrandID, article, formatted, ruleID, isPrimary, model.SortOrder).Scan(&id); err != nil {
		return nil, fmt.Errorf("insert product original number: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit product original number create: %w", err)
	}
	return map[string]any{"id": id}, nil
}

func (s *ProductOriginalNumberService) Update(ctx context.Context, input webapp.UpdateByKeysInput[*models.ProductOriginalNumberKey, *models.ProductOriginalNumber]) (wmodels.RowsAffectedResponse, error) {
	if err := s.require(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if input.Keys == nil || input.Keys.ID <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("product original number id is required", nil)
	}
	if input.Input.Model == nil {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("product original number input is required", nil)
	}

	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("get primary connection for product original number %d: %w", input.Keys.ID, err)
	}
	defer s.DB.Release(poolConn, connID)
	tx, err := poolConn.Conn().Begin(ctx)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("begin product original number update: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var current models.ProductOriginalNumber
	if err := tx.QueryRow(ctx, `
		SELECT id, product_id, vehicle_brand_id, article_num, article_num_formatted,
			format_rule_id, is_primary, sort_order, created_at, updated_at
		FROM public.product_original_numbers
		WHERE id = $1
		FOR UPDATE
	`, input.Keys.ID).Scan(
		&current.ID, &current.ProductID, &current.VehicleBrandID, &current.ArticleNum,
		&current.ArticleNumFormatted, &current.FormatRuleID, &current.IsPrimary,
		&current.SortOrder, &current.CreatedAt, &current.UpdatedAt,
	); err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return wmodels.RowsAffectedResponse{}, webapp.NotFound("product original number not found", map[string]any{"id": input.Keys.ID})
		}
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("fetch product original number %d: %w", input.Keys.ID, err)
	}

	model := input.Input.Model
	if input.Input.IsPresent("product_id") && model.ProductID != current.ProductID {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("product_id cannot be changed", nil)
	}
	brandID := current.VehicleBrandID
	if input.Input.IsPresent("vehicle_brand_id") {
		brandID = model.VehicleBrandID
	}
	if brandID <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("vehicle_brand_id is required", nil)
	}
	article := current.ArticleNum
	if input.Input.IsPresent("article_num") {
		article, err = normalizeOriginalArticleNumber(model.ArticleNum)
		if err != nil {
			return wmodels.RowsAffectedResponse{}, err
		}
	}
	sortOrder := current.SortOrder
	if input.Input.IsPresent("sort_order") {
		sortOrder = model.SortOrder
		if sortOrder <= 0 {
			return wmodels.RowsAffectedResponse{}, webapp.BadRequest("sort_order must be positive", nil)
		}
	}
	isPrimary := current.IsPrimary
	if input.Input.IsPresent("is_primary") {
		isPrimary = model.IsPrimary
	}
	if err := validateProductOriginalNumberReferences(ctx, tx, current.ProductID, brandID); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if err := ensureOriginalArticleNumberUnique(ctx, tx, current.ID, current.ProductID, brandID, article); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	formatted, ruleID, err := formatOriginalArticleNumber(ctx, tx, brandID, article)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if isPrimary {
		if _, err := tx.Exec(ctx, `UPDATE public.product_original_numbers SET is_primary = false, updated_at = now() WHERE product_id = $1 AND id <> $2 AND is_primary`, current.ProductID, current.ID); err != nil {
			return wmodels.RowsAffectedResponse{}, fmt.Errorf("clear other primary product original numbers: %w", err)
		}
	}
	tag, err := tx.Exec(ctx, `
		UPDATE public.product_original_numbers
		SET vehicle_brand_id = $2,
			article_num = $3,
			article_num_formatted = $4,
			format_rule_id = $5,
			is_primary = $6,
			sort_order = $7,
			updated_at = now()
		WHERE id = $1
	`, current.ID, brandID, article, formatted, ruleID, isPrimary, sortOrder)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("update product original number %d: %w", current.ID, err)
	}
	if err := tx.Commit(ctx); err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("commit product original number update: %w", err)
	}
	return wmodels.RowsAffectedResponse{RowsAffected: tag.RowsAffected()}, nil
}

func (s *ProductOriginalNumberService) Delete(ctx context.Context, id int) (wmodels.RowsAffectedResponse, error) {
	if err := s.require(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if id <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("product original number id is required", nil)
	}
	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("get primary connection for product original number %d: %w", id, err)
	}
	defer s.DB.Release(poolConn, connID)
	tx, err := poolConn.Conn().Begin(ctx)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("begin product original number delete: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var productID int
	var wasPrimary bool
	if err := tx.QueryRow(ctx, `DELETE FROM public.product_original_numbers WHERE id = $1 RETURNING product_id, is_primary`, id).Scan(&productID, &wasPrimary); err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return wmodels.RowsAffectedResponse{}, webapp.NotFound("product original number not found", map[string]any{"id": id})
		}
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete product original number %d: %w", id, err)
	}
	if wasPrimary {
		if _, err := tx.Exec(ctx, `
			UPDATE public.product_original_numbers
			SET is_primary = true, updated_at = now()
			WHERE id = (
				SELECT id FROM public.product_original_numbers
				WHERE product_id = $1
				ORDER BY sort_order, id
				LIMIT 1
			)
		`, productID); err != nil {
			return wmodels.RowsAffectedResponse{}, fmt.Errorf("promote product original number primary: %w", err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("commit product original number delete: %w", err)
	}
	return wmodels.RowsAffectedResponse{RowsAffected: 1}, nil
}

func (s *ProductOriginalNumberService) Detail(ctx context.Context, id int) (*models.ProductOriginalNumber, error) {
	if err := s.require(); err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, webapp.BadRequest("product original number id is required", nil)
	}
	result, err := webapp.FetchModel(ctx, s.DB, models.ProductOriginalNumberKey{ID: id}, &models.ProductOriginalNumber{})
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("product original number not found", map[string]any{"id": id})
		}
		return nil, fmt.Errorf("fetch product original number %d: %w", id, err)
	}
	return result, nil
}

func (s *ProductOriginalNumberService) List(ctx context.Context, params modelbind.CollectionParams) (wmodels.CollectionResponse[*models.ProductOriginalNumberList], error) {
	if err := s.require(); err != nil {
		return wmodels.CollectionResponse[*models.ProductOriginalNumberList]{}, err
	}
	rows, total, err := webapp.FetchCollectionModel(ctx, s.DB, &models.ProductOriginalNumberList{}, params)
	if err != nil {
		return wmodels.CollectionResponse[*models.ProductOriginalNumberList]{}, fmt.Errorf("fetch product original numbers: %w", err)
	}
	return wmodels.CollectionResponse[*models.ProductOriginalNumberList]{Rows: rows, Agg: total}, nil
}

func normalizeOriginalArticleNumber(value string) (string, error) {
	normalized := strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || r == '-' || r == '.' {
			return -1
		}
		return unicode.ToUpper(r)
	}, strings.TrimSpace(value))
	if normalized == "" {
		return "", webapp.BadRequest("article_num is required", nil)
	}
	return normalized, nil
}

type originalNumberFormatRule struct {
	ID           int
	MatchPattern *string
	Replacement  *string
	ManualOnly   bool
}

func formatOriginalArticleNumber(ctx context.Context, tx ds.Tx, vehicleBrandID int, article string) (string, *int, error) {
	rows, err := tx.Query(ctx, `
		SELECT id, match_pattern, replacement, manual_only
		FROM public.vehicle_brand_original_number_format_rules
		WHERE vehicle_brand_id = $1 AND is_active
		ORDER BY manual_only, priority DESC, length(COALESCE(match_pattern, '')) DESC, id
	`, vehicleBrandID)
	if err != nil {
		return "", nil, fmt.Errorf("select original number formatting rules for brand %d: %w", vehicleBrandID, err)
	}
	defer rows.Close()
	var manualRuleID *int
	for rows.Next() {
		var rule originalNumberFormatRule
		if err := rows.Scan(&rule.ID, &rule.MatchPattern, &rule.Replacement, &rule.ManualOnly); err != nil {
			return "", nil, fmt.Errorf("scan original number formatting rule: %w", err)
		}
		if rule.ManualOnly {
			id := rule.ID
			manualRuleID = &id
			continue
		}
		if rule.MatchPattern == nil || rule.Replacement == nil {
			continue
		}
		rx, err := regexp.Compile(*rule.MatchPattern)
		if err != nil {
			return "", nil, fmt.Errorf("compile original number formatting rule %d: %w", rule.ID, err)
		}
		if !rx.MatchString(article) {
			continue
		}
		formatted := rx.ReplaceAllString(article, *rule.Replacement)
		id := rule.ID
		return formatted, &id, nil
	}
	if err := rows.Err(); err != nil {
		return "", nil, fmt.Errorf("iterate original number formatting rules: %w", err)
	}
	return article, manualRuleID, nil
}

func ensureOriginalArticleNumberUnique(
	ctx context.Context,
	tx ds.Tx,
	excludeID int,
	productID int,
	vehicleBrandID int,
	article string,
) error {
	var exists bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM public.product_original_numbers
			WHERE product_id = $1
				AND vehicle_brand_id = $2
				AND article_num = $3
				AND ($4 = 0 OR id <> $4)
		)
	`, productID, vehicleBrandID, article, excludeID).Scan(&exists); err != nil {
		return fmt.Errorf("check duplicate product original number: %w", err)
	}
	if exists {
		return webapp.BadRequest("original article number already exists for this product and vehicle brand", map[string]any{
			"product_id":       productID,
			"vehicle_brand_id": vehicleBrandID,
			"article_num":      article,
		})
	}
	return nil
}

func validateProductOriginalNumberReferences(ctx context.Context, tx ds.Tx, productID int, vehicleBrandID int) error {
	var productExists, brandExists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM public.products WHERE id=$1), EXISTS (SELECT 1 FROM public.vehicle_brands WHERE id=$2)`, productID, vehicleBrandID).Scan(&productExists, &brandExists); err != nil {
		return fmt.Errorf("validate product original number references: %w", err)
	}
	if !productExists {
		return webapp.BadRequest("product_id was not found", map[string]any{"id": productID})
	}
	if !brandExists {
		return webapp.BadRequest("vehicle_brand_id was not found", map[string]any{"id": vehicleBrandID})
	}
	return nil
}

func (s *ProductOriginalNumberService) require() error {
	if s.Session == nil {
		return apperrors.SessionRequired()
	}
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}
	return nil
}
