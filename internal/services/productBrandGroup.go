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

type ProductBrandGroupService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewProductBrandGroupService(ctx webapp.ServiceContext) any {
	return &ProductBrandGroupService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterProductBrandGroupService() {
	webapp.MustRegisterService(
		"ProductBrandGroup",
		&ProductBrandGroupService{},
		NewProductBrandGroupService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *ProductBrandGroupService) Create(
	ctx context.Context,
	input modelbind.ModelInput[*models.ProductBrandGroup],
) (map[string]any, error) {
	if err := s.requireSession(); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}

	result, err := webapp.InsertModelInput(ctx, s.DB, input, nil)
	if err != nil {
		return nil, fmt.Errorf("insert product brand group: %w", err)
	}

	return result, nil
}

func (s *ProductBrandGroupService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.ProductBrandGroupKey, *models.ProductBrandGroup],
) (wmodels.RowsAffectedResponse, error) {
	if err := s.requireSession(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if input.Keys == nil || input.Keys.ID <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("product brand group id is required", nil)
	}

	rowsAffected, err := webapp.UpdateModelInput(ctx, s.DB, input.Keys, input.Input, nil)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("update product brand group %d: %w", input.Keys.ID, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound(
			"product brand group not found",
			map[string]any{"id": input.Keys.ID},
		)
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *ProductBrandGroupService) Delete(
	ctx context.Context,
	id int,
) (wmodels.RowsAffectedResponse, error) {
	if err := s.requireSession(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if id <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("product brand group id is required", nil)
	}

	rowsAffected, err := webapp.DeleteModel(
		ctx,
		s.DB,
		[]types.DBModel{models.ProductBrandGroupKey{ID: id}},
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete product brand group %d: %w", id, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound(
			"product brand group not found",
			map[string]any{"id": id},
		)
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *ProductBrandGroupService) Detail(
	ctx context.Context,
	id int,
) (*models.ProductBrandGroup, error) {
	if err := s.requireSession(); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, webapp.BadRequest("product brand group id is required", nil)
	}

	result, err := webapp.FetchModel(
		ctx,
		s.DB,
		models.ProductBrandGroupKey{ID: id},
		&models.ProductBrandGroup{},
	)
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("product brand group not found", map[string]any{"id": id})
		}
		return nil, fmt.Errorf("fetch product brand group %d: %w", id, err)
	}

	return result, nil
}

func (s *ProductBrandGroupService) List(
	ctx context.Context,
	params modelbind.CollectionParams,
) (wmodels.CollectionResponse[*models.ProductBrandGroup], error) {
	if err := s.requireSession(); err != nil {
		return wmodels.CollectionResponse[*models.ProductBrandGroup]{}, err
	}
	if err := s.requireDB(); err != nil {
		return wmodels.CollectionResponse[*models.ProductBrandGroup]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(ctx, s.DB, &models.ProductBrandGroup{}, params)
	if err != nil {
		return wmodels.CollectionResponse[*models.ProductBrandGroup]{}, fmt.Errorf(
			"fetch product brand group collection: %w",
			err,
		)
	}

	return wmodels.CollectionResponse[*models.ProductBrandGroup]{
		Rows: rows,
		Agg:  total,
	}, nil
}

func (s *ProductBrandGroupService) requireSession() error {
	if s.Session == nil {
		return apperrors.SessionRequired()
	}

	return nil
}

func (s *ProductBrandGroupService) requireDB() error {
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}
