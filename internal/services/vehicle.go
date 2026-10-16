package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/dronm/ds/v4"
	"github.com/dronm/modelbind"
	"github.com/dronm/modelbind/types"

	"github.com/dronm/steklomarket/internal/apperrors"
	"github.com/dronm/steklomarket/internal/models"

	"github.com/dronm/session"
	"github.com/dronm/webapp"
	wmodels "github.com/dronm/webapp/models"
)

type VehicleService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewVehicleService(ctx webapp.ServiceContext) any {
	return &VehicleService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterVehicleService() {
	webapp.MustRegisterService(
		"Vehicle",
		&VehicleService{},
		NewVehicleService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *VehicleService) Create(ctx context.Context, input modelbind.ModelInput[*models.Vehicle]) (map[string]any, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}

	if input.Model == nil {
		return nil, webapp.BadRequest("vehicle input is required", nil)
	}
	pool, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, fmt.Errorf("get vehicle connection: %w", err)
	}
	defer s.DB.Release(pool, connID)
	var result map[string]any
	err = withVehicleBodyTypeReferenceTransaction(ctx, pool.Conn(), func() error {
		if err := normalizeVehicleBodyTypeReference(ctx, pool.Conn(), input.Model.Body); err != nil {
			return err
		}
		var err error
		result, err = webapp.InsertModelInputWithConn(ctx, pool.Conn(), input, nil)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("insert vehicle: %w", err)
	}

	return result, nil
}

func (s *VehicleService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.VehicleKey, *models.Vehicle],
) (wmodels.RowsAffectedResponse, error) {
	if s.Session == nil {
		return wmodels.RowsAffectedResponse{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}

	if input.Keys == nil {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("vehicle key is required", nil)
	}

	if input.Keys.ID <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("vehicle id is required", nil)
	}

	if input.Input.Model == nil {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("vehicle input is required", nil)
	}
	pool, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("get vehicle connection: %w", err)
	}
	defer s.DB.Release(pool, connID)
	var rowsAffected int64
	err = withVehicleBodyTypeReferenceTransaction(ctx, pool.Conn(), func() error {
		if input.Input.IsPresent("body") {
			if err := normalizeVehicleBodyTypeReference(ctx, pool.Conn(), input.Input.Model.Body); err != nil {
				return err
			}
		}
		var err error
		rowsAffected, err = webapp.UpdateModelInputWithConn(ctx, pool.Conn(), input.Keys, input.Input, nil)
		return err
	})
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("update vehicle %d: %w", input.Keys.ID, err)
	}

	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("vehicle not found", map[string]any{
			"id": input.Keys.ID,
		})
	}

	return wmodels.RowsAffectedResponse{
		RowsAffected: rowsAffected,
	}, nil
}

func (s *VehicleService) Delete(ctx context.Context, id int) (wmodels.RowsAffectedResponse, error) {
	if s.Session == nil {
		return wmodels.RowsAffectedResponse{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if id <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("vehicle id is required", nil)
	}

	rowsAffected, err := webapp.DeleteModel(
		ctx,
		s.DB,
		[]types.DBModel{models.VehicleKey{ID: id}},
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete vehicle %d: %w", id, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("vehicle not found", map[string]any{"id": id})
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *VehicleService) Detail(ctx context.Context, id int) (*models.Vehicle, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, webapp.BadRequest("vehicle id is required", nil)
	}

	result, err := webapp.FetchModel(ctx, s.DB, models.VehicleKey{ID: id}, &models.Vehicle{})
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("vehicle not found", map[string]any{"id": id})
		}
		return nil, fmt.Errorf("fetch vehicle %d: %w", id, err)
	}

	pool, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, fmt.Errorf("get vehicle body type labels connection: %w", err)
	}
	defer s.DB.Release(pool, connID)
	if err := hydrateVehicleBodyTypeReferences(ctx, pool.Conn(), []*models.Vehicle{result}); err != nil {
		return nil, err
	}
	return result, nil
}

func (s *VehicleService) List(ctx context.Context, params modelbind.CollectionParams) (wmodels.CollectionResponse[*models.Vehicle], error) {
	if s.Session == nil {
		return wmodels.CollectionResponse[*models.Vehicle]{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.CollectionResponse[*models.Vehicle]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(ctx, s.DB, &models.Vehicle{}, params)
	if err != nil {
		return wmodels.CollectionResponse[*models.Vehicle]{}, fmt.Errorf("fetch vehicle collection: %w", err)
	}
	pool, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return wmodels.CollectionResponse[*models.Vehicle]{}, fmt.Errorf("get vehicle body type labels connection: %w", err)
	}
	defer s.DB.Release(pool, connID)
	if err := hydrateVehicleBodyTypeReferences(ctx, pool.Conn(), rows); err != nil {
		return wmodels.CollectionResponse[*models.Vehicle]{}, err
	}

	return wmodels.CollectionResponse[*models.Vehicle]{
		Rows: rows,
		Agg:  total,
	}, nil
}

func (s *VehicleService) requireDB() error {
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}
