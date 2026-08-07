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

type VehicleGroupBodyService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewVehicleGroupBodyService(ctx webapp.ServiceContext) any {
	return &VehicleGroupBodyService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterVehicleGroupBodyService() {
	webapp.MustRegisterService(
		"VehicleGroupBody",
		&VehicleGroupBodyService{},
		NewVehicleGroupBodyService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *VehicleGroupBodyService) Create(ctx context.Context, input modelbind.ModelInput[*models.VehicleGroupBody]) (map[string]any, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}

	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, fmt.Errorf("GetPrimary() failed: %w", err)
	}
	defer s.DB.Release(poolConn, connID)

	conn := poolConn.Conn()

	_, err = conn.Exec(ctx, "BEGIN")
	if err != nil {
		return nil, fmt.Errorf("BEGIN: %w", err)
	}

	if input.Model.Name != nil {
		_, err = conn.Exec(
			ctx,
			`INSERT INTO vehicle_body_names (name) VALUES ($1)
			ON CONFLICT (lower(name)) DO NOTHING`,
			input.Model.Name,
		)
		if err != nil {
			return nil, fmt.Errorf("vehicle_body_names upsert: %w", err)
		}
	}

	result, err := webapp.InsertModelInputWithConn(ctx, conn, input, nil)
	if err != nil {
		_, _ = conn.Exec(ctx, "ROLLBACK")
		return nil, fmt.Errorf("insert vehicleGroupBody: %w", err)
	}

	if _, err := conn.Exec(ctx, "COMMIT"); err != nil {
		return nil, fmt.Errorf("COMMIT: %w", err)
	}

	return result, nil
}

func (s *VehicleGroupBodyService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.VehicleGroupBodyKey, *models.VehicleGroupBody],
) (wmodels.RowsAffectedResponse, error) {
	if s.Session == nil {
		return wmodels.RowsAffectedResponse{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if input.Keys == nil {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("vehicleGroupBody key is required", nil)
	}
	if input.Keys.ID <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("vehicleGroupBody id is required", nil)
	}

	rowsAffected, err := webapp.UpdateModelInput(ctx, s.DB, input.Keys, input.Input, nil)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("update vehicleGroupBody %d: %w", input.Keys.ID, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("vehicleGroupBody not found", map[string]any{"id": input.Keys.ID})
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *VehicleGroupBodyService) Delete(ctx context.Context, id int) (wmodels.RowsAffectedResponse, error) {
	if s.Session == nil {
		return wmodels.RowsAffectedResponse{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if id <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("vehicleGroupBody id is required", nil)
	}

	rowsAffected, err := webapp.DeleteModel(ctx, s.DB, []types.DBModel{models.VehicleGroupBodyKey{ID: id}}, nil)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete vehicleGroupBody %d: %w", id, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("vehicleGroupBody not found", map[string]any{"id": id})
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *VehicleGroupBodyService) Detail(ctx context.Context, id int) (*models.VehicleGroupBody, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, webapp.BadRequest("vehicleGroupBody id is required", nil)
	}

	result, err := webapp.FetchModel(ctx, s.DB, models.VehicleGroupBodyKey{ID: id}, &models.VehicleGroupBody{})
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("vehicleGroupBody not found", map[string]any{"id": id})
		}
		return nil, fmt.Errorf("fetch vehicleGroupBody %d: %w", id, err)
	}

	return result, nil
}

func (s *VehicleGroupBodyService) EffectiveList(ctx context.Context, params modelbind.CollectionParams) (wmodels.CollectionResponse[*models.VehicleGroupEffectiveBodyList], error) {
	if s.Session == nil {
		return wmodels.CollectionResponse[*models.VehicleGroupEffectiveBodyList]{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.CollectionResponse[*models.VehicleGroupEffectiveBodyList]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(ctx, s.DB, &models.VehicleGroupEffectiveBodyList{}, params)
	if err != nil {
		return wmodels.CollectionResponse[*models.VehicleGroupEffectiveBodyList]{}, fmt.Errorf("fetch effective vehicleGroupBody collection: %w", err)
	}

	return wmodels.CollectionResponse[*models.VehicleGroupEffectiveBodyList]{Rows: rows, Agg: total}, nil
}

func (s *VehicleGroupBodyService) List(ctx context.Context, params modelbind.CollectionParams) (wmodels.CollectionResponse[*models.VehicleGroupBodyList], error) {
	if s.Session == nil {
		return wmodels.CollectionResponse[*models.VehicleGroupBodyList]{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.CollectionResponse[*models.VehicleGroupBodyList]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(ctx, s.DB, &models.VehicleGroupBodyList{}, params)
	if err != nil {
		return wmodels.CollectionResponse[*models.VehicleGroupBodyList]{}, fmt.Errorf("fetch vehicleGroupBody collection: %w", err)
	}

	return wmodels.CollectionResponse[*models.VehicleGroupBodyList]{Rows: rows, Agg: total}, nil
}

func (s *VehicleGroupBodyService) requireDB() error {
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}
