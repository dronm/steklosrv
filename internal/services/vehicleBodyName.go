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

type VehicleBodyNameService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewVehicleBodyNameService(ctx webapp.ServiceContext) any {
	return &VehicleBodyNameService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterVehicleBodyNameService() {
	webapp.MustRegisterService(
		"VehicleBodyName",
		&VehicleBodyNameService{},
		NewVehicleBodyNameService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *VehicleBodyNameService) Create(ctx context.Context, input modelbind.ModelInput[*models.VehicleBodyName]) (map[string]any, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}

	result, err := webapp.InsertModelInput(ctx, s.DB, input, nil)
	if err != nil {
		return nil, fmt.Errorf("insert vehicleBodyName: %w", err)
	}

	return result, nil
}

func (s *VehicleBodyNameService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.VehicleBodyNameKey, *models.VehicleBodyName],
) (wmodels.RowsAffectedResponse, error) {
	if s.Session == nil {
		return wmodels.RowsAffectedResponse{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}

	if input.Keys == nil {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("vehicleBodyName key is required", nil)
	}

	if input.Keys.ID <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("vehicleBodyName id is required", nil)
	}

	rowsAffected, err := webapp.UpdateModelInput(
		ctx,
		s.DB,
		input.Keys,
		input.Input,
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("update vehicleBodyName %d: %w", input.Keys.ID, err)
	}

	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("vehicleBodyName not found", map[string]any{
			"id": input.Keys.ID,
		})
	}

	return wmodels.RowsAffectedResponse{
		RowsAffected: rowsAffected,
	}, nil
}

func (s *VehicleBodyNameService) Delete(ctx context.Context, id int) (wmodels.RowsAffectedResponse, error) {
	if s.Session == nil {
		return wmodels.RowsAffectedResponse{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if id <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("vehicleBodyName id is required", nil)
	}

	rowsAffected, err := webapp.DeleteModel(
		ctx,
		s.DB,
		[]types.DBModel{models.VehicleBodyNameKey{ID: id}},
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete vehicleBodyName %d: %w", id, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("vehicleBodyName not found", map[string]any{"id": id})
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *VehicleBodyNameService) Detail(ctx context.Context, id int) (*models.VehicleBodyName, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, webapp.BadRequest("vehicleBodyName id is required", nil)
	}

	result, err := webapp.FetchModel(ctx, s.DB, models.VehicleBodyNameKey{ID: id}, &models.VehicleBodyName{})
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("vehicleBodyName not found", map[string]any{"id": id})
		}
		return nil, fmt.Errorf("fetch vehicleBodyName %d: %w", id, err)
	}

	return result, nil
}

func (s *VehicleBodyNameService) List(ctx context.Context, params modelbind.CollectionParams) (wmodels.CollectionResponse[*models.VehicleBodyName], error) {
	if s.Session == nil {
		return wmodels.CollectionResponse[*models.VehicleBodyName]{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.CollectionResponse[*models.VehicleBodyName]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(ctx, s.DB, &models.VehicleBodyName{}, params)
	if err != nil {
		return wmodels.CollectionResponse[*models.VehicleBodyName]{}, fmt.Errorf("fetch vehicleBodyName collection: %w", err)
	}

	return wmodels.CollectionResponse[*models.VehicleBodyName]{
		Rows: rows,
		Agg:  total,
	}, nil
}

func (s *VehicleBodyNameService) requireDB() error {
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}
