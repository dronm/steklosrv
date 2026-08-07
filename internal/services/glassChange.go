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

type GlassChangeService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewGlassChangeService(ctx webapp.ServiceContext) any {
	return &GlassChangeService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterGlassChangeService() {
	webapp.MustRegisterService(
		"GlassChange",
		&GlassChangeService{},
		NewGlassChangeService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *GlassChangeService) Create(
	ctx context.Context,
	input modelbind.ModelInput[*models.GlassChange],
) (map[string]any, error) {
	if err := s.requireSession(); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}

	result, err := webapp.InsertModelInput(ctx, s.DB, input, nil)
	if err != nil {
		return nil, fmt.Errorf("insert glass change: %w", err)
	}

	return result, nil
}

func (s *GlassChangeService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.GlassChangeKey, *models.GlassChange],
) (wmodels.RowsAffectedResponse, error) {
	if err := s.requireSession(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if input.Keys == nil || input.Keys.Code == "" {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("glass change code is required", nil)
	}

	rowsAffected, err := webapp.UpdateModelInput(ctx, s.DB, input.Keys, input.Input, nil)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("update glass change %s: %w", input.Keys.Code, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound(
			"glass change not found",
			map[string]any{"code": input.Keys.Code},
		)
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *GlassChangeService) Delete(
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
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("glass change code is required", nil)
	}

	rowsAffected, err := webapp.DeleteModel(
		ctx,
		s.DB,
		[]types.DBModel{models.GlassChangeKey{Code: code}},
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete glass change %s: %w", code, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound(
			"glass change not found",
			map[string]any{"code": code},
		)
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *GlassChangeService) Detail(
	ctx context.Context,
	code string,
) (*models.GlassChange, error) {
	if err := s.requireSession(); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if code == "" {
		return nil, webapp.BadRequest("glass change code is required", nil)
	}

	result, err := webapp.FetchModel(
		ctx,
		s.DB,
		models.GlassChangeKey{Code: code},
		&models.GlassChange{},
	)
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("glass change not found", map[string]any{"code": code})
		}
		return nil, fmt.Errorf("fetch glass change %s: %w", code, err)
	}

	return result, nil
}

func (s *GlassChangeService) List(
	ctx context.Context,
	params modelbind.CollectionParams,
) (wmodels.CollectionResponse[*models.GlassChange], error) {
	if err := s.requireSession(); err != nil {
		return wmodels.CollectionResponse[*models.GlassChange]{}, err
	}
	if err := s.requireDB(); err != nil {
		return wmodels.CollectionResponse[*models.GlassChange]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(ctx, s.DB, &models.GlassChange{}, params)
	if err != nil {
		return wmodels.CollectionResponse[*models.GlassChange]{}, fmt.Errorf(
			"fetch glass change collection: %w",
			err,
		)
	}

	return wmodels.CollectionResponse[*models.GlassChange]{
		Rows: rows,
		Agg:  total,
	}, nil
}

func (s *GlassChangeService) requireSession() error {
	if s.Session == nil {
		return apperrors.SessionRequired()
	}

	return nil
}

func (s *GlassChangeService) requireDB() error {
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}
