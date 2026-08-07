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

type VehicleModelGenerationService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewVehicleModelGenerationService(ctx webapp.ServiceContext) any {
	return &VehicleModelGenerationService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterVehicleModelGenerationService() {
	webapp.MustRegisterService(
		"VehicleModelGeneration",
		&VehicleModelGenerationService{},
		NewVehicleModelGenerationService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *VehicleModelGenerationService) Create(ctx context.Context, input modelbind.ModelInput[*models.VehicleModelGeneration]) (map[string]any, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}

	result, err := webapp.InsertModelInput(ctx, s.DB, input, nil)
	if err != nil {
		return nil, fmt.Errorf("insert vehicleModelGeneration: %w", err)
	}

	return result, nil
}

func (s *VehicleModelGenerationService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.VehicleModelGenerationKey, *models.VehicleModelGeneration],
) (wmodels.RowsAffectedResponse, error) {
	if s.Session == nil {
		return wmodels.RowsAffectedResponse{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}

	if input.Keys == nil {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("vehicleModelGeneration key is required", nil)
	}

	if input.Keys.ID <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("vehicleModelGeneration id is required", nil)
	}

	rowsAffected, err := webapp.UpdateModelInput(
		ctx,
		s.DB,
		input.Keys,
		input.Input,
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("update vehicleModelGeneration %d: %w", input.Keys.ID, err)
	}

	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("vehicleModelGeneration not found", map[string]any{
			"id": input.Keys.ID,
		})
	}

	return wmodels.RowsAffectedResponse{
		RowsAffected: rowsAffected,
	}, nil
}

func (s *VehicleModelGenerationService) Delete(ctx context.Context, id int) (wmodels.RowsAffectedResponse, error) {
	if s.Session == nil {
		return wmodels.RowsAffectedResponse{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if id <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("vehicleModelGeneration id is required", nil)
	}

	rowsAffected, err := webapp.DeleteModel(
		ctx,
		s.DB,
		[]types.DBModel{models.VehicleModelGenerationKey{ID: id}},
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete vehicleModelGeneration %d: %w", id, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("vehicleModelGeneration not found", map[string]any{"id": id})
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *VehicleModelGenerationService) Detail(ctx context.Context, id int) (*models.VehicleModelGeneration, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, webapp.BadRequest("vehicleModelGeneration id is required", nil)
	}

	result, err := webapp.FetchModel(ctx, s.DB, models.VehicleModelGenerationKey{ID: id}, &models.VehicleModelGeneration{})
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("vehicleModelGeneration not found", map[string]any{"id": id})
		}
		return nil, fmt.Errorf("fetch vehicleModelGeneration %d: %w", id, err)
	}

	return result, nil
}

func (s *VehicleModelGenerationService) List(ctx context.Context, params modelbind.CollectionParams) (wmodels.CollectionResponse[*models.VehicleModelGeneration], error) {
	if s.Session == nil {
		return wmodels.CollectionResponse[*models.VehicleModelGeneration]{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.CollectionResponse[*models.VehicleModelGeneration]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(ctx, s.DB, &models.VehicleModelGeneration{}, params)
	if err != nil {
		return wmodels.CollectionResponse[*models.VehicleModelGeneration]{}, fmt.Errorf("fetch vehicleModelGeneration collection: %w", err)
	}

	return wmodels.CollectionResponse[*models.VehicleModelGeneration]{
		Rows:  rows,
		Agg: total,
	}, nil
}

func (s *VehicleModelGenerationService) requireDB() error {
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}
