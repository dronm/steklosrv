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

type ProductParserStatService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewProductParserStatService(ctx webapp.ServiceContext) any {
	return &ProductParserStatService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterProductParserStatService() {
	webapp.MustRegisterService(
		"ProductParserStat",
		&ProductParserStatService{},
		NewProductParserStatService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *ProductParserStatService) Create(ctx context.Context, input modelbind.ModelInput[*models.ProductParserStat]) (map[string]any, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}

	result, err := webapp.InsertModelInput(ctx, s.DB, input, nil)
	if err != nil {
		return nil, fmt.Errorf("insert productParserStat: %w", err)
	}

	return result, nil
}

func (s *ProductParserStatService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.ProductParserStatKey, *models.ProductParserStat],
) (wmodels.RowsAffectedResponse, error) {
	if s.Session == nil {
		return wmodels.RowsAffectedResponse{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}

	if input.Keys == nil {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("productParserStat key is required", nil)
	}

	if input.Keys.ID <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("productParserStat id is required", nil)
	}

	rowsAffected, err := webapp.UpdateModelInput(
		ctx,
		s.DB,
		input.Keys,
		input.Input,
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("update productParserStat %d: %w", input.Keys.ID, err)
	}

	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("productParserStat not found", map[string]any{
			"id": input.Keys.ID,
		})
	}

	return wmodels.RowsAffectedResponse{
		RowsAffected: rowsAffected,
	}, nil
}

func (s *ProductParserStatService) Delete(ctx context.Context, id int) (wmodels.RowsAffectedResponse, error) {
	if s.Session == nil {
		return wmodels.RowsAffectedResponse{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if id <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("productParserStat id is required", nil)
	}

	rowsAffected, err := webapp.DeleteModel(
		ctx,
		s.DB,
		[]types.DBModel{models.ProductParserStatKey{ID: id}},
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete productParserStat %d: %w", id, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("productParserStat not found", map[string]any{"id": id})
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *ProductParserStatService) Detail(ctx context.Context, id int) (*models.ProductParserStat, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, webapp.BadRequest("productParserStat id is required", nil)
	}

	result, err := webapp.FetchModel(ctx, s.DB, models.ProductParserStatKey{ID: id}, &models.ProductParserStat{})
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("productParserStat not found", map[string]any{"id": id})
		}
		return nil, fmt.Errorf("fetch productParserStat %d: %w", id, err)
	}

	return result, nil
}

func (s *ProductParserStatService) List(ctx context.Context, params modelbind.CollectionParams) (wmodels.CollectionResponse[*models.ProductParserStat], error) {
	if s.Session == nil {
		return wmodels.CollectionResponse[*models.ProductParserStat]{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.CollectionResponse[*models.ProductParserStat]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(ctx, s.DB, &models.ProductParserStat{}, params)
	if err != nil {
		return wmodels.CollectionResponse[*models.ProductParserStat]{}, fmt.Errorf("fetch productParserStat collection: %w", err)
	}

	return wmodels.CollectionResponse[*models.ProductParserStat]{
		Rows:  rows,
		Agg: total,
	}, nil
}

func (s *ProductParserStatService) requireDB() error {
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}
