package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/dronm/ds/v4"
	"github.com/dronm/modelbind"

	"github.com/dronm/steklomarket/internal/apperrors"
	"github.com/dronm/steklomarket/internal/models"

	"github.com/dronm/session"
	"github.com/dronm/webapp"
	wmodels "github.com/dronm/webapp/models"
)

type ProductVehicleGroupService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewProductVehicleGroupService(ctx webapp.ServiceContext) any {
	return &ProductVehicleGroupService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterProductVehicleGroupService() {
	webapp.MustRegisterService(
		"ProductVehicleGroup",
		&ProductVehicleGroupService{},
		NewProductVehicleGroupService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *ProductVehicleGroupService) Delete(ctx context.Context, id int) (wmodels.RowsAffectedResponse, error) {
	if s.Session == nil {
		return wmodels.RowsAffectedResponse{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if id <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("productVehicleGroup id is required", nil)
	}

	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("get primary connection for productVehicleGroup delete: %w", err)
	}
	defer s.DB.Release(poolConn, connID)

	tx, err := poolConn.Conn().Begin(ctx)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("begin productVehicleGroup delete: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := lockPhotoVariantSources(ctx, tx); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}

	var distributionID int
	if err := tx.QueryRow(ctx, `
		SELECT distribution_id
		FROM public.product_vehicle_groups
		WHERE id = $1
	`, id).Scan(&distributionID); err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return wmodels.RowsAffectedResponse{}, webapp.NotFound("productVehicleGroup not found", map[string]any{"id": id})
		}
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("fetch productVehicleGroup %d distribution: %w", id, err)
	}

	// Lock the distribution before the binding. All deletions from the same
	// snapshot therefore use one lock order and cannot leave an empty snapshot
	// when the last bindings are removed concurrently.
	var lockedDistributionID int
	if err := tx.QueryRow(ctx, `
		SELECT id
		FROM public.vehicle_group_product_distributions
		WHERE id = $1
		FOR UPDATE
	`, distributionID).Scan(&lockedDistributionID); err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return wmodels.RowsAffectedResponse{}, webapp.Internal(
				"productVehicleGroup distribution is missing",
				map[string]any{"id": id, "distribution_id": distributionID},
			)
		}
		return wmodels.RowsAffectedResponse{}, fmt.Errorf(
			"lock vehicle group product distribution %d: %w",
			distributionID,
			err,
		)
	}

	var currentDistributionID int
	if err := tx.QueryRow(ctx, `
		SELECT distribution_id
		FROM public.product_vehicle_groups
		WHERE id = $1
		FOR UPDATE
	`, id).Scan(&currentDistributionID); err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return wmodels.RowsAffectedResponse{}, webapp.NotFound("productVehicleGroup not found", map[string]any{"id": id})
		}
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("lock productVehicleGroup %d: %w", id, err)
	}
	if currentDistributionID != distributionID {
		return wmodels.RowsAffectedResponse{}, webapp.Internal(
			"productVehicleGroup distribution changed while deleting",
			map[string]any{
				"id":                      id,
				"distribution_id":         distributionID,
				"current_distribution_id": currentDistributionID,
			},
		)
	}

	commandTag, err := tx.Exec(ctx, `
		DELETE FROM public.product_vehicle_groups
		WHERE id = $1
	`, id)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete productVehicleGroup %d: %w", id, err)
	}

	if _, err := tx.Exec(ctx, `
		DELETE FROM public.vehicle_group_product_distributions AS distribution
		WHERE distribution.id = $1
			AND NOT EXISTS (
				SELECT 1
				FROM public.product_vehicle_groups AS binding
				WHERE binding.distribution_id = distribution.id
			)
	`, distributionID); err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete empty vehicle group distribution %d: %w", distributionID, err)
	}

	if err := tx.Commit(ctx); err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("commit productVehicleGroup delete %d: %w", id, err)
	}

	return wmodels.RowsAffectedResponse{RowsAffected: commandTag.RowsAffected()}, nil
}

func (s *ProductVehicleGroupService) Detail(ctx context.Context, id int) (*models.ProductVehicleGroup, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, webapp.BadRequest("productVehicleGroup id is required", nil)
	}

	result, err := webapp.FetchModel(ctx, s.DB, models.ProductVehicleGroupKey{ID: id}, &models.ProductVehicleGroup{})
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("productVehicleGroup not found", map[string]any{"id": id})
		}
		return nil, fmt.Errorf("fetch productVehicleGroup %d: %w", id, err)
	}

	return result, nil
}

func (s *ProductVehicleGroupService) List(ctx context.Context, params modelbind.CollectionParams) (wmodels.CollectionResponse[*models.ProductVehicleGroupList], error) {
	if s.Session == nil {
		return wmodels.CollectionResponse[*models.ProductVehicleGroupList]{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.CollectionResponse[*models.ProductVehicleGroupList]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(ctx, s.DB, &models.ProductVehicleGroupList{}, params)
	if err != nil {
		return wmodels.CollectionResponse[*models.ProductVehicleGroupList]{}, fmt.Errorf("fetch productVehicleGroupList collection: %w", err)
	}

	return wmodels.CollectionResponse[*models.ProductVehicleGroupList]{
		Rows: rows,
		Agg:  total,
	}, nil
}

func (s *ProductVehicleGroupService) requireDB() error {
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}
