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

type VehicleGroupGlassSummaryColumnService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewVehicleGroupGlassSummaryColumnService(ctx webapp.ServiceContext) any {
	return &VehicleGroupGlassSummaryColumnService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterVehicleGroupGlassSummaryColumnService() {
	webapp.MustRegisterService(
		"VehicleGroupGlassSummaryColumn",
		&VehicleGroupGlassSummaryColumnService{},
		NewVehicleGroupGlassSummaryColumnService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *VehicleGroupGlassSummaryColumnService) Create(
	ctx context.Context,
	input modelbind.ModelInput[*models.VehicleGroupGlassSummaryColumn],
) (map[string]any, error) {
	if err := s.requireSession(); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}

	result, err := webapp.InsertModelInput(ctx, s.DB, input, nil)
	if err != nil {
		return nil, fmt.Errorf("insert vehicle-group glass summary column: %w", err)
	}

	return result, nil
}

func (s *VehicleGroupGlassSummaryColumnService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[
		*models.VehicleGroupGlassSummaryColumnKey,
		*models.VehicleGroupGlassSummaryColumn,
	],
) (wmodels.RowsAffectedResponse, error) {
	if err := s.requireSession(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if input.Keys == nil || input.Keys.Code == "" {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest(
			"vehicle-group glass summary column code is required",
			nil,
		)
	}

	rowsAffected, err := webapp.UpdateModelInput(ctx, s.DB, input.Keys, input.Input, nil)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf(
			"update vehicle-group glass summary column %s: %w",
			input.Keys.Code,
			err,
		)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound(
			"vehicle-group glass summary column not found",
			map[string]any{"code": input.Keys.Code},
		)
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *VehicleGroupGlassSummaryColumnService) Delete(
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
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest(
			"vehicle-group glass summary column code is required",
			nil,
		)
	}

	rowsAffected, err := webapp.DeleteModel(
		ctx,
		s.DB,
		[]types.DBModel{models.VehicleGroupGlassSummaryColumnKey{Code: code}},
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf(
			"delete vehicle-group glass summary column %s: %w",
			code,
			err,
		)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound(
			"vehicle-group glass summary column not found",
			map[string]any{"code": code},
		)
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *VehicleGroupGlassSummaryColumnService) Detail(
	ctx context.Context,
	code string,
) (*models.VehicleGroupGlassSummaryColumn, error) {
	if err := s.requireSession(); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if code == "" {
		return nil, webapp.BadRequest(
			"vehicle-group glass summary column code is required",
			nil,
		)
	}

	result, err := webapp.FetchModel(
		ctx,
		s.DB,
		models.VehicleGroupGlassSummaryColumnKey{Code: code},
		&models.VehicleGroupGlassSummaryColumn{},
	)
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound(
				"vehicle-group glass summary column not found",
				map[string]any{"code": code},
			)
		}
		return nil, fmt.Errorf(
			"fetch vehicle-group glass summary column %s: %w",
			code,
			err,
		)
	}

	return result, nil
}

func (s *VehicleGroupGlassSummaryColumnService) List(
	ctx context.Context,
	params modelbind.CollectionParams,
) (wmodels.CollectionResponse[*models.VehicleGroupGlassSummaryColumn], error) {
	if err := s.requireSession(); err != nil {
		return wmodels.CollectionResponse[*models.VehicleGroupGlassSummaryColumn]{}, err
	}
	if err := s.requireDB(); err != nil {
		return wmodels.CollectionResponse[*models.VehicleGroupGlassSummaryColumn]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(
		ctx,
		s.DB,
		&models.VehicleGroupGlassSummaryColumn{},
		params,
	)
	if err != nil {
		return wmodels.CollectionResponse[*models.VehicleGroupGlassSummaryColumn]{}, fmt.Errorf(
			"fetch vehicle-group glass summary column collection: %w",
			err,
		)
	}

	return wmodels.CollectionResponse[*models.VehicleGroupGlassSummaryColumn]{
		Rows: rows,
		Agg:  total,
	}, nil
}

func (s *VehicleGroupGlassSummaryColumnService) requireSession() error {
	if s.Session == nil {
		return apperrors.SessionRequired()
	}

	return nil
}

func (s *VehicleGroupGlassSummaryColumnService) requireDB() error {
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}
