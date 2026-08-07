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

type GlassColorService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewGlassColorService(ctx webapp.ServiceContext) any {
	return &GlassColorService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterGlassColorService() {
	webapp.MustRegisterService(
		"GlassColor",
		&GlassColorService{},
		NewGlassColorService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *GlassColorService) Create(
	ctx context.Context,
	input modelbind.ModelInput[*models.GlassColor],
) (map[string]any, error) {
	if err := s.requireSession(); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}

	result, err := webapp.InsertModelInput(ctx, s.DB, input, nil)
	if err != nil {
		return nil, fmt.Errorf("insert glass color: %w", err)
	}

	return result, nil
}

func (s *GlassColorService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.GlassColorKey, *models.GlassColor],
) (wmodels.RowsAffectedResponse, error) {
	if err := s.requireSession(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if input.Keys == nil || input.Keys.Code == "" {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("glass color code is required", nil)
	}

	rowsAffected, err := webapp.UpdateModelInput(ctx, s.DB, input.Keys, input.Input, nil)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("update glass color %s: %w", input.Keys.Code, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound(
			"glass color not found",
			map[string]any{"code": input.Keys.Code},
		)
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *GlassColorService) Delete(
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
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("glass color code is required", nil)
	}

	rowsAffected, err := webapp.DeleteModel(
		ctx,
		s.DB,
		[]types.DBModel{models.GlassColorKey{Code: code}},
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete glass color %s: %w", code, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound(
			"glass color not found",
			map[string]any{"code": code},
		)
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *GlassColorService) Detail(
	ctx context.Context,
	code string,
) (*models.GlassColor, error) {
	if err := s.requireSession(); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if code == "" {
		return nil, webapp.BadRequest("glass color code is required", nil)
	}

	result, err := webapp.FetchModel(
		ctx,
		s.DB,
		models.GlassColorKey{Code: code},
		&models.GlassColor{},
	)
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("glass color not found", map[string]any{"code": code})
		}
		return nil, fmt.Errorf("fetch glass color %s: %w", code, err)
	}

	return result, nil
}

func (s *GlassColorService) List(
	ctx context.Context,
	params modelbind.CollectionParams,
) (wmodels.CollectionResponse[*models.GlassColor], error) {
	if err := s.requireSession(); err != nil {
		return wmodels.CollectionResponse[*models.GlassColor]{}, err
	}
	if err := s.requireDB(); err != nil {
		return wmodels.CollectionResponse[*models.GlassColor]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(ctx, s.DB, &models.GlassColor{}, params)
	if err != nil {
		return wmodels.CollectionResponse[*models.GlassColor]{}, fmt.Errorf(
			"fetch glass color collection: %w",
			err,
		)
	}

	return wmodels.CollectionResponse[*models.GlassColor]{
		Rows: rows,
		Agg:  total,
	}, nil
}

func (s *GlassColorService) requireSession() error {
	if s.Session == nil {
		return apperrors.SessionRequired()
	}

	return nil
}

func (s *GlassColorService) requireDB() error {
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}
