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

type ProductFeatureOverrideService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewProductFeatureOverrideService(ctx webapp.ServiceContext) any {
	return &ProductFeatureOverrideService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterProductFeatureOverrideService() {
	webapp.MustRegisterService(
		"ProductFeatureOverride",
		&ProductFeatureOverrideService{},
		NewProductFeatureOverrideService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *ProductFeatureOverrideService) Create(
	ctx context.Context,
	input modelbind.ModelInput[*models.ProductFeatureOverride],
) (map[string]any, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if s.DB == nil {
		return nil, webapp.Internal("database is not initialized", nil)
	}
	if input.Model == nil {
		return nil, webapp.BadRequest("product feature override input is required", nil)
	}
	if input.Model.ProductID <= 0 {
		return nil, webapp.BadRequest("product id is required", nil)
	}
	if input.Model.GlassFeatureCode == "" {
		return nil, webapp.BadRequest("glass feature code is required", nil)
	}
	if !input.Model.IsRemoved && !input.IsPresent("value") {
		return nil, webapp.BadRequest("feature override value is required", nil)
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

		if _, err := productoverride.LoadLatestParsedCandidate(
			ctx,
			conn,
			input.Model.ProductID,
		); err != nil {
			if errors.Is(err, productoverride.ErrParsedCandidateNotFound) {
				return webapp.BadRequest(
					"feature overrides require a parsed product candidate",
					map[string]any{"product_id": input.Model.ProductID},
				)
			}
			return err
		}

		var setErr error
		overrideID, setErr = productoverride.UpsertFeature(
			ctx,
			conn,
			input.Model.ProductID,
			input.Model.GlassFeatureCode,
			json.RawMessage(input.Model.Value),
			input.Model.IsRemoved,
			userID,
		)
		if setErr != nil {
			return setErr
		}
		return rebuildEffectiveProduct(ctx, conn, input.Model.ProductID)
	})
	if err != nil {
		return nil, err
	}

	return map[string]any{"id": overrideID}, nil
}

func (s *ProductFeatureOverrideService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.ProductFeatureOverrideKey, *models.ProductFeatureOverride],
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
	if input.Input.Model == nil {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("override input is required", nil)
	}
	if input.Input.IsPresent("product_id") || input.Input.IsPresent("glass_feature_code") {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest(
			"product_id and glass_feature_code are immutable",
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
			`SELECT product_id FROM public.product_feature_overrides WHERE id = $1`,
			input.Keys.ID,
		).Scan(&productID); err != nil {
			if errors.Is(err, ds.ErrNoRows) || errors.Is(err, pgx.ErrNoRows) {
				return webapp.NotFound("product feature override not found", map[string]any{
					"id": input.Keys.ID,
				})
			}
			return fmt.Errorf("fetch product feature override %d owner: %w", input.Keys.ID, err)
		}
		if err := lockProductForUpdate(ctx, conn, productID); err != nil {
			return err
		}

		var lockedProductID int
		var featureCode string
		var currentValue []byte
		var currentRemoved bool
		if err := conn.QueryRow(
			ctx,
			`
				SELECT
					product_id,
					glass_feature_code,
					value,
					is_removed
				FROM public.product_feature_overrides
				WHERE id = $1
				FOR UPDATE
			`,
			input.Keys.ID,
		).Scan(
			&lockedProductID,
			&featureCode,
			&currentValue,
			&currentRemoved,
		); err != nil {
			if errors.Is(err, ds.ErrNoRows) || errors.Is(err, pgx.ErrNoRows) {
				return webapp.NotFound("product feature override not found", map[string]any{
					"id": input.Keys.ID,
				})
			}
			return fmt.Errorf("lock product feature override %d: %w", input.Keys.ID, err)
		}
		if lockedProductID != productID {
			return fmt.Errorf(
				"product feature override %d changed product from %d to %d",
				input.Keys.ID,
				productID,
				lockedProductID,
			)
		}

		value := json.RawMessage(currentValue)
		isRemoved := currentRemoved
		if input.Input.IsPresent("value") {
			value = json.RawMessage(input.Input.Model.Value)
		}
		if input.Input.IsPresent("is_removed") {
			isRemoved = input.Input.Model.IsRemoved
		}
		if !isRemoved && len(value) == 0 {
			return webapp.BadRequest("feature override value is required", nil)
		}

		if _, err := productoverride.UpsertFeature(
			ctx,
			conn,
			productID,
			featureCode,
			value,
			isRemoved,
			userID,
		); err != nil {
			return err
		}
		return rebuildEffectiveProduct(ctx, conn, productID)
	})
	if err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}

	return wmodels.RowsAffectedResponse{RowsAffected: 1}, nil
}

func (s *ProductFeatureOverrideService) Delete(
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
			`SELECT product_id FROM public.product_feature_overrides WHERE id = $1`,
			id,
		).Scan(&productID); err != nil {
			if errors.Is(err, ds.ErrNoRows) || errors.Is(err, pgx.ErrNoRows) {
				return webapp.NotFound("product feature override not found", map[string]any{"id": id})
			}
			return fmt.Errorf("fetch product feature override %d owner: %w", id, err)
		}
		if err := lockProductForUpdate(ctx, conn, productID); err != nil {
			return err
		}

		deletedProductID, _, err := productoverride.DeleteFeature(ctx, conn, id)
		if errors.Is(err, ds.ErrNoRows) {
			return webapp.NotFound("product feature override not found", map[string]any{"id": id})
		}
		if err != nil {
			return err
		}
		if deletedProductID != productID {
			return fmt.Errorf(
				"deleted product feature override %d changed product from %d to %d",
				id,
				productID,
				deletedProductID,
			)
		}

		if err := rebuildEffectiveProduct(ctx, conn, productID); err != nil {
			if errors.Is(err, productoverride.ErrParsedCandidateNotFound) {
				return webapp.BadRequest(
					"cannot reset feature because the product has no parsed candidate",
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

func (s *ProductFeatureOverrideService) Detail(
	ctx context.Context,
	id int,
) (*models.ProductFeatureOverride, error) {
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
		models.ProductFeatureOverrideKey{ID: id},
		&models.ProductFeatureOverride{},
	)
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("product feature override not found", map[string]any{"id": id})
		}
		return nil, fmt.Errorf("fetch product feature override %d: %w", id, err)
	}
	return result, nil
}

func (s *ProductFeatureOverrideService) List(
	ctx context.Context,
	params modelbind.CollectionParams,
) (wmodels.CollectionResponse[*models.ProductFeatureOverride], error) {
	if s.Session == nil {
		return wmodels.CollectionResponse[*models.ProductFeatureOverride]{}, apperrors.SessionRequired()
	}
	if s.DB == nil {
		return wmodels.CollectionResponse[*models.ProductFeatureOverride]{}, webapp.Internal(
			"database is not initialized",
			nil,
		)
	}

	rows, total, err := webapp.FetchCollectionModel(
		ctx,
		s.DB,
		&models.ProductFeatureOverride{},
		params,
	)
	if err != nil {
		return wmodels.CollectionResponse[*models.ProductFeatureOverride]{}, fmt.Errorf(
			"fetch product feature override collection: %w",
			err,
		)
	}
	return wmodels.CollectionResponse[*models.ProductFeatureOverride]{Rows: rows, Agg: total}, nil
}
