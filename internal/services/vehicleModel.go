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

type VehicleModelService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewVehicleModelService(ctx webapp.ServiceContext) any {
	return &VehicleModelService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterVehicleModelService() {
	webapp.MustRegisterService(
		"VehicleModel",
		&VehicleModelService{},
		NewVehicleModelService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *VehicleModelService) Create(ctx context.Context, input modelbind.ModelInput[*models.VehicleModel]) (map[string]any, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}

	result, err := webapp.InsertModelInput(ctx, s.DB, input, nil)
	if err != nil {
		return nil, fmt.Errorf("insert vehicleModel: %w", err)
	}

	return result, nil
}

func (s *VehicleModelService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.VehicleModelKey, *models.VehicleModel],
) (wmodels.RowsAffectedResponse, error) {
	if s.Session == nil {
		return wmodels.RowsAffectedResponse{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}

	if input.Keys == nil {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("vehicleModel key is required", nil)
	}

	if input.Keys.ID <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("vehicleModel id is required", nil)
	}

	rowsAffected, err := webapp.UpdateModelInput(
		ctx,
		s.DB,
		input.Keys,
		input.Input,
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("update vehicleModel %d: %w", input.Keys.ID, err)
	}

	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("vehicleModel not found", map[string]any{
			"id": input.Keys.ID,
		})
	}

	return wmodels.RowsAffectedResponse{
		RowsAffected: rowsAffected,
	}, nil
}

func (s *VehicleModelService) Delete(ctx context.Context, id int) (wmodels.RowsAffectedResponse, error) {
	if s.Session == nil {
		return wmodels.RowsAffectedResponse{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if id <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("vehicleModel id is required", nil)
	}

	rowsAffected, err := webapp.DeleteModel(
		ctx,
		s.DB,
		[]types.DBModel{models.VehicleModelKey{ID: id}},
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete vehicleModel %d: %w", id, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("vehicleModel not found", map[string]any{"id": id})
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *VehicleModelService) Detail(ctx context.Context, id int) (*models.VehicleModel, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, webapp.BadRequest("vehicleModel id is required", nil)
	}

	result, err := webapp.FetchModel(ctx, s.DB, models.VehicleModelKey{ID: id}, &models.VehicleModel{})
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("vehicleModel not found", map[string]any{"id": id})
		}
		return nil, fmt.Errorf("fetch vehicleModel %d: %w", id, err)
	}

	return result, nil
}

func (s *VehicleModelService) List(ctx context.Context, params modelbind.CollectionParams) (wmodels.CollectionResponse[*models.VehicleModelList], error) {
	if s.Session == nil {
		return wmodels.CollectionResponse[*models.VehicleModelList]{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.CollectionResponse[*models.VehicleModelList]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(ctx, s.DB, &models.VehicleModelList{}, params)
	if err != nil {
		return wmodels.CollectionResponse[*models.VehicleModelList]{}, fmt.Errorf("fetch vehicleModelList collection: %w", err)
	}

	return wmodels.CollectionResponse[*models.VehicleModelList]{
		Rows: rows,
		Agg:  total,
	}, nil
}

func (s *VehicleModelService) requireDB() error {
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}
