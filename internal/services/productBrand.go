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

type ProductBrandService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewProductBrandService(ctx webapp.ServiceContext) any {
	return &ProductBrandService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterProductBrandService() {
	webapp.MustRegisterService(
		"ProductBrand",
		&ProductBrandService{},
		NewProductBrandService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *ProductBrandService) Create(
	ctx context.Context,
	input modelbind.ModelInput[*models.ProductBrand],
) (map[string]any, error) {
	if err := s.requireSession(); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}

	result, err := webapp.InsertModelInput(ctx, s.DB, input, nil)
	if err != nil {
		return nil, fmt.Errorf("insert product brand: %w", err)
	}

	return result, nil
}

func (s *ProductBrandService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.ProductBrandKey, *models.ProductBrand],
) (wmodels.RowsAffectedResponse, error) {
	if err := s.requireSession(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if input.Keys == nil || input.Keys.ID <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("product brand id is required", nil)
	}

	rowsAffected, err := webapp.UpdateModelInput(ctx, s.DB, input.Keys, input.Input, nil)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("update product brand %d: %w", input.Keys.ID, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound(
			"product brand not found",
			map[string]any{"id": input.Keys.ID},
		)
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *ProductBrandService) Delete(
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
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("product brand id is required", nil)
	}

	rowsAffected, err := webapp.DeleteModel(
		ctx,
		s.DB,
		[]types.DBModel{models.ProductBrandKey{ID: id}},
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete product brand %d: %w", id, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound(
			"product brand not found",
			map[string]any{"id": id},
		)
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *ProductBrandService) Detail(
	ctx context.Context,
	id int,
) (*models.ProductBrand, error) {
	if err := s.requireSession(); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, webapp.BadRequest("product brand id is required", nil)
	}

	result, err := webapp.FetchModel(
		ctx,
		s.DB,
		models.ProductBrandKey{ID: id},
		&models.ProductBrand{},
	)
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("product brand not found", map[string]any{"id": id})
		}
		return nil, fmt.Errorf("fetch product brand %d: %w", id, err)
	}

	return result, nil
}

func (s *ProductBrandService) List(
	ctx context.Context,
	params modelbind.CollectionParams,
) (wmodels.CollectionResponse[*models.ProductBrand], error) {
	if err := s.requireSession(); err != nil {
		return wmodels.CollectionResponse[*models.ProductBrand]{}, err
	}
	if err := s.requireDB(); err != nil {
		return wmodels.CollectionResponse[*models.ProductBrand]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(ctx, s.DB, &models.ProductBrand{}, params)
	if err != nil {
		return wmodels.CollectionResponse[*models.ProductBrand]{}, fmt.Errorf(
			"fetch product brand collection: %w",
			err,
		)
	}

	return wmodels.CollectionResponse[*models.ProductBrand]{
		Rows: rows,
		Agg:  total,
	}, nil
}

func (s *ProductBrandService) requireSession() error {
	if s.Session == nil {
		return apperrors.SessionRequired()
	}

	return nil
}

func (s *ProductBrandService) requireDB() error {
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}
