package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/dronm/ds/v4"
	"github.com/dronm/modelbind"

	"github.com/dronm/steklomarket/internal/apperrors"
	"github.com/dronm/steklomarket/internal/models"

	"github.com/dronm/session"
	"github.com/dronm/webapp"
	wmodels "github.com/dronm/webapp/models"
)

type VehicleGroupVariantTwinService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewVehicleGroupVariantTwinService(ctx webapp.ServiceContext) any {
	return &VehicleGroupVariantTwinService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterVehicleGroupVariantTwinService() {
	webapp.MustRegisterService(
		"VehicleGroupVariantTwin",
		&VehicleGroupVariantTwinService{},
		NewVehicleGroupVariantTwinService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *VehicleGroupVariantTwinService) Create(ctx context.Context, input modelbind.ModelInput[*models.VehicleGroupVariantTwin]) (map[string]any, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}

	result, err := webapp.InsertModelInput(ctx, s.DB, input, nil)
	if err != nil {
		return nil, fmt.Errorf("insert vehicleGroupVariantTwin: %w", err)
	}

	return result, nil
}

func (s *VehicleGroupVariantTwinService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.VehicleGroupVariantTwinKey, *models.VehicleGroupVariantTwin],
) (wmodels.RowsAffectedResponse, error) {
	if s.Session == nil {
		return wmodels.RowsAffectedResponse{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if input.Keys == nil {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("vehicleGroupVariantTwin key is required", nil)
	}
	if input.Keys.VariantIDA <= 0 || input.Keys.VariantIDB <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("vehicleGroupVariantTwin ids are required", nil)
	}

	rowsAffected, err := webapp.UpdateModelInput(ctx, s.DB, input.Keys, input.Input, nil)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("update vehicleGroupVariantTwin %d/%d: %w", input.Keys.VariantIDA, input.Keys.VariantIDB, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("vehicleGroupVariantTwin not found", map[string]any{
			"variant_id_a": input.Keys.VariantIDA,
			"variant_id_b": input.Keys.VariantIDB,
		})
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *VehicleGroupVariantTwinService) Delete(ctx context.Context, key models.VehicleGroupVariantTwinKey) (wmodels.RowsAffectedResponse, error) {
	if s.Session == nil {
		return wmodels.RowsAffectedResponse{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if key.VariantIDA <= 0 || key.VariantIDB <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("vehicleGroupVariantTwin ids are required", nil)
	}

	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("get primary connection: %w", err)
	}
	defer s.DB.Release(poolConn, connID)

	commandTag, err := poolConn.Conn().Exec(
		ctx,
		`DELETE FROM public.vehicle_group_variant_twins
		WHERE variant_id_a = $1
			AND variant_id_b = $2`,
		key.VariantIDA,
		key.VariantIDB,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete vehicleGroupVariantTwin %d/%d: %w", key.VariantIDA, key.VariantIDB, err)
	}

	rowsAffected := commandTag.RowsAffected()
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("vehicleGroupVariantTwin not found", map[string]any{
			"variant_id_a": key.VariantIDA,
			"variant_id_b": key.VariantIDB,
		})
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *VehicleGroupVariantTwinService) Detail(ctx context.Context, key models.VehicleGroupVariantTwinKey) (*models.VehicleGroupVariantTwin, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if key.VariantIDA <= 0 || key.VariantIDB <= 0 {
		return nil, webapp.BadRequest("vehicleGroupVariantTwin ids are required", nil)
	}

	result, err := webapp.FetchModel(ctx, s.DB, key, &models.VehicleGroupVariantTwin{})
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("vehicleGroupVariantTwin not found", map[string]any{
				"variant_id_a": key.VariantIDA,
				"variant_id_b": key.VariantIDB,
			})
		}
		return nil, fmt.Errorf("fetch vehicleGroupVariantTwin %d/%d: %w", key.VariantIDA, key.VariantIDB, err)
	}

	return result, nil
}

func (s *VehicleGroupVariantTwinService) List(ctx context.Context, params modelbind.CollectionParams) (wmodels.CollectionResponse[*models.VehicleGroupVariantTwinList], error) {
	if s.Session == nil {
		return wmodels.CollectionResponse[*models.VehicleGroupVariantTwinList]{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.CollectionResponse[*models.VehicleGroupVariantTwinList]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(ctx, s.DB, &models.VehicleGroupVariantTwinList{}, params)
	if err != nil {
		return wmodels.CollectionResponse[*models.VehicleGroupVariantTwinList]{}, fmt.Errorf("fetch vehicleGroupVariantTwin collection: %w", err)
	}

	return wmodels.CollectionResponse[*models.VehicleGroupVariantTwinList]{Rows: rows, Agg: total}, nil
}

func (s *VehicleGroupVariantTwinService) requireDB() error {
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}
