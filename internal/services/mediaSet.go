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

type MediaSetService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewMediaSetService(ctx webapp.ServiceContext) any {
	return &MediaSetService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterMediaSetService() {
	webapp.MustRegisterService(
		"MediaSet",
		&MediaSetService{},
		NewMediaSetService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *MediaSetService) Create(ctx context.Context, input modelbind.ModelInput[*models.MediaSet]) (map[string]any, error) {
	if err := s.requireReady(); err != nil {
		return nil, err
	}

	result, err := webapp.InsertModelInput(ctx, s.DB, input, nil)
	if err != nil {
		return nil, fmt.Errorf("insert media set: %w", err)
	}

	return result, nil
}

func (s *MediaSetService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.MediaSetKey, *models.MediaSet],
) (wmodels.RowsAffectedResponse, error) {
	if err := s.requireReady(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if input.Keys == nil || input.Keys.ID <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("media set id is required", nil)
	}

	rowsAffected, err := webapp.UpdateModelInput(ctx, s.DB, input.Keys, input.Input, nil)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("update media set %d: %w", input.Keys.ID, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("media set not found", map[string]any{"id": input.Keys.ID})
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *MediaSetService) Delete(ctx context.Context, id int) (wmodels.RowsAffectedResponse, error) {
	if err := s.requireReady(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if id <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("media set id is required", nil)
	}

	rowsAffected, err := webapp.DeleteModel(
		ctx,
		s.DB,
		[]types.DBModel{models.MediaSetKey{ID: id}},
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete media set %d: %w", id, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("media set not found", map[string]any{"id": id})
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *MediaSetService) Detail(ctx context.Context, id int) (*models.MediaSet, error) {
	if err := s.requireReady(); err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, webapp.BadRequest("media set id is required", nil)
	}

	result, err := webapp.FetchModel(ctx, s.DB, models.MediaSetKey{ID: id}, &models.MediaSet{})
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("media set not found", map[string]any{"id": id})
		}
		return nil, fmt.Errorf("fetch media set %d: %w", id, err)
	}

	return result, nil
}

func (s *MediaSetService) List(ctx context.Context, params modelbind.CollectionParams) (wmodels.CollectionResponse[*models.MediaSet], error) {
	if err := s.requireReady(); err != nil {
		return wmodels.CollectionResponse[*models.MediaSet]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(ctx, s.DB, &models.MediaSet{}, params)
	if err != nil {
		return wmodels.CollectionResponse[*models.MediaSet]{}, fmt.Errorf("fetch media set collection: %w", err)
	}

	return wmodels.CollectionResponse[*models.MediaSet]{Rows: rows, Agg: total}, nil
}

func (s *MediaSetService) requireReady() error {
	if s.Session == nil {
		return apperrors.SessionRequired()
	}
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}
