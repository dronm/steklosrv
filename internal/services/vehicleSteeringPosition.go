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

type VehicleSteeringPositionService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewVehicleSteeringPositionService(ctx webapp.ServiceContext) any {
	return &VehicleSteeringPositionService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterVehicleSteeringPositionService() {
	webapp.MustRegisterService(
		"VehicleSteeringPosition",
		&VehicleSteeringPositionService{},
		NewVehicleSteeringPositionService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *VehicleSteeringPositionService) Create(
	ctx context.Context,
	input modelbind.ModelInput[*models.VehicleSteeringPosition],
) (map[string]any, error) {
	if err := s.requireSession(); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}

	result, err := webapp.InsertModelInput(ctx, s.DB, input, nil)
	if err != nil {
		return nil, fmt.Errorf("insert vehicle steering position: %w", err)
	}

	return result, nil
}

func (s *VehicleSteeringPositionService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.VehicleSteeringPositionKey, *models.VehicleSteeringPosition],
) (wmodels.RowsAffectedResponse, error) {
	if err := s.requireSession(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if input.Keys == nil || input.Keys.Code == "" {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("vehicle steering position code is required", nil)
	}

	rowsAffected, err := webapp.UpdateModelInput(ctx, s.DB, input.Keys, input.Input, nil)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("update vehicle steering position %s: %w", input.Keys.Code, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound(
			"vehicle steering position not found",
			map[string]any{"code": input.Keys.Code},
		)
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *VehicleSteeringPositionService) Delete(
	ctx context.Context,
	code string,
) (wmodels.RowsAffectedResponse, error) {
	if err := s.requireSession(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if code == "" {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("vehicle steering position code is required", nil)
	}

	rowsAffected, err := webapp.DeleteModel(
		ctx,
		s.DB,
		[]types.DBModel{models.VehicleSteeringPositionKey{Code: code}},
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete vehicle steering position %s: %w", code, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound(
			"vehicle steering position not found",
			map[string]any{"code": code},
		)
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *VehicleSteeringPositionService) Detail(
	ctx context.Context,
	code string,
) (*models.VehicleSteeringPosition, error) {
	if err := s.requireSession(); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if code == "" {
		return nil, webapp.BadRequest("vehicle steering position code is required", nil)
	}

	result, err := webapp.FetchModel(
		ctx,
		s.DB,
		models.VehicleSteeringPositionKey{Code: code},
		&models.VehicleSteeringPosition{},
	)
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("vehicle steering position not found", map[string]any{"code": code})
		}
		return nil, fmt.Errorf("fetch vehicle steering position %s: %w", code, err)
	}

	return result, nil
}

func (s *VehicleSteeringPositionService) List(
	ctx context.Context,
	params modelbind.CollectionParams,
) (wmodels.CollectionResponse[*models.VehicleSteeringPosition], error) {
	if err := s.requireSession(); err != nil {
		return wmodels.CollectionResponse[*models.VehicleSteeringPosition]{}, err
	}
	if err := s.requireDB(); err != nil {
		return wmodels.CollectionResponse[*models.VehicleSteeringPosition]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(ctx, s.DB, &models.VehicleSteeringPosition{}, params)
	if err != nil {
		return wmodels.CollectionResponse[*models.VehicleSteeringPosition]{}, fmt.Errorf(
			"fetch vehicle steering position collection: %w",
			err,
		)
	}

	return wmodels.CollectionResponse[*models.VehicleSteeringPosition]{
		Rows: rows,
		Agg:  total,
	}, nil
}

func (s *VehicleSteeringPositionService) requireSession() error {
	if s.Session == nil {
		return apperrors.SessionRequired()
	}

	return nil
}

func (s *VehicleSteeringPositionService) requireDB() error {
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}
