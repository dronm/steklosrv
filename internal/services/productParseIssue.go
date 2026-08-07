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

type ProductParseIssueService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewProductParseIssueService(ctx webapp.ServiceContext) any {
	return &ProductParseIssueService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterProductParseIssueService() {
	webapp.MustRegisterService(
		"ProductParseIssue",
		&ProductParseIssueService{},
		NewProductParseIssueService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *ProductParseIssueService) Detail(
	ctx context.Context,
	id int64,
) (*models.ProductParseIssue, error) {
	if err := s.requireSession(); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, webapp.BadRequest("product parse issue id is required", nil)
	}

	result, err := webapp.FetchModel(
		ctx,
		s.DB,
		models.ProductParseIssueKey{ID: id},
		&models.ProductParseIssue{},
	)
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound(
				"product parse issue not found",
				map[string]any{"id": id},
			)
		}
		return nil, fmt.Errorf("fetch product parse issue %d: %w", id, err)
	}

	return result, nil
}

func (s *ProductParseIssueService) List(
	ctx context.Context,
	params modelbind.CollectionParams,
) (wmodels.CollectionResponse[*models.ProductParseIssue], error) {
	if err := s.requireSession(); err != nil {
		return wmodels.CollectionResponse[*models.ProductParseIssue]{}, err
	}
	if err := s.requireDB(); err != nil {
		return wmodels.CollectionResponse[*models.ProductParseIssue]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(
		ctx,
		s.DB,
		&models.ProductParseIssue{},
		params,
	)
	if err != nil {
		return wmodels.CollectionResponse[*models.ProductParseIssue]{}, fmt.Errorf(
			"fetch product parse issue collection: %w",
			err,
		)
	}

	return wmodels.CollectionResponse[*models.ProductParseIssue]{
		Rows: rows,
		Agg:  total,
	}, nil
}

func (s *ProductParseIssueService) requireSession() error {
	if s.Session == nil {
		return apperrors.SessionRequired()
	}

	return nil
}

func (s *ProductParseIssueService) requireDB() error {
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}
