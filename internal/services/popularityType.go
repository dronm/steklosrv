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

type PopularityTypeService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewPopularityTypeService(ctx webapp.ServiceContext) any {
	return &PopularityTypeService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterPopularityTypeService() {
	webapp.MustRegisterService(
		"PopularityType",
		&PopularityTypeService{},
		NewPopularityTypeService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *PopularityTypeService) Create(ctx context.Context, input modelbind.ModelInput[*models.PopularityType]) (map[string]any, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}

	result, err := webapp.InsertModelInput(ctx, s.DB, input, nil)
	if err != nil {
		return nil, fmt.Errorf("insert popularityType: %w", err)
	}

	return result, nil
}

func (s *PopularityTypeService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.PopularityTypeKey, *models.PopularityType],
) (wmodels.RowsAffectedResponse, error) {
	if s.Session == nil {
		return wmodels.RowsAffectedResponse{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}

	if input.Keys == nil {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("popularityType key is required", nil)
	}

	if input.Keys.ID <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("popularityType id is required", nil)
	}

	rowsAffected, err := webapp.UpdateModelInput(
		ctx,
		s.DB,
		input.Keys,
		input.Input,
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("update popularityType %d: %w", input.Keys.ID, err)
	}

	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("popularityType not found", map[string]any{
			"id": input.Keys.ID,
		})
	}

	return wmodels.RowsAffectedResponse{
		RowsAffected: rowsAffected,
	}, nil
}

func (s *PopularityTypeService) Delete(ctx context.Context, id int) (wmodels.RowsAffectedResponse, error) {
	if s.Session == nil {
		return wmodels.RowsAffectedResponse{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if id <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("popularityType id is required", nil)
	}

	rowsAffected, err := webapp.DeleteModel(
		ctx,
		s.DB,
		[]types.DBModel{models.PopularityTypeKey{ID: id}},
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete popularityType %d: %w", id, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("popularityType not found", map[string]any{"id": id})
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *PopularityTypeService) Detail(ctx context.Context, id int) (*models.PopularityType, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, webapp.BadRequest("popularityType id is required", nil)
	}

	result, err := webapp.FetchModel(ctx, s.DB, models.PopularityTypeKey{ID: id}, &models.PopularityType{})
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("popularityType not found", map[string]any{"id": id})
		}
		return nil, fmt.Errorf("fetch popularityType %d: %w", id, err)
	}

	return result, nil
}

func (s *PopularityTypeService) List(ctx context.Context, params modelbind.CollectionParams) (wmodels.CollectionResponse[*models.PopularityType], error) {
	if s.Session == nil {
		return wmodels.CollectionResponse[*models.PopularityType]{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.CollectionResponse[*models.PopularityType]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(ctx, s.DB, &models.PopularityType{}, params)
	if err != nil {
		return wmodels.CollectionResponse[*models.PopularityType]{}, fmt.Errorf("fetch popularityType collection: %w", err)
	}

	return wmodels.CollectionResponse[*models.PopularityType]{
		Rows:  rows,
		Agg: total,
	}, nil
}

func (s *PopularityTypeService) requireDB() error {
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}
