package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/dronm/ds/v4"
	"github.com/dronm/modelbind"
	"github.com/dronm/modelbind/types"
	"github.com/dronm/session"
	"github.com/dronm/steklomarket/internal/apperrors"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
	wmodels "github.com/dronm/webapp/models"
)

type VehicleRegionService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewVehicleRegionService(ctx webapp.ServiceContext) any {
	return &VehicleRegionService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterVehicleRegionService() {
	webapp.MustRegisterService(
		"VehicleRegion",
		&VehicleRegionService{},
		NewVehicleRegionService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *VehicleRegionService) Create(
	ctx context.Context,
	input modelbind.ModelInput[*models.VehicleRegion],
) (map[string]any, error) {
	if err := s.requireSession(); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}

	result, err := webapp.InsertModelInput(ctx, s.DB, input, nil)
	if err != nil {
		return nil, fmt.Errorf("insert vehicle region: %w", err)
	}

	return result, nil
}

func (s *VehicleRegionService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.VehicleRegionKey, *models.VehicleRegion],
) (wmodels.RowsAffectedResponse, error) {
	if err := s.requireSession(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if input.Keys == nil || input.Keys.ID <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("vehicle region id is required", nil)
	}

	rowsAffected, err := webapp.UpdateModelInput(ctx, s.DB, input.Keys, input.Input, nil)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("update vehicle region %d: %w", input.Keys.ID, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound(
			"vehicle region not found",
			map[string]any{"id": input.Keys.ID},
		)
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *VehicleRegionService) Delete(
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
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("vehicle region id is required", nil)
	}

	rowsAffected, err := webapp.DeleteModel(
		ctx,
		s.DB,
		[]types.DBModel{models.VehicleRegionKey{ID: id}},
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete vehicle region %d: %w", id, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound(
			"vehicle region not found",
			map[string]any{"id": id},
		)
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *VehicleRegionService) Detail(
	ctx context.Context,
	id int,
) (*models.VehicleRegion, error) {
	if err := s.requireSession(); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, webapp.BadRequest("vehicle region id is required", nil)
	}

	result, err := webapp.FetchModel(
		ctx,
		s.DB,
		models.VehicleRegionKey{ID: id},
		&models.VehicleRegion{},
	)
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("vehicle region not found", map[string]any{"id": id})
		}
		return nil, fmt.Errorf("fetch vehicle region %d: %w", id, err)
	}

	return result, nil
}

func (s *VehicleRegionService) List(
	ctx context.Context,
	params modelbind.CollectionParams,
) (wmodels.CollectionResponse[*models.VehicleRegion], error) {
	if err := s.requireSession(); err != nil {
		return wmodels.CollectionResponse[*models.VehicleRegion]{}, err
	}
	if err := s.requireDB(); err != nil {
		return wmodels.CollectionResponse[*models.VehicleRegion]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(ctx, s.DB, &models.VehicleRegion{}, params)
	if err != nil {
		return wmodels.CollectionResponse[*models.VehicleRegion]{}, fmt.Errorf(
			"fetch vehicle region collection: %w",
			err,
		)
	}

	return wmodels.CollectionResponse[*models.VehicleRegion]{
		Rows: rows,
		Agg:  total,
	}, nil
}

func (s *VehicleRegionService) requireSession() error {
	if s.Session == nil {
		return apperrors.SessionRequired()
	}

	return nil
}

func (s *VehicleRegionService) requireDB() error {
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}
