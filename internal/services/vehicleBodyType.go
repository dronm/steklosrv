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

type VehicleBodyTypeService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewVehicleBodyTypeService(ctx webapp.ServiceContext) any {
	return &VehicleBodyTypeService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterVehicleBodyTypeService() {
	webapp.MustRegisterService(
		"VehicleBodyType",
		&VehicleBodyTypeService{},
		NewVehicleBodyTypeService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *VehicleBodyTypeService) Create(ctx context.Context, input modelbind.ModelInput[*models.VehicleBodyType]) (map[string]any, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if err := normalizeAndValidateVehicleBodyType(input.Model, true); err != nil {
		return nil, err
	}

	result, err := webapp.InsertModelInput(ctx, s.DB, input, nil)
	if err != nil {
		return nil, vehicleBodyTypeWriteError("insert", err)
	}

	return result, nil
}

func (s *VehicleBodyTypeService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.VehicleBodyTypeKey, *models.VehicleBodyType],
) (wmodels.RowsAffectedResponse, error) {
	if s.Session == nil {
		return wmodels.RowsAffectedResponse{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}

	if input.Keys == nil {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("vehicleBodyType key is required", nil)
	}

	if input.Keys.ID <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("vehicleBodyType id is required", nil)
	}
	if err := normalizeAndValidateVehicleBodyType(input.Input.Model, input.Input.IsPresent("name")); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}

	rowsAffected, err := webapp.UpdateModelInput(
		ctx,
		s.DB,
		input.Keys,
		input.Input,
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, vehicleBodyTypeWriteError("update", err)
	}

	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("vehicleBodyType not found", map[string]any{
			"id": input.Keys.ID,
		})
	}

	return wmodels.RowsAffectedResponse{
		RowsAffected: rowsAffected,
	}, nil
}

func (s *VehicleBodyTypeService) Delete(ctx context.Context, id int) (wmodels.RowsAffectedResponse, error) {
	if s.Session == nil {
		return wmodels.RowsAffectedResponse{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if id <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("vehicleBodyType id is required", nil)
	}

	pool, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("get vehicle body type connection: %w", err)
	}
	defer s.DB.Release(pool, connID)
	var rowsAffected int64
	err = withVehicleBodyTypeReferenceTransaction(ctx, pool.Conn(), func() error {
		if err := lockPhotoVariantSources(ctx, pool.Conn()); err != nil {
			return err
		}
		var lockedID int
		if err := pool.Conn().QueryRow(ctx, `SELECT id FROM public.vehicle_body_types WHERE id = $1 FOR UPDATE`, id).Scan(&lockedID); err != nil {
			if errors.Is(err, ds.ErrNoRows) {
				return webapp.NotFound("vehicleBodyType not found", map[string]any{"id": id})
			}
			return err
		}
		used, err := vehicleBodyTypeUsedByLegacyVehicles(ctx, pool.Conn(), id)
		if err != nil {
			return err
		}
		if used {
			return webapp.Conflict("vehicle body type is used by vehicles", map[string]any{"id": id})
		}
		rowsAffected, err = webapp.DeleteModelWithConn(ctx, pool.Conn(), []types.DBModel{models.VehicleBodyTypeKey{ID: id}}, nil)
		return err
	})
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete vehicleBodyType %d: %w", id, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("vehicleBodyType not found", map[string]any{"id": id})
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *VehicleBodyTypeService) Detail(ctx context.Context, id int) (*models.VehicleBodyType, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, webapp.BadRequest("vehicleBodyType id is required", nil)
	}

	result, err := webapp.FetchModel(ctx, s.DB, models.VehicleBodyTypeKey{ID: id}, &models.VehicleBodyType{})
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("vehicleBodyType not found", map[string]any{"id": id})
		}
		return nil, fmt.Errorf("fetch vehicleBodyType %d: %w", id, err)
	}

	return result, nil
}

func (s *VehicleBodyTypeService) List(ctx context.Context, params modelbind.CollectionParams) (wmodels.CollectionResponse[*models.VehicleBodyType], error) {
	if s.Session == nil {
		return wmodels.CollectionResponse[*models.VehicleBodyType]{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.CollectionResponse[*models.VehicleBodyType]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(ctx, s.DB, &models.VehicleBodyType{}, params)
	if err != nil {
		return wmodels.CollectionResponse[*models.VehicleBodyType]{}, fmt.Errorf("fetch vehicleBodyType collection: %w", err)
	}

	return wmodels.CollectionResponse[*models.VehicleBodyType]{
		Rows: rows,
		Agg:  total,
	}, nil
}

func (s *VehicleBodyTypeService) requireDB() error {
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}
