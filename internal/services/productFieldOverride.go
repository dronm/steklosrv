package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/dronm/ds/v4"
	"github.com/dronm/modelbind"
	"github.com/dronm/session"
	"github.com/jackc/pgx/v5"

	"github.com/dronm/steklomarket/internal/apperrors"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/steklomarket/internal/productoverride"
	"github.com/dronm/webapp"
	wmodels "github.com/dronm/webapp/models"
)

type ProductFieldOverrideService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewProductFieldOverrideService(ctx webapp.ServiceContext) any {
	return &ProductFieldOverrideService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterProductFieldOverrideService() {
	webapp.MustRegisterService(
		"ProductFieldOverride",
		&ProductFieldOverrideService{},
		NewProductFieldOverrideService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *ProductFieldOverrideService) Create(
	ctx context.Context,
	input modelbind.ModelInput[*models.ProductFieldOverride],
) (map[string]any, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if s.DB == nil {
		return nil, webapp.Internal("database is not initialized", nil)
	}
	if input.Model == nil {
		return nil, webapp.BadRequest("product field override input is required", nil)
	}
	if input.Model.ProductID <= 0 {
		return nil, webapp.BadRequest("product id is required", nil)
	}
	if !input.Model.FieldName.IsValid() {
		return nil, webapp.BadRequest("unsupported product override field", map[string]any{
			"field_name": input.Model.FieldName,
		})
	}
	if !input.IsPresent("value") {
		return nil, webapp.BadRequest("override value is required", nil)
	}

	userID, err := loggedUserID(s.Session)
	if err != nil {
		return nil, err
	}
	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, fmt.Errorf("get primary connection: %w", err)
	}
	defer s.DB.Release(poolConn, connID)
	conn := poolConn.Conn()

	var overrideID int
	err = withProductParseTransaction(ctx, conn, func() error {
		if err := lockProductForUpdate(ctx, conn, input.Model.ProductID); err != nil {
			return err
		}

		var setErr error
		overrideID, setErr = productoverride.UpsertField(
			ctx,
			conn,
			input.Model.ProductID,
			input.Model.FieldName,
			json.RawMessage(input.Model.Value),
			userID,
		)
		if setErr != nil {
			return setErr
		}

		return rebuildOrApplySingleField(
			ctx,
			conn,
			input.Model.ProductID,
			input.Model.FieldName,
			json.RawMessage(input.Model.Value),
		)
	})
	if err != nil {
		return nil, err
	}

	return map[string]any{"id": overrideID}, nil
}

func (s *ProductFieldOverrideService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.ProductFieldOverrideKey, *models.ProductFieldOverride],
) (wmodels.RowsAffectedResponse, error) {
	if s.Session == nil {
		return wmodels.RowsAffectedResponse{}, apperrors.SessionRequired()
	}
	if s.DB == nil {
		return wmodels.RowsAffectedResponse{}, webapp.Internal("database is not initialized", nil)
	}
	if input.Keys == nil || input.Keys.ID <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("override id is required", nil)
	}
	if input.Input.Model == nil || !input.Input.IsPresent("value") {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("override value is required", nil)
	}
	if input.Input.IsPresent("product_id") || input.Input.IsPresent("field_name") {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest(
			"product_id and field_name are immutable",
			nil,
		)
	}

	userID, err := loggedUserID(s.Session)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, err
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
			`SELECT product_id FROM public.product_field_overrides WHERE id = $1`,
			input.Keys.ID,
		).Scan(&productID); err != nil {
			if errors.Is(err, ds.ErrNoRows) || errors.Is(err, pgx.ErrNoRows) {
				return webapp.NotFound("product field override not found", map[string]any{
					"id": input.Keys.ID,
				})
			}
			return fmt.Errorf("fetch product field override %d owner: %w", input.Keys.ID, err)
		}
		if err := lockProductForUpdate(ctx, conn, productID); err != nil {
			return err
		}

		var lockedProductID int
		var field models.ProductOverrideField
		if err := conn.QueryRow(
			ctx,
			`
				SELECT product_id, field_name
				FROM public.product_field_overrides
				WHERE id = $1
				FOR UPDATE
			`,
			input.Keys.ID,
		).Scan(&lockedProductID, &field); err != nil {
			if errors.Is(err, ds.ErrNoRows) || errors.Is(err, pgx.ErrNoRows) {
				return webapp.NotFound("product field override not found", map[string]any{
					"id": input.Keys.ID,
				})
			}
			return fmt.Errorf("lock product field override %d: %w", input.Keys.ID, err)
		}
		if lockedProductID != productID {
			return fmt.Errorf(
				"product field override %d changed product from %d to %d",
				input.Keys.ID,
				productID,
				lockedProductID,
			)
		}

		if _, err := productoverride.UpsertField(
			ctx,
			conn,
			productID,
			field,
			json.RawMessage(input.Input.Model.Value),
			userID,
		); err != nil {
			return err
		}

		return rebuildOrApplySingleField(
			ctx,
			conn,
			productID,
			field,
			json.RawMessage(input.Input.Model.Value),
		)
	})
	if err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}

	return wmodels.RowsAffectedResponse{RowsAffected: 1}, nil
}

func (s *ProductFieldOverrideService) Delete(
	ctx context.Context,
	id int,
) (wmodels.RowsAffectedResponse, error) {
	if s.Session == nil {
		return wmodels.RowsAffectedResponse{}, apperrors.SessionRequired()
	}
	if s.DB == nil {
		return wmodels.RowsAffectedResponse{}, webapp.Internal("database is not initialized", nil)
	}
	if id <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("override id is required", nil)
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
			`SELECT product_id FROM public.product_field_overrides WHERE id = $1`,
			id,
		).Scan(&productID); err != nil {
			if errors.Is(err, ds.ErrNoRows) || errors.Is(err, pgx.ErrNoRows) {
				return webapp.NotFound("product field override not found", map[string]any{"id": id})
			}
			return fmt.Errorf("fetch product field override %d owner: %w", id, err)
		}
		if err := lockProductForUpdate(ctx, conn, productID); err != nil {
			return err
		}

		deletedProductID, _, err := productoverride.DeleteField(ctx, conn, id)
		if errors.Is(err, ds.ErrNoRows) {
			return webapp.NotFound("product field override not found", map[string]any{"id": id})
		}
		if err != nil {
			return err
		}
		if deletedProductID != productID {
			return fmt.Errorf(
				"deleted product field override %d changed product from %d to %d",
				id,
				productID,
				deletedProductID,
			)
		}

		if err := rebuildEffectiveProduct(ctx, conn, productID); err != nil {
			if errors.Is(err, productoverride.ErrParsedCandidateNotFound) {
				return webapp.BadRequest(
					"cannot reset field because the product has no parsed candidate",
					map[string]any{"product_id": productID},
				)
			}
			return err
		}
		return nil
	})
	if err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}

	return wmodels.RowsAffectedResponse{RowsAffected: 1}, nil
}

func (s *ProductFieldOverrideService) Detail(
	ctx context.Context,
	id int,
) (*models.ProductFieldOverride, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if s.DB == nil {
		return nil, webapp.Internal("database is not initialized", nil)
	}
	if id <= 0 {
		return nil, webapp.BadRequest("override id is required", nil)
	}

	result, err := webapp.FetchModel(
		ctx,
		s.DB,
		models.ProductFieldOverrideKey{ID: id},
		&models.ProductFieldOverride{},
	)
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("product field override not found", map[string]any{"id": id})
		}
		return nil, fmt.Errorf("fetch product field override %d: %w", id, err)
	}
	return result, nil
}

func (s *ProductFieldOverrideService) List(
	ctx context.Context,
	params modelbind.CollectionParams,
) (wmodels.CollectionResponse[*models.ProductFieldOverride], error) {
	if s.Session == nil {
		return wmodels.CollectionResponse[*models.ProductFieldOverride]{}, apperrors.SessionRequired()
	}
	if s.DB == nil {
		return wmodels.CollectionResponse[*models.ProductFieldOverride]{}, webapp.Internal(
			"database is not initialized",
			nil,
		)
	}

	rows, total, err := webapp.FetchCollectionModel(
		ctx,
		s.DB,
		&models.ProductFieldOverride{},
		params,
	)
	if err != nil {
		return wmodels.CollectionResponse[*models.ProductFieldOverride]{}, fmt.Errorf(
			"fetch product field override collection: %w",
			err,
		)
	}
	return wmodels.CollectionResponse[*models.ProductFieldOverride]{Rows: rows, Agg: total}, nil
}
