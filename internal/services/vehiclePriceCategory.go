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

type VehiclePriceCategoryService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewVehiclePriceCategoryService(ctx webapp.ServiceContext) any {
	return &VehiclePriceCategoryService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterVehiclePriceCategoryService() {
	webapp.MustRegisterService(
		"VehiclePriceCategory",
		&VehiclePriceCategoryService{},
		NewVehiclePriceCategoryService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *VehiclePriceCategoryService) Create(ctx context.Context, input modelbind.ModelInput[*models.VehiclePriceCategory]) (map[string]any, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}

	result, err := webapp.InsertModelInput(ctx, s.DB, input, nil)
	if err != nil {
		return nil, fmt.Errorf("insert vehiclePriceCategory: %w", err)
	}

	return result, nil
}

func (s *VehiclePriceCategoryService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.VehiclePriceCategoryKey, *models.VehiclePriceCategory],
) (wmodels.RowsAffectedResponse, error) {
	if s.Session == nil {
		return wmodels.RowsAffectedResponse{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}

	if input.Keys == nil {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("vehiclePriceCategory key is required", nil)
	}

	if input.Keys.ID <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("vehiclePriceCategory id is required", nil)
	}

	rowsAffected, err := webapp.UpdateModelInput(
		ctx,
		s.DB,
		input.Keys,
		input.Input,
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("update vehiclePriceCategory %d: %w", input.Keys.ID, err)
	}

	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("vehiclePriceCategory not found", map[string]any{
			"id": input.Keys.ID,
		})
	}

	return wmodels.RowsAffectedResponse{
		RowsAffected: rowsAffected,
	}, nil
}

func (s *VehiclePriceCategoryService) Delete(ctx context.Context, id int) (wmodels.RowsAffectedResponse, error) {
	if s.Session == nil {
		return wmodels.RowsAffectedResponse{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if id <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("vehiclePriceCategory id is required", nil)
	}

	rowsAffected, err := webapp.DeleteModel(
		ctx,
		s.DB,
		[]types.DBModel{models.VehiclePriceCategoryKey{ID: id}},
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete vehiclePriceCategory %d: %w", id, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("vehiclePriceCategory not found", map[string]any{"id": id})
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *VehiclePriceCategoryService) Detail(ctx context.Context, id int) (*models.VehiclePriceCategory, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, webapp.BadRequest("vehiclePriceCategory id is required", nil)
	}

	result, err := webapp.FetchModel(ctx, s.DB, models.VehiclePriceCategoryKey{ID: id}, &models.VehiclePriceCategory{})
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("vehiclePriceCategory not found", map[string]any{"id": id})
		}
		return nil, fmt.Errorf("fetch vehiclePriceCategory %d: %w", id, err)
	}

	return result, nil
}

func (s *VehiclePriceCategoryService) List(ctx context.Context, params modelbind.CollectionParams) (wmodels.CollectionResponse[*models.VehiclePriceCategory], error) {
	if s.Session == nil {
		return wmodels.CollectionResponse[*models.VehiclePriceCategory]{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.CollectionResponse[*models.VehiclePriceCategory]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(ctx, s.DB, &models.VehiclePriceCategory{}, params)
	if err != nil {
		return wmodels.CollectionResponse[*models.VehiclePriceCategory]{}, fmt.Errorf("fetch vehiclePriceCategory collection: %w", err)
	}

	return wmodels.CollectionResponse[*models.VehiclePriceCategory]{
		Rows:  rows,
		Agg: total,
	}, nil
}

func (s *VehiclePriceCategoryService) requireDB() error {
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}
