package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/dronm/ds/v4"
	"github.com/dronm/modelbind"
	"github.com/dronm/modelbind/types"

	"github.com/dronm/steklomarket/internal/apperrors"
	"github.com/dronm/steklomarket/internal/eurocode"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/steklomarket/internal/productoverride"
	"github.com/dronm/steklomarket/internal/productparse"
	"github.com/dronm/steklomarket/internal/productresolver"
	"github.com/dronm/steklomarket/internal/productsource"
	"github.com/dronm/steklomarket/internal/productstore"

	"github.com/dronm/session"
	"github.com/dronm/webapp"
	wmodels "github.com/dronm/webapp/models"
)

const productParserVersion = "eurocode-resolver-v5"

type ProductAgcService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewProductAgcService(ctx webapp.ServiceContext) any {
	return &ProductAgcService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterProductAgcService() {
	webapp.MustRegisterService(
		"ProductAgc",
		&ProductAgcService{},
		NewProductAgcService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *ProductAgcService) Create(ctx context.Context, input modelbind.ModelInput[*models.ProductAgc]) (map[string]any, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}

	result, err := webapp.InsertModelInput(ctx, s.DB, input, nil)
	if err != nil {
		return nil, fmt.Errorf("insert productAgc: %w", err)
	}

	return result, nil
}

func (s *ProductAgcService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.ProductAgcKey, *models.ProductAgc],
) (wmodels.RowsAffectedResponse, error) {
	if s.Session == nil {
		return wmodels.RowsAffectedResponse{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}

	if input.Keys == nil {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("productAgc key is required", nil)
	}

	if input.Keys.AgcCode == "" {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("productAgc agc_code is required", nil)
	}

	rowsAffected, err := webapp.UpdateModelInput(
		ctx,
		s.DB,
		input.Keys,
		input.Input,
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("update productAgc %s: %w", input.Keys.AgcCode, err)
	}

	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("productAgc not found", map[string]any{
			"agc_code": input.Keys.AgcCode,
		})
	}

	return wmodels.RowsAffectedResponse{
		RowsAffected: rowsAffected,
	}, nil
}

func (s *ProductAgcService) Delete(ctx context.Context, agcCode string) (wmodels.RowsAffectedResponse, error) {
	if s.Session == nil {
		return wmodels.RowsAffectedResponse{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if agcCode == "" {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("productAgc agc_code is required", nil)
	}

	rowsAffected, err := webapp.DeleteModel(
		ctx,
		s.DB,
		[]types.DBModel{models.ProductAgcKey{AgcCode: agcCode}},
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete productAgc %s: %w", agcCode, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("productAgc not found", map[string]any{"AgcCode": agcCode})
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *ProductAgcService) Detail(ctx context.Context, agcCode string) (*models.ProductAgc, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if agcCode == "" {
		return nil, webapp.BadRequest("productAgc agc_code is required", nil)
	}

	result, err := webapp.FetchModel(ctx, s.DB, models.ProductAgcKey{AgcCode: agcCode}, &models.ProductAgc{})
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("productAgc not found", map[string]any{"agc_code": agcCode})
		}
		return nil, fmt.Errorf("fetch productAgc %s: %w", agcCode, err)
	}

	return result, nil
}

func (s *ProductAgcService) List(ctx context.Context, params modelbind.CollectionParams) (wmodels.CollectionResponse[*models.ProductAgcList], error) {
	if s.Session == nil {
		return wmodels.CollectionResponse[*models.ProductAgcList]{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.CollectionResponse[*models.ProductAgcList]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(ctx, s.DB, &models.ProductAgcList{}, params)
	if err != nil {
		return wmodels.CollectionResponse[*models.ProductAgcList]{}, fmt.Errorf("fetch productAgcList collection: %w", err)
	}

	return wmodels.CollectionResponse[*models.ProductAgcList]{
		Rows: rows,
		Agg:  total,
	}, nil
}

func (s *ProductAgcService) requireDB() error {
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}

func (s *ProductAgcService) SetNotNew(ctx context.Context, agcCode string) error {
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return fmt.Errorf("GetPrimary(): %w", err)
	}
	defer s.DB.Release(poolConn, connID)
	conn := poolConn.Conn()

	if _, err := conn.Exec(ctx,
		`UPDATE 
			products_agc 
		SET is_new = FALSE
		WHERE agc_code = $1`,
		agcCode,
	); err != nil {
		return fmt.Errorf("conn.Exec() UPDATE agc_code set is_new: %w", err)
	}
	return nil
}

// Process parses a changed AGC product, stores the canonical product when the
// result has no blocking issues, stores all parse issues, and marks the source
// row as processed in one transaction.
func (s *ProductAgcService) Process(ctx context.Context, input models.ProductAgcProcessInput) error {
	agcCode := strings.TrimSpace(input.AgcCode)
	if agcCode == "" {
		return fmt.Errorf("код товара AGC не задан")
	}
	if err := s.requireDB(); err != nil {
		return err
	}

	slog.Debug("ProductAgcService.Process", "agcCode", agcCode)

	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return fmt.Errorf("получить основное соединение для товара AGC %q: %w", agcCode, err)
	}
	defer s.DB.Release(poolConn, connID)
	conn := poolConn.Conn()

	var attrsData []byte
	if err := conn.QueryRow(
		ctx,
		`
			SELECT attrs
			FROM public.products_agc
			WHERE agc_code = $1
		`,
		agcCode,
	).Scan(&attrsData); err != nil {
		return fmt.Errorf("получить атрибуты товара AGC %q: %w", agcCode, err)
	}

	attrs := models.ProductAgcAttrs{}
	if err := json.Unmarshal(attrsData, &attrs); err != nil {
		slog.Warn("invalid AGC attributes", "agcCode", agcCode, "error", err)
		return storeAGCDecodeFailure(ctx, conn, agcCode, attrsData, err)
	}

	source := productsource.FromAGC(attrs)
	// The table key is the canonical source identity. Do not trust a duplicated
	// value inside attrs when deciding which product must be updated.
	source.SourceCode = agcCode
	source.ArticleNum = agcCode

	return processAGCSourceProduct(ctx, conn, source)
}

func processAGCSourceProduct(
	ctx context.Context,
	conn ds.Conn,
	source productsource.Product,
) error {
	return withProductParseTransaction(ctx, conn, func() error {
		resolver, err := productresolver.NewPostgreSQL(ctx, conn)
		if err != nil {
			return fmt.Errorf("создать обработчик еврокода: %w", err)
		}

		existingProductID, err := findProductIDBySource(
			ctx,
			conn,
			source.Source,
			source.SourceCode,
		)
		if err != nil {
			return err
		}

		if existingProductID != nil {
			if err := lockProductForUpdate(ctx, conn, *existingProductID); err != nil {
				return err
			}

			overrideEurocode, err := loadProductEurocodeOverride(ctx, conn, *existingProductID)
			if err != nil {
				return err
			}
			if overrideEurocode != nil {
				source = withEffectiveEurocode(source, *overrideEurocode)
			}
		}

		result, resolveErr := resolver.Resolve(ctx, source)

		if resolveErr != nil {
			if errors.Is(resolveErr, eurocode.ErrUnsupportedGlassType) {
				storeInput := skippedParseStoreInput(source, existingProductID)
				if _, err := productparse.StoreTx(ctx, conn, storeInput); err != nil {
					return fmt.Errorf("сохранить пропущенный товар: %w", err)
				}

				return markAGCProcessed(ctx, conn, source.SourceCode)
			}

			storeInput := parseFailureStoreInput(
				source,
				existingProductID,
				resolveErr,
			)
			if _, err := productparse.StoreTx(ctx, conn, storeInput); err != nil {
				return fmt.Errorf("сохранить ошибку разбора товара: %w", err)
			}

			return markAGCProcessed(ctx, conn, source.SourceCode)
		}

		productID := existingProductID
		if !productparse.HasBlockingIssues(result.Issues) {
			effectiveCandidate := result.Product
			if existingProductID != nil {
				effectiveCandidate, err = productoverride.Apply(
					ctx,
					conn,
					*existingProductID,
					result.Product,
				)
				if err != nil {
					return err
				}
			}

			id, err := productstore.Upsert(ctx, conn, effectiveCandidate)
			if err != nil {
				return err
			}
			if err := productstore.SyncParsedBrandArticles(ctx, conn, id, effectiveCandidate); err != nil {
				return err
			}
			productID = &id
		}

		if _, err := productparse.StoreTx(
			ctx,
			conn,
			result.StoreInput(source, productID, productParserVersion),
		); err != nil {
			return fmt.Errorf("сохранить результат разбора товара: %w", err)
		}

		return markAGCProcessed(ctx, conn, source.SourceCode)
	})
}

func storeAGCDecodeFailure(
	ctx context.Context,
	conn ds.Conn,
	agcCode string,
	attrsData []byte,
	decodeErr error,
) error {
	return withProductParseTransaction(ctx, conn, func() error {
		productID, err := findProductIDBySource(
			ctx,
			conn,
			models.ProductSourceAgcCatalogue,
			agcCode,
		)
		if err != nil {
			return err
		}

		parserVersion := productParserVersion
		_, err = productparse.StoreTx(ctx, conn, productparse.StoreInput{
			ProductSource:     models.ProductSourceAgcCatalogue,
			ProductSourceCode: agcCode,
			ProductID:         productID,
			ParserVersion:     &parserVersion,
			SourceSnapshot: map[string]any{
				"agc_code":  agcCode,
				"raw_attrs": string(attrsData),
			},
			Issues: []productparse.Issue{
				{
					Key:      "source_attrs_invalid_json",
					Severity: productparse.IssueSeverityError,
					Code:     "source_attrs_invalid_json",
					Blocking: true,
					Field:    "source_attrs",
					Message:  "Атрибуты товара AGC содержат некорректный JSON.",
					Details: map[string]any{
						"original_error": decodeErr.Error(),
					},
				},
			},
		})
		if err != nil {
			return fmt.Errorf("сохранить ошибку чтения атрибутов AGC: %w", err)
		}

		return markAGCProcessed(ctx, conn, agcCode)
	})
}

func skippedParseStoreInput(
	source productsource.Product,
	productID *int,
) productparse.StoreInput {
	parserVersion := productParserVersion
	status := productparse.StatusSkipped

	return productparse.StoreInput{
		ProductSource:     source.Source,
		ProductSourceCode: source.SourceCode,
		ProductID:         productID,
		ParserVersion:     &parserVersion,
		SourceSnapshot:    source,
		Status:            &status,
	}
}

func parseFailureStoreInput(
	source productsource.Product,
	productID *int,
	parseErr error,
) productparse.StoreInput {
	parserVersion := productParserVersion
	issue := parseFailureIssue(parseErr)

	return productparse.StoreInput{
		ProductSource:     source.Source,
		ProductSourceCode: source.SourceCode,
		ProductID:         productID,
		ParserVersion:     &parserVersion,
		SourceSnapshot:    source,
		Issues:            []productparse.Issue{issue},
	}
}

func parseFailureIssue(parseErr error) productparse.Issue {
	issue := productparse.Issue{
		Key:      "product_resolution_failed",
		Severity: productparse.IssueSeverityError,
		Code:     "product_resolution_failed",
		Blocking: true,
		Message:  "Не удалось разобрать данные товара.",
		Details: map[string]any{
			"original_error": parseErr.Error(),
		},
	}

	switch {
	case errors.Is(parseErr, productsource.ErrInvalidSource),
		errors.Is(parseErr, productsource.ErrSourceCodeRequired),
		errors.Is(parseErr, productsource.ErrArticleNumRequired),
		errors.Is(parseErr, productsource.ErrBrandRequired),
		errors.Is(parseErr, productsource.ErrSupplierRequired):
		issue.Key = "source_product_invalid"
		issue.Code = "source_product_invalid"
		issue.Field = "source_data"
		issue.Message = "В исходных данных товара отсутствуют обязательные значения."

	case errors.Is(parseErr, eurocode.ErrTooShort),
		errors.Is(parseErr, eurocode.ErrInvalidCharacter),
		errors.Is(parseErr, eurocode.ErrUnsupportedLetter),
		errors.Is(parseErr, eurocode.ErrInvalidGeneration),
		errors.Is(parseErr, eurocode.ErrInvalidColorCode),
		errors.Is(parseErr, eurocode.ErrInvalidOptionCode),
		errors.Is(parseErr, eurocode.ErrInvalidSideGlassCode),
		errors.Is(parseErr, eurocode.ErrTooManyOptions),
		errors.Is(parseErr, eurocode.ErrInvalidSunStripCode):
		issue.Key = "invalid_eurocode"
		issue.Code = "invalid_eurocode"
		issue.Field = "eurocode"
		issue.Message = "Еврокод имеет некорректный формат."

	case errors.Is(parseErr, productresolver.ErrProductBrandNotFound):
		issue.Key = "product_brand_not_found"
		issue.Code = "product_brand_not_found"
		issue.Field = "product_brand_id"
		issue.Message = "Марка стекла из источника отсутствует в справочнике."

	case errors.Is(parseErr, productresolver.ErrSupplierNotFound):
		issue.Key = "supplier_not_found"
		issue.Code = "supplier_not_found"
		issue.Field = "supplier_id"
		issue.Message = "Поставщик товара отсутствует в справочнике."

	case errors.Is(parseErr, productresolver.ErrProductKindNotFound):
		issue.Key = "product_kind_not_found"
		issue.Code = "product_kind_not_found"
		issue.Field = "product_kind_id"
		issue.Message = "Тип товара отсутствует в справочнике."
	}

	return issue
}

func findProductIDBySource(
	ctx context.Context,
	conn ds.Conn,
	productSource models.ProductSource,
	productSourceCode string,
) (*int, error) {
	var productID int
	err := conn.QueryRow(
		ctx,
		`
			SELECT id
			FROM public.products
			WHERE product_source = $1
				AND product_source_code = $2
		`,
		productSource,
		productSourceCode,
	).Scan(&productID)
	if errors.Is(err, ds.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("найти существующий товар источника %s с кодом %q: %w", productSource, productSourceCode, err)
	}

	return &productID, nil
}

func markAGCProcessed(ctx context.Context, conn ds.Conn, agcCode string) error {
	if _, err := conn.Exec(
		ctx,
		`
			UPDATE public.products_agc
			SET processed = true
			WHERE agc_code = $1
		`,
		agcCode,
	); err != nil {
		return fmt.Errorf("отметить товар AGC %q обработанным: %w", agcCode, err)
	}

	return nil
}

func withProductParseTransaction(
	ctx context.Context,
	conn ds.Conn,
	fn func() error,
) (err error) {
	if _, err = conn.Exec(ctx, "BEGIN"); err != nil {
		return fmt.Errorf("начать транзакцию обработки товара: %w", err)
	}

	committed := false
	defer func() {
		if committed {
			return
		}

		if _, rollbackErr := conn.Exec(ctx, "ROLLBACK"); rollbackErr != nil && err == nil {
			err = fmt.Errorf("откатить транзакцию обработки товара: %w", rollbackErr)
		}
	}()

	// Products can change the glass-kind scope used by photo variants. Acquire
	// the source lock before callbacks take explicit product/parameter row locks.
	if err = lockPhotoVariantSources(ctx, conn); err != nil {
		return err
	}

	if err = fn(); err != nil {
		return err
	}

	if _, err = conn.Exec(ctx, "COMMIT"); err != nil {
		return fmt.Errorf("зафиксировать транзакцию обработки товара: %w", err)
	}

	committed = true
	return nil
}
