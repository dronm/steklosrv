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

type ProductParseCurrentSummaryService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewProductParseCurrentSummaryService(ctx webapp.ServiceContext) any {
	return &ProductParseCurrentSummaryService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterProductParseCurrentSummaryService() {
	webapp.MustRegisterService(
		"ProductParseCurrentSummary",
		&ProductParseCurrentSummaryService{},
		NewProductParseCurrentSummaryService,
	)
}

func (s *ProductParseCurrentSummaryService) Detail(
	ctx context.Context,
	resultID int,
) (*models.ProductParseCurrentSummary, error) {
	if err := requireParseReadSession(s.Session); err != nil {
		return nil, err
	}
	if err := requireParseReadDB(s.DB); err != nil {
		return nil, err
	}
	if resultID <= 0 {
		return nil, webapp.BadRequest("product parse result id is required", nil)
	}

	result, err := webapp.FetchModel(
		ctx,
		s.DB,
		models.ProductParseCurrentSummaryKey{ProductParseResultID: resultID},
		&models.ProductParseCurrentSummary{},
	)
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound(
				"current product parse summary not found",
				map[string]any{"product_parse_result_id": resultID},
			)
		}
		return nil, fmt.Errorf("fetch current product parse summary %d: %w", resultID, err)
	}

	return result, nil
}

func (s *ProductParseCurrentSummaryService) List(
	ctx context.Context,
	params modelbind.CollectionParams,
) (wmodels.CollectionResponse[*models.ProductParseCurrentSummary], error) {
	if err := requireParseReadSession(s.Session); err != nil {
		return wmodels.CollectionResponse[*models.ProductParseCurrentSummary]{}, err
	}
	if err := requireParseReadDB(s.DB); err != nil {
		return wmodels.CollectionResponse[*models.ProductParseCurrentSummary]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(
		ctx,
		s.DB,
		&models.ProductParseCurrentSummary{},
		params,
	)
	if err != nil {
		return wmodels.CollectionResponse[*models.ProductParseCurrentSummary]{}, fmt.Errorf(
			"fetch current product parse summary collection: %w",
			err,
		)
	}

	return wmodels.CollectionResponse[*models.ProductParseCurrentSummary]{
		Rows: rows,
		Agg:  total,
	}, nil
}

type ProductParseCurrentIssueService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewProductParseCurrentIssueService(ctx webapp.ServiceContext) any {
	return &ProductParseCurrentIssueService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterProductParseCurrentIssueService() {
	webapp.MustRegisterService(
		"ProductParseCurrentIssue",
		&ProductParseCurrentIssueService{},
		NewProductParseCurrentIssueService,
	)
}

func (s *ProductParseCurrentIssueService) Detail(
	ctx context.Context,
	issueID int64,
) (*models.ProductParseCurrentIssue, error) {
	if err := requireParseReadSession(s.Session); err != nil {
		return nil, err
	}
	if err := requireParseReadDB(s.DB); err != nil {
		return nil, err
	}
	if issueID <= 0 {
		return nil, webapp.BadRequest("product parse issue id is required", nil)
	}

	result, err := webapp.FetchModel(
		ctx,
		s.DB,
		models.ProductParseCurrentIssueKey{IssueID: issueID},
		&models.ProductParseCurrentIssue{},
	)
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound(
				"current product parse issue not found",
				map[string]any{"issue_id": issueID},
			)
		}
		return nil, fmt.Errorf("fetch current product parse issue %d: %w", issueID, err)
	}

	return result, nil
}

func (s *ProductParseCurrentIssueService) List(
	ctx context.Context,
	params modelbind.CollectionParams,
) (wmodels.CollectionResponse[*models.ProductParseCurrentIssue], error) {
	if err := requireParseReadSession(s.Session); err != nil {
		return wmodels.CollectionResponse[*models.ProductParseCurrentIssue]{}, err
	}
	if err := requireParseReadDB(s.DB); err != nil {
		return wmodels.CollectionResponse[*models.ProductParseCurrentIssue]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(
		ctx,
		s.DB,
		&models.ProductParseCurrentIssue{},
		params,
	)
	if err != nil {
		return wmodels.CollectionResponse[*models.ProductParseCurrentIssue]{}, fmt.Errorf(
			"fetch current product parse issue collection: %w",
			err,
		)
	}

	return wmodels.CollectionResponse[*models.ProductParseCurrentIssue]{
		Rows: rows,
		Agg:  total,
	}, nil
}

func requireParseReadSession(value session.Session) error {
	if value == nil {
		return apperrors.SessionRequired()
	}

	return nil
}

func requireParseReadDB(value ds.Provider) error {
	if value == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}
