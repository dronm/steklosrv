package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/dronm/ds/v4"
	"github.com/dronm/modelbind"
	"github.com/dronm/session"
	"github.com/dronm/steklomarket/internal/apperrors"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
	wmodels "github.com/dronm/webapp/models"
)

type ProductParseResultService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewProductParseResultService(ctx webapp.ServiceContext) any {
	return &ProductParseResultService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterProductParseResultService() {
	webapp.MustRegisterService(
		"ProductParseResult",
		&ProductParseResultService{},
		NewProductParseResultService,
	)
}

func (s *ProductParseResultService) Detail(
	ctx context.Context,
	id int,
) (*models.ProductParseResult, error) {
	if err := s.requireSession(); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, webapp.BadRequest("product parse result id is required", nil)
	}

	result, err := webapp.FetchModel(
		ctx,
		s.DB,
		models.ProductParseResultKey{ID: id},
		&models.ProductParseResult{},
	)
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound(
				"product parse result not found",
				map[string]any{"id": id},
			)
		}
		return nil, fmt.Errorf("fetch product parse result %d: %w", id, err)
	}

	return result, nil
}

func (s *ProductParseResultService) List(
	ctx context.Context,
	params modelbind.CollectionParams,
) (wmodels.CollectionResponse[*models.ProductParseResultList], error) {
	if err := s.requireSession(); err != nil {
		return wmodels.CollectionResponse[*models.ProductParseResultList]{}, err
	}
	if err := s.requireDB(); err != nil {
		return wmodels.CollectionResponse[*models.ProductParseResultList]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(
		ctx,
		s.DB,
		&models.ProductParseResultList{},
		params,
	)
	if err != nil {
		return wmodels.CollectionResponse[*models.ProductParseResultList]{}, fmt.Errorf(
			"fetch product parse result collection: %w",
			err,
		)
	}

	return wmodels.CollectionResponse[*models.ProductParseResultList]{
		Rows: rows,
		Agg:  total,
	}, nil
}

func (s *ProductParseResultService) requireSession() error {
	if s.Session == nil {
		return apperrors.SessionRequired()
	}

	return nil
}

func (s *ProductParseResultService) requireDB() error {
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}
