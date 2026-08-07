package services

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/dronm/ds/v4"
	"github.com/dronm/modelbind"
	"github.com/dronm/session"
	"github.com/dronm/steklomarket/internal/apperrors"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
	wmodels "github.com/dronm/webapp/models"
)

type ProductBrandArticleService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewProductBrandArticleService(ctx webapp.ServiceContext) any {
	return &ProductBrandArticleService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterProductBrandArticleService() {
	webapp.MustRegisterService(
		"ProductBrandArticle",
		&ProductBrandArticleService{},
		NewProductBrandArticleService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *ProductBrandArticleService) Create(
	ctx context.Context,
	input modelbind.ModelInput[*models.ProductBrandArticle],
) (map[string]any, error) {
	if err := s.requireSession(); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}

	result, err := webapp.InsertModelInput(ctx, s.DB, input, nil)
	if err != nil {
		return nil, fmt.Errorf("insert product brand article: %w", err)
	}

	return result, nil
}

func (s *ProductBrandArticleService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.ProductBrandArticleKey, *models.ProductBrandArticle],
) (wmodels.RowsAffectedResponse, error) {
	if err := s.requireSession(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if input.Keys == nil || input.Keys.ID <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest(
			"product brand article id is required",
			nil,
		)
	}
	if input.Input.Model == nil {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest(
			"product brand article input is required",
			nil,
		)
	}
	if input.Input.IsPresent("product_id") {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest(
			"product_id is immutable; delete and recreate the article instead",
			nil,
		)
	}
	if input.Input.IsPresent("source") || input.Input.IsPresent("is_placeholder") {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest(
			"source and is_placeholder are server-controlled",
			nil,
		)
	}

	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("get primary connection: %w", err)
	}
	defer s.DB.Release(poolConn, connID)
	conn := poolConn.Conn()

	err = withProductParseTransaction(ctx, conn, func() error {
		var productID int
		if err := conn.QueryRow(
			ctx,
			`SELECT product_id FROM public.product_brand_articles WHERE id = $1`,
			input.Keys.ID,
		).Scan(&productID); err != nil {
			if errors.Is(err, ds.ErrNoRows) {
				return webapp.NotFound(
					"product brand article not found",
					map[string]any{"id": input.Keys.ID},
				)
			}
			return fmt.Errorf("fetch product brand article %d owner: %w", input.Keys.ID, err)
		}
		if err := lockProductForUpdate(ctx, conn, productID); err != nil {
			return err
		}

		var lockedProductID int
		if err := conn.QueryRow(
			ctx,
			`SELECT product_id FROM public.product_brand_articles WHERE id = $1 FOR UPDATE`,
			input.Keys.ID,
		).Scan(&lockedProductID); err != nil {
			if errors.Is(err, ds.ErrNoRows) {
				return webapp.NotFound(
					"product brand article not found",
					map[string]any{"id": input.Keys.ID},
				)
			}
			return fmt.Errorf("lock product brand article %d: %w", input.Keys.ID, err)
		}
		if lockedProductID != productID {
			return fmt.Errorf(
				"product brand article %d changed product from %d to %d",
				input.Keys.ID,
				productID,
				lockedProductID,
			)
		}

		sets := make([]string, 0, 4)
		args := []any{input.Keys.ID}
		add := func(column string, value any) {
			args = append(args, value)
			sets = append(sets, fmt.Sprintf("%s = $%d", column, len(args)))
		}

		if input.Input.IsPresent("product_brand_id") {
			add("product_brand_id", input.Input.Model.ProductBrandID)
		}
		if input.Input.IsPresent("article_num") {
			add("article_num", input.Input.Model.ArticleNum)
		}
		if len(sets) == 0 {
			return webapp.BadRequest("no product brand article fields were supplied", nil)
		}

		sets = append(sets, "source = 'manual'")
		query := fmt.Sprintf(
			"UPDATE public.product_brand_articles SET %s WHERE id = $1",
			strings.Join(sets, ", "),
		)
		tag, err := conn.Exec(ctx, query, args...)
		if err != nil {
			return fmt.Errorf("update product brand article %d: %w", input.Keys.ID, err)
		}
		if tag.RowsAffected() == 0 {
			return webapp.NotFound(
				"product brand article not found",
				map[string]any{"id": input.Keys.ID},
			)
		}
		return nil
	})
	if err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}

	return wmodels.RowsAffectedResponse{RowsAffected: 1}, nil
}

func (s *ProductBrandArticleService) Delete(
	ctx context.Context,
	id int,
) (wmodels.RowsAffectedResponse, error) {
	if err := s.requireSession(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if id <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest(
			"product brand article id is required",
			nil,
		)
	}

	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("get primary connection: %w", err)
	}
	defer s.DB.Release(poolConn, connID)
	conn := poolConn.Conn()

	err = withProductParseTransaction(ctx, conn, func() error {
		var productID int
		if err := conn.QueryRow(
			ctx,
			`SELECT product_id FROM public.product_brand_articles WHERE id = $1`,
			id,
		).Scan(&productID); err != nil {
			if errors.Is(err, ds.ErrNoRows) {
				return webapp.NotFound(
					"product brand article not found",
					map[string]any{"id": id},
				)
			}
			return fmt.Errorf("fetch product brand article %d owner: %w", id, err)
		}
		if err := lockProductForUpdate(ctx, conn, productID); err != nil {
			return err
		}

		tag, err := conn.Exec(
			ctx,
			`DELETE FROM public.product_brand_articles WHERE id = $1`,
			id,
		)
		if err != nil {
			return fmt.Errorf("delete product brand article %d: %w", id, err)
		}
		if tag.RowsAffected() == 0 {
			return webapp.NotFound(
				"product brand article not found",
				map[string]any{"id": id},
			)
		}
		return nil
	})
	if err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}

	return wmodels.RowsAffectedResponse{RowsAffected: 1}, nil
}

func (s *ProductBrandArticleService) Detail(
	ctx context.Context,
	id int,
) (*models.ProductBrandArticle, error) {
	if err := s.requireSession(); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, webapp.BadRequest("product brand article id is required", nil)
	}

	result, err := webapp.FetchModel(
		ctx,
		s.DB,
		models.ProductBrandArticleKey{ID: id},
		&models.ProductBrandArticle{},
	)
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound(
				"product brand article not found",
				map[string]any{"id": id},
			)
		}
		return nil, fmt.Errorf("fetch product brand article %d: %w", id, err)
	}

	return result, nil
}

func (s *ProductBrandArticleService) List(
	ctx context.Context,
	params modelbind.CollectionParams,
) (wmodels.CollectionResponse[*models.ProductBrandArticle], error) {
	if err := s.requireSession(); err != nil {
		return wmodels.CollectionResponse[*models.ProductBrandArticle]{}, err
	}
	if err := s.requireDB(); err != nil {
		return wmodels.CollectionResponse[*models.ProductBrandArticle]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(
		ctx,
		s.DB,
		&models.ProductBrandArticle{},
		params,
	)
	if err != nil {
		return wmodels.CollectionResponse[*models.ProductBrandArticle]{}, fmt.Errorf(
			"fetch product brand article collection: %w",
			err,
		)
	}

	return wmodels.CollectionResponse[*models.ProductBrandArticle]{
		Rows: rows,
		Agg:  total,
	}, nil
}

func (s *ProductBrandArticleService) requireSession() error {
	if s.Session == nil {
		return apperrors.SessionRequired()
	}

	return nil
}

func (s *ProductBrandArticleService) requireDB() error {
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}
