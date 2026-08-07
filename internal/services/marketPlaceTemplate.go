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

type MarketPlaceTemplateService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewMarketPlaceTemplateService(ctx webapp.ServiceContext) any {
	return &MarketPlaceTemplateService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterMarketPlaceTemplateService() {
	webapp.MustRegisterService(
		"MarketPlaceTemplate",
		&MarketPlaceTemplateService{},
		NewMarketPlaceTemplateService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *MarketPlaceTemplateService) Create(ctx context.Context, input modelbind.ModelInput[*models.MarketPlaceTemplate]) (map[string]any, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}

	result, err := webapp.InsertModelInput(ctx, s.DB, input, nil)
	if err != nil {
		return nil, fmt.Errorf("insert marketPlaceTemplate: %w", err)
	}

	return result, nil
}

func (s *MarketPlaceTemplateService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.MarketPlaceTemplateKey, *models.MarketPlaceTemplate],
) (wmodels.RowsAffectedResponse, error) {
	if s.Session == nil {
		return wmodels.RowsAffectedResponse{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}

	if input.Keys == nil {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("marketPlaceTemplate key is required", nil)
	}

	if input.Keys.Code == "" {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("marketPlaceTemplate code is required", nil)
	}

	rowsAffected, err := webapp.UpdateModelInput(
		ctx,
		s.DB,
		input.Keys,
		input.Input,
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("update marketPlaceTemplate %s: %w", input.Keys.Code, err)
	}

	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("marketPlaceTemplate not found", map[string]any{
			"code": input.Keys.Code,
		})
	}

	return wmodels.RowsAffectedResponse{
		RowsAffected: rowsAffected,
	}, nil
}

func (s *MarketPlaceTemplateService) Delete(ctx context.Context, code string) (wmodels.RowsAffectedResponse, error) {
	if s.Session == nil {
		return wmodels.RowsAffectedResponse{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if code == "" {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("marketPlaceTemplate code is required", nil)
	}

	rowsAffected, err := webapp.DeleteModel(
		ctx,
		s.DB,
		[]types.DBModel{models.MarketPlaceTemplateKey{Code: code}},
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete marketPlaceTemplate %s: %w", code, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("marketPlaceTemplate not found", map[string]any{"code": code})
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *MarketPlaceTemplateService) Detail(ctx context.Context, code string) (*models.MarketPlaceTemplate, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if code == "" {
		return nil, webapp.BadRequest("marketPlaceTemplate code is required", nil)
	}

	result, err := webapp.FetchModel(ctx, s.DB, models.MarketPlaceTemplateKey{Code: code}, &models.MarketPlaceTemplate{})
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("marketPlaceTemplate not found", map[string]any{"code": code})
		}
		return nil, fmt.Errorf("fetch marketPlaceTemplate %s: %w", code, err)
	}

	return result, nil
}

func (s *MarketPlaceTemplateService) List(ctx context.Context, params modelbind.CollectionParams) (wmodels.CollectionResponse[*models.MarketPlaceTemplate], error) {
	if s.Session == nil {
		return wmodels.CollectionResponse[*models.MarketPlaceTemplate]{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.CollectionResponse[*models.MarketPlaceTemplate]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(ctx, s.DB, &models.MarketPlaceTemplate{}, params)
	if err != nil {
		return wmodels.CollectionResponse[*models.MarketPlaceTemplate]{}, fmt.Errorf("fetch marketPlaceTemplate collection: %w", err)
	}

	return wmodels.CollectionResponse[*models.MarketPlaceTemplate]{
		Rows:  rows,
		Agg: total,
	}, nil
}

func (s *MarketPlaceTemplateService) requireDB() error {
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}
