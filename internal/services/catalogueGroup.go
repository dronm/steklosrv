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

type CatalogueGroupService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewCatalogueGroupService(ctx webapp.ServiceContext) any {
	return &CatalogueGroupService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterCatalogueGroupService() {
	webapp.MustRegisterService(
		"CatalogueGroup",
		&CatalogueGroupService{},
		NewCatalogueGroupService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *CatalogueGroupService) Create(ctx context.Context, input modelbind.ModelInput[*models.CatalogueGroup]) (map[string]any, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}

	result, err := webapp.InsertModelInput(ctx, s.DB, input, nil)
	if err != nil {
		return nil, fmt.Errorf("insert catalogueGroup: %w", err)
	}

	return result, nil
}

func (s *CatalogueGroupService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.CatalogueGroupKey, *models.CatalogueGroup],
) (wmodels.RowsAffectedResponse, error) {
	if s.Session == nil {
		return wmodels.RowsAffectedResponse{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}

	if input.Keys == nil {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("catalogueGroup key is required", nil)
	}

	if input.Keys.Code == "" {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("catalogueGroup code is required", nil)
	}

	rowsAffected, err := webapp.UpdateModelInput(
		ctx,
		s.DB,
		input.Keys,
		input.Input,
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("update catalogueGroup %s: %w", input.Keys.Code, err)
	}

	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("catalogueGroup not found", map[string]any{
			"code": input.Keys.Code,
		})
	}

	return wmodels.RowsAffectedResponse{
		RowsAffected: rowsAffected,
	}, nil
}

func (s *CatalogueGroupService) Delete(ctx context.Context, code string) (wmodels.RowsAffectedResponse, error) {
	if s.Session == nil {
		return wmodels.RowsAffectedResponse{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if code == "" {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("catalogueGroup code is required", nil)
	}

	rowsAffected, err := webapp.DeleteModel(
		ctx,
		s.DB,
		[]types.DBModel{models.CatalogueGroupKey{Code: code}},
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete catalogueGroup %s: %w", code, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("catalogueGroup not found", map[string]any{"code": code})
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *CatalogueGroupService) Detail(ctx context.Context, code string) (*models.CatalogueGroup, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if code == "" {
		return nil, webapp.BadRequest("catalogueGroup code is required", nil)
	}

	result, err := webapp.FetchModel(ctx, s.DB, models.CatalogueGroupKey{Code: code}, &models.CatalogueGroup{})
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("catalogueGroup not found", map[string]any{"code": code})
		}
		return nil, fmt.Errorf("fetch catalogueGroup %s: %w", code, err)
	}

	return result, nil
}

func (s *CatalogueGroupService) List(ctx context.Context, params modelbind.CollectionParams) (wmodels.CollectionResponse[*models.CatalogueGroup], error) {
	if s.Session == nil {
		return wmodels.CollectionResponse[*models.CatalogueGroup]{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.CollectionResponse[*models.CatalogueGroup]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(ctx, s.DB, &models.CatalogueGroup{}, params)
	if err != nil {
		return wmodels.CollectionResponse[*models.CatalogueGroup]{}, fmt.Errorf("fetch catalogueGroup collection: %w", err)
	}

	return wmodels.CollectionResponse[*models.CatalogueGroup]{
		Rows:  rows,
		Agg: total,
	}, nil
}

func (s *CatalogueGroupService) requireDB() error {
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}
