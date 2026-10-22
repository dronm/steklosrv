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

type MarketPlaceService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewMarketPlaceService(ctx webapp.ServiceContext) any {
	return &MarketPlaceService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterMarketPlaceService() {
	webapp.MustRegisterService(
		"MarketPlace",
		&MarketPlaceService{},
		NewMarketPlaceService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *MarketPlaceService) Create(ctx context.Context, input modelbind.ModelInput[*models.MarketPlace]) (map[string]any, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}

	result, err := webapp.InsertModelInput(ctx, s.DB, input, nil)
	if err != nil {
		return nil, fmt.Errorf("insert marketPlace: %w", err)
	}

	return result, nil
}

func (s *MarketPlaceService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.MarketPlaceKey, *models.MarketPlace],
) (wmodels.RowsAffectedResponse, error) {
	if s.Session == nil {
		return wmodels.RowsAffectedResponse{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}

	if input.Keys == nil {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("marketPlace key is required", nil)
	}

	if input.Keys.Code == "" {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("marketPlace code is required", nil)
	}

	rowsAffected, err := webapp.UpdateModelInput(
		ctx,
		s.DB,
		input.Keys,
		input.Input,
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("update marketPlace %s: %w", input.Keys.Code, err)
	}

	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("marketPlace not found", map[string]any{
			"code": input.Keys.Code,
		})
	}

	return wmodels.RowsAffectedResponse{
		RowsAffected: rowsAffected,
	}, nil
}

func (s *MarketPlaceService) Delete(ctx context.Context, code string) (wmodels.RowsAffectedResponse, error) {
	if s.Session == nil {
		return wmodels.RowsAffectedResponse{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if code == "" {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("marketPlace code is required", nil)
	}

	rowsAffected, err := webapp.DeleteModel(
		ctx,
		s.DB,
		[]types.DBModel{models.MarketPlaceKey{Code: code}},
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete marketPlace %s: %w", code, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("marketPlace not found", map[string]any{"code": code})
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *MarketPlaceService) Detail(ctx context.Context, code string) (*models.MarketPlaceDetail, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if code == "" {
		return nil, webapp.BadRequest("marketPlace code is required", nil)
	}

	result, err := webapp.FetchModel(ctx, s.DB, models.MarketPlaceKey{Code: code}, &models.MarketPlaceDetail{})
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("marketPlace not found", map[string]any{"code": code})
		}
		return nil, fmt.Errorf("fetch marketPlace %s: %w", code, err)
	}

	return result, nil
}

func (s *MarketPlaceService) List(ctx context.Context, params modelbind.CollectionParams) (wmodels.CollectionResponse[*models.MarketPlaceList], error) {
	if s.Session == nil {
		return wmodels.CollectionResponse[*models.MarketPlaceList]{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.CollectionResponse[*models.MarketPlaceList]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(ctx, s.DB, &models.MarketPlaceList{}, params)
	if err != nil {
		return wmodels.CollectionResponse[*models.MarketPlaceList]{}, fmt.Errorf("fetch marketPlace collection: %w", err)
	}

	return wmodels.CollectionResponse[*models.MarketPlaceList]{
		Rows: rows,
		Agg:  total,
	}, nil
}

func (s *MarketPlaceService) requireDB() error {
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}
