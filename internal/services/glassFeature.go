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

type GlassFeatureService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewGlassFeatureService(ctx webapp.ServiceContext) any {
	return &GlassFeatureService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterGlassFeatureService() {
	webapp.MustRegisterService(
		"GlassFeature",
		&GlassFeatureService{},
		NewGlassFeatureService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *GlassFeatureService) Create(
	ctx context.Context,
	input modelbind.ModelInput[*models.GlassFeature],
) (map[string]any, error) {
	if err := s.requireSession(); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}

	result, err := webapp.InsertModelInput(ctx, s.DB, input, nil)
	if err != nil {
		return nil, fmt.Errorf("insert glass feature: %w", err)
	}

	return result, nil
}

func (s *GlassFeatureService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.GlassFeatureKey, *models.GlassFeature],
) (wmodels.RowsAffectedResponse, error) {
	if err := s.requireSession(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if input.Keys == nil || input.Keys.Code == "" {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("glass feature code is required", nil)
	}

	rowsAffected, err := webapp.UpdateModelInput(ctx, s.DB, input.Keys, input.Input, nil)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("update glass feature %s: %w", input.Keys.Code, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound(
			"glass feature not found",
			map[string]any{"code": input.Keys.Code},
		)
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *GlassFeatureService) Delete(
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
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("glass feature code is required", nil)
	}

	rowsAffected, err := webapp.DeleteModel(
		ctx,
		s.DB,
		[]types.DBModel{models.GlassFeatureKey{Code: code}},
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete glass feature %s: %w", code, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound(
			"glass feature not found",
			map[string]any{"code": code},
		)
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *GlassFeatureService) Detail(
	ctx context.Context,
	code string,
) (*models.GlassFeature, error) {
	if err := s.requireSession(); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if code == "" {
		return nil, webapp.BadRequest("glass feature code is required", nil)
	}

	result, err := webapp.FetchModel(
		ctx,
		s.DB,
		models.GlassFeatureKey{Code: code},
		&models.GlassFeature{},
	)
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("glass feature not found", map[string]any{"code": code})
		}
		return nil, fmt.Errorf("fetch glass feature %s: %w", code, err)
	}

	return result, nil
}

func (s *GlassFeatureService) List(
	ctx context.Context,
	params modelbind.CollectionParams,
) (wmodels.CollectionResponse[*models.GlassFeature], error) {
	if err := s.requireSession(); err != nil {
		return wmodels.CollectionResponse[*models.GlassFeature]{}, err
	}
	if err := s.requireDB(); err != nil {
		return wmodels.CollectionResponse[*models.GlassFeature]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(ctx, s.DB, &models.GlassFeature{}, params)
	if err != nil {
		return wmodels.CollectionResponse[*models.GlassFeature]{}, fmt.Errorf(
			"fetch glass feature collection: %w",
			err,
		)
	}

	return wmodels.CollectionResponse[*models.GlassFeature]{
		Rows: rows,
		Agg:  total,
	}, nil
}

func (s *GlassFeatureService) requireSession() error {
	if s.Session == nil {
		return apperrors.SessionRequired()
	}

	return nil
}

func (s *GlassFeatureService) requireDB() error {
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}
