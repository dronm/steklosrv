package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/dronm/ds/v4"
	"github.com/dronm/modelbind"

	"github.com/dronm/steklomarket/internal/apperrors"
	"github.com/dronm/steklomarket/internal/models"

	"github.com/dronm/session"
	"github.com/dronm/webapp"
	wmodels "github.com/dronm/webapp/models"
)

type CatalogueItemService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewCatalogueItemService(ctx webapp.ServiceContext) any {
	return &CatalogueItemService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterCatalogueItemService() {
	webapp.MustRegisterService(
		"CatalogueItem",
		&CatalogueItemService{},
		NewCatalogueItemService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *CatalogueItemService) Create(ctx context.Context, input modelbind.ModelInput[*models.CatalogueItem]) (map[string]any, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}

	result, err := webapp.InsertModelInput(ctx, s.DB, input, nil)
	if err != nil {
		return nil, fmt.Errorf("insert catalogueItem: %w", err)
	}

	return result, nil
}

func (s *CatalogueItemService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.CatalogueItemKey, *models.CatalogueItem],
) (wmodels.RowsAffectedResponse, error) {
	if s.Session == nil {
		return wmodels.RowsAffectedResponse{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}

	if input.Keys == nil {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("catalogueItem key is required", nil)
	}
	if input.Keys.GroupCode == "" {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("catalogueItem group_code is required", nil)
	}
	if input.Keys.ItemCode == "" {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("catalogueItem item_code is required", nil)
	}

	rowsAffected, err := webapp.UpdateModelInput(
		ctx,
		s.DB,
		input.Keys,
		input.Input,
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("update catalogueItem %s/%s: %w", input.Keys.GroupCode, input.Keys.ItemCode, err)
	}

	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("catalogueItem not found", map[string]any{
			"group_code": input.Keys.GroupCode,
			"item_code":  input.Keys.ItemCode,
		})
	}

	return wmodels.RowsAffectedResponse{
		RowsAffected: rowsAffected,
	}, nil
}

func (s *CatalogueItemService) Delete(ctx context.Context, key models.CatalogueItemKey) (wmodels.RowsAffectedResponse, error) {
	if s.Session == nil {
		return wmodels.RowsAffectedResponse{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if key.GroupCode == "" {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("catalogueItem group_code is required", nil)
	}
	if key.ItemCode == "" {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("catalogueItem item_code is required", nil)
	}

	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("get primary connection: %w", err)
	}
	defer s.DB.Release(poolConn, connID)

	commandTag, err := poolConn.Conn().Exec(
		ctx,
		`DELETE FROM public.catalogue_items
		WHERE group_code = $1
			AND item_code = $2`,
		key.GroupCode,
		key.ItemCode,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete catalogueItem %s/%s: %w", key.GroupCode, key.ItemCode, err)
	}

	rowsAffected := commandTag.RowsAffected()
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("catalogueItem not found", map[string]any{
			"group_code": key.GroupCode,
			"item_code":  key.ItemCode,
		})
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *CatalogueItemService) Detail(ctx context.Context, key models.CatalogueItemKey) (*models.CatalogueItem, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if key.GroupCode == "" {
		return nil, webapp.BadRequest("catalogueItem group_code is required", nil)
	}
	if key.ItemCode == "" {
		return nil, webapp.BadRequest("catalogueItem item_code is required", nil)
	}

	result, err := webapp.FetchModel(ctx, s.DB, key, &models.CatalogueItem{})
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("catalogueItem not found", map[string]any{
				"group_code": key.GroupCode,
				"item_code":  key.ItemCode,
			})
		}
		return nil, fmt.Errorf("fetch catalogueItem %s/%s: %w", key.GroupCode, key.ItemCode, err)
	}

	return result, nil
}

func (s *CatalogueItemService) List(ctx context.Context, params modelbind.CollectionParams) (wmodels.CollectionResponse[*models.CatalogueItem], error) {
	if s.Session == nil {
		return wmodels.CollectionResponse[*models.CatalogueItem]{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.CollectionResponse[*models.CatalogueItem]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(ctx, s.DB, &models.CatalogueItem{}, params)
	if err != nil {
		return wmodels.CollectionResponse[*models.CatalogueItem]{}, fmt.Errorf("fetch catalogueItem collection: %w", err)
	}

	return wmodels.CollectionResponse[*models.CatalogueItem]{
		Rows: rows,
		Agg:  total,
	}, nil
}

func (s *CatalogueItemService) requireDB() error {
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}
