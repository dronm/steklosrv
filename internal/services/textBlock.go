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

type TextBlockService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewTextBlockService(ctx webapp.ServiceContext) any {
	return &TextBlockService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterTextBlockService() {
	webapp.MustRegisterService(
		"TextBlock",
		&TextBlockService{},
		NewTextBlockService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *TextBlockService) Create(ctx context.Context, input modelbind.ModelInput[*models.TextBlock]) (map[string]any, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}

	result, err := webapp.InsertModelInput(ctx, s.DB, input, nil)
	if err != nil {
		return nil, fmt.Errorf("insert textBlock: %w", err)
	}

	return result, nil
}

func (s *TextBlockService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.TextBlockKey, *models.TextBlock],
) (wmodels.RowsAffectedResponse, error) {
	if s.Session == nil {
		return wmodels.RowsAffectedResponse{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}

	if input.Keys == nil {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("textBlock key is required", nil)
	}

	if input.Keys.Code == "" {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("textBlock code is required", nil)
	}

	rowsAffected, err := webapp.UpdateModelInput(
		ctx,
		s.DB,
		input.Keys,
		input.Input,
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("update textBlock %s: %w", input.Keys.Code, err)
	}

	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("textBlock not found", map[string]any{
			"code": input.Keys.Code,
		})
	}

	return wmodels.RowsAffectedResponse{
		RowsAffected: rowsAffected,
	}, nil
}

func (s *TextBlockService) Delete(ctx context.Context, code string) (wmodels.RowsAffectedResponse, error) {
	if s.Session == nil {
		return wmodels.RowsAffectedResponse{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if code == "" {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("textBlock code is required", nil)
	}

	rowsAffected, err := webapp.DeleteModel(
		ctx,
		s.DB,
		[]types.DBModel{models.TextBlockKey{Code: code}},
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete textBlock %s: %w", code, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("textBlock not found", map[string]any{"code": code})
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *TextBlockService) Detail(ctx context.Context, code string) (*models.TextBlock, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if code == "" {
		return nil, webapp.BadRequest("textBlock code is required", nil)
	}

	result, err := webapp.FetchModel(ctx, s.DB, models.TextBlockKey{Code: code}, &models.TextBlock{})
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("textBlock not found", map[string]any{"code": code})
		}
		return nil, fmt.Errorf("fetch textBlock %s: %w", code, err)
	}

	return result, nil
}

func (s *TextBlockService) List(ctx context.Context, params modelbind.CollectionParams) (wmodels.CollectionResponse[*models.TextBlock], error) {
	if s.Session == nil {
		return wmodels.CollectionResponse[*models.TextBlock]{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.CollectionResponse[*models.TextBlock]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(ctx, s.DB, &models.TextBlock{}, params)
	if err != nil {
		return wmodels.CollectionResponse[*models.TextBlock]{}, fmt.Errorf("fetch textBlock collection: %w", err)
	}

	return wmodels.CollectionResponse[*models.TextBlock]{
		Rows:  rows,
		Agg: total,
	}, nil
}

func (s *TextBlockService) requireDB() error {
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}
