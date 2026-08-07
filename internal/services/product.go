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

type ProductService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewProductService(ctx webapp.ServiceContext) any {
	return &ProductService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterProductService() {
	webapp.MustRegisterService(
		"Product",
		&ProductService{},
		NewProductService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *ProductService) Create(ctx context.Context, input modelbind.ModelInput[*models.Product]) (map[string]any, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}

	result, err := webapp.InsertModelInput(ctx, s.DB, input, nil)
	if err != nil {
		return nil, fmt.Errorf("insert product: %w", err)
	}

	return result, nil
}

func (s *ProductService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.ProductKey, *models.Product],
) (wmodels.RowsAffectedResponse, error) {
	if s.Session == nil {
		return wmodels.RowsAffectedResponse{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if input.Keys == nil || input.Keys.ID <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("product id is required", nil)
	}

	userID, err := loggedUserID(s.Session)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}

	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf(
			"get primary connection for product %d: %w",
			input.Keys.ID,
			err,
		)
	}
	defer s.DB.Release(poolConn, connID)
	conn := poolConn.Conn()

	var rowsAffected int64
	err = withProductParseTransaction(ctx, conn, func() error {
		var updateErr error
		rowsAffected, updateErr = applyProductUpdateWithOverrides(
			ctx,
			conn,
			input.Keys.ID,
			input.Input,
			userID,
		)
		return updateErr
	})
	if err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *ProductService) Delete(ctx context.Context, id int) (wmodels.RowsAffectedResponse, error) {
	if s.Session == nil {
		return wmodels.RowsAffectedResponse{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if id <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("product id is required", nil)
	}

	rowsAffected, err := webapp.DeleteModel(
		ctx,
		s.DB,
		[]types.DBModel{models.ProductKey{ID: id}},
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete product %d: %w", id, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("product not found", map[string]any{"id": id})
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *ProductService) Detail(ctx context.Context, id int) (*models.ProductDetail, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, webapp.BadRequest("product id is required", nil)
	}

	product, err := webapp.FetchModel(ctx, s.DB, models.ProductKey{ID: id}, &models.Product{})
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("product not found", map[string]any{"id": id})
		}
		return nil, fmt.Errorf("fetch product %d: %w", id, err)
	}

	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, fmt.Errorf("get primary connection for product %d alternatives: %w", id, err)
	}
	defer s.DB.Release(poolConn, connID)

	alternatives, err := loadProductEurocodeAlternatives(ctx, poolConn.Conn(), id, product.Eurocode)
	if err != nil {
		return nil, err
	}

	return &models.ProductDetail{
		Product:              *product,
		EurocodeAlternatives: alternatives,
	}, nil
}

func (s *ProductService) List(ctx context.Context, params modelbind.CollectionParams) (wmodels.CollectionResponse[*models.ProductList], error) {
	if s.Session == nil {
		return wmodels.CollectionResponse[*models.ProductList]{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.CollectionResponse[*models.ProductList]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(ctx, s.DB, &models.ProductList{}, params)
	if err != nil {
		return wmodels.CollectionResponse[*models.ProductList]{}, fmt.Errorf("fetch product collection: %w", err)
	}

	return wmodels.CollectionResponse[*models.ProductList]{
		Rows: rows,
		Agg:  total,
	}, nil
}

func (s *ProductService) requireDB() error {
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}
