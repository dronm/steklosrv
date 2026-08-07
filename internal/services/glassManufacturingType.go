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

type GlassManufacturingTypeService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewGlassManufacturingTypeService(ctx webapp.ServiceContext) any {
	return &GlassManufacturingTypeService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterGlassManufacturingTypeService() {
	webapp.MustRegisterService(
		"GlassManufacturingType",
		&GlassManufacturingTypeService{},
		NewGlassManufacturingTypeService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *GlassManufacturingTypeService) Create(
	ctx context.Context,
	input modelbind.ModelInput[*models.GlassManufacturingType],
) (map[string]any, error) {
	if err := s.requireSession(); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}

	result, err := webapp.InsertModelInput(ctx, s.DB, input, nil)
	if err != nil {
		return nil, fmt.Errorf("insert glass manufacturing type: %w", err)
	}

	return result, nil
}

func (s *GlassManufacturingTypeService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.GlassManufacturingTypeKey, *models.GlassManufacturingType],
) (wmodels.RowsAffectedResponse, error) {
	if err := s.requireSession(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if input.Keys == nil || input.Keys.Code == "" {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("glass manufacturing type code is required", nil)
	}

	rowsAffected, err := webapp.UpdateModelInput(ctx, s.DB, input.Keys, input.Input, nil)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("update glass manufacturing type %s: %w", input.Keys.Code, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound(
			"glass manufacturing type not found",
			map[string]any{"code": input.Keys.Code},
		)
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *GlassManufacturingTypeService) Delete(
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
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("glass manufacturing type code is required", nil)
	}

	rowsAffected, err := webapp.DeleteModel(
		ctx,
		s.DB,
		[]types.DBModel{models.GlassManufacturingTypeKey{Code: code}},
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete glass manufacturing type %s: %w", code, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound(
			"glass manufacturing type not found",
			map[string]any{"code": code},
		)
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *GlassManufacturingTypeService) Detail(
	ctx context.Context,
	code string,
) (*models.GlassManufacturingType, error) {
	if err := s.requireSession(); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if code == "" {
		return nil, webapp.BadRequest("glass manufacturing type code is required", nil)
	}

	result, err := webapp.FetchModel(
		ctx,
		s.DB,
		models.GlassManufacturingTypeKey{Code: code},
		&models.GlassManufacturingType{},
	)
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("glass manufacturing type not found", map[string]any{"code": code})
		}
		return nil, fmt.Errorf("fetch glass manufacturing type %s: %w", code, err)
	}

	return result, nil
}

func (s *GlassManufacturingTypeService) List(
	ctx context.Context,
	params modelbind.CollectionParams,
) (wmodels.CollectionResponse[*models.GlassManufacturingType], error) {
	if err := s.requireSession(); err != nil {
		return wmodels.CollectionResponse[*models.GlassManufacturingType]{}, err
	}
	if err := s.requireDB(); err != nil {
		return wmodels.CollectionResponse[*models.GlassManufacturingType]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(ctx, s.DB, &models.GlassManufacturingType{}, params)
	if err != nil {
		return wmodels.CollectionResponse[*models.GlassManufacturingType]{}, fmt.Errorf(
			"fetch glass manufacturing type collection: %w",
			err,
		)
	}

	return wmodels.CollectionResponse[*models.GlassManufacturingType]{
		Rows: rows,
		Agg:  total,
	}, nil
}

func (s *GlassManufacturingTypeService) requireSession() error {
	if s.Session == nil {
		return apperrors.SessionRequired()
	}

	return nil
}

func (s *GlassManufacturingTypeService) requireDB() error {
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}
