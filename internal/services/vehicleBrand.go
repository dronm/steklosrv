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

type VehicleBrandService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewVehicleBrandService(ctx webapp.ServiceContext) any {
	return &VehicleBrandService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterVehicleBrandService() {
	webapp.MustRegisterService(
		"VehicleBrand",
		&VehicleBrandService{},
		NewVehicleBrandService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *VehicleBrandService) Create(ctx context.Context, input modelbind.ModelInput[*models.VehicleBrand]) (map[string]any, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}

	result, err := webapp.InsertModelInput(ctx, s.DB, input, nil)
	if err != nil {
		return nil, fmt.Errorf("insert vehicleBrand: %w", err)
	}

	return result, nil
}

func (s *VehicleBrandService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.VehicleBrandKey, *models.VehicleBrand],
) (wmodels.RowsAffectedResponse, error) {
	if s.Session == nil {
		return wmodels.RowsAffectedResponse{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}

	if input.Keys == nil {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("vehicleBrand key is required", nil)
	}

	if input.Keys.ID <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("vehicleBrand id is required", nil)
	}

	rowsAffected, err := webapp.UpdateModelInput(
		ctx,
		s.DB,
		input.Keys,
		input.Input,
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("update vehicleBrand %d: %w", input.Keys.ID, err)
	}

	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("vehicleBrand not found", map[string]any{
			"id": input.Keys.ID,
		})
	}

	return wmodels.RowsAffectedResponse{
		RowsAffected: rowsAffected,
	}, nil
}

func (s *VehicleBrandService) Delete(ctx context.Context, id int) (wmodels.RowsAffectedResponse, error) {
	if s.Session == nil {
		return wmodels.RowsAffectedResponse{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if id <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("vehicleBrand id is required", nil)
	}

	rowsAffected, err := webapp.DeleteModel(
		ctx,
		s.DB,
		[]types.DBModel{models.VehicleBrandKey{ID: id}},
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete vehicleBrand %d: %w", id, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("vehicleBrand not found", map[string]any{"id": id})
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *VehicleBrandService) Detail(ctx context.Context, id int) (*models.VehicleBrand, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, webapp.BadRequest("vehicleBrand id is required", nil)
	}

	result, err := webapp.FetchModel(ctx, s.DB, models.VehicleBrandKey{ID: id}, &models.VehicleBrand{})
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("vehicleBrand not found", map[string]any{"id": id})
		}
		return nil, fmt.Errorf("fetch vehicleBrand %d: %w", id, err)
	}

	return result, nil
}

func (s *VehicleBrandService) List(ctx context.Context, params modelbind.CollectionParams) (wmodels.CollectionResponse[*models.VehicleBrandList], error) {
	if s.Session == nil {
		return wmodels.CollectionResponse[*models.VehicleBrandList]{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.CollectionResponse[*models.VehicleBrandList]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(ctx, s.DB, &models.VehicleBrandList{}, params)
	if err != nil {
		return wmodels.CollectionResponse[*models.VehicleBrandList]{}, fmt.Errorf("fetch vehicleBrandList collection: %w", err)
	}

	return wmodels.CollectionResponse[*models.VehicleBrandList]{
		Rows:  rows,
		Agg: total,
	}, nil
}

func (s *VehicleBrandService) requireDB() error {
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}
