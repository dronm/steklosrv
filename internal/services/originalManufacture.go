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

type OriginalManufactureService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewOriginalManufactureService(ctx webapp.ServiceContext) any {
	return &OriginalManufactureService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterOriginalManufactureService() {
	webapp.MustRegisterService(
		"OriginalManufacture",
		&OriginalManufactureService{},
		NewOriginalManufactureService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *OriginalManufactureService) Create(
	ctx context.Context,
	input modelbind.ModelInput[*models.OriginalManufacture],
) (map[string]any, error) {
	if err := s.requireSession(); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}

	result, err := webapp.InsertModelInput(ctx, s.DB, input, nil)
	if err != nil {
		return nil, fmt.Errorf("insert original manufacture: %w", err)
	}

	return result, nil
}

func (s *OriginalManufactureService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.OriginalManufactureKey, *models.OriginalManufacture],
) (wmodels.RowsAffectedResponse, error) {
	if err := s.requireSession(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if input.Keys == nil || input.Keys.ArticleNum == "" {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest(
			"original manufacture article number is required",
			nil,
		)
	}

	rowsAffected, err := webapp.UpdateModelInput(ctx, s.DB, input.Keys, input.Input, nil)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf(
			"update original manufacture %s: %w",
			input.Keys.ArticleNum,
			err,
		)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound(
			"original manufacture not found",
			map[string]any{"article_num": input.Keys.ArticleNum},
		)
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *OriginalManufactureService) Delete(
	ctx context.Context,
	articleNum string,
) (wmodels.RowsAffectedResponse, error) {
	if err := s.requireSession(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if articleNum == "" {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest(
			"original manufacture article number is required",
			nil,
		)
	}

	rowsAffected, err := webapp.DeleteModel(
		ctx,
		s.DB,
		[]types.DBModel{models.OriginalManufactureKey{ArticleNum: articleNum}},
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf(
			"delete original manufacture %s: %w",
			articleNum,
			err,
		)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound(
			"original manufacture not found",
			map[string]any{"article_num": articleNum},
		)
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *OriginalManufactureService) Detail(
	ctx context.Context,
	articleNum string,
) (*models.OriginalManufacture, error) {
	if err := s.requireSession(); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if articleNum == "" {
		return nil, webapp.BadRequest("original manufacture article number is required", nil)
	}

	result, err := webapp.FetchModel(
		ctx,
		s.DB,
		models.OriginalManufactureKey{ArticleNum: articleNum},
		&models.OriginalManufacture{},
	)
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound(
				"original manufacture not found",
				map[string]any{"article_num": articleNum},
			)
		}
		return nil, fmt.Errorf("fetch original manufacture %s: %w", articleNum, err)
	}

	return result, nil
}

func (s *OriginalManufactureService) List(
	ctx context.Context,
	params modelbind.CollectionParams,
) (wmodels.CollectionResponse[*models.OriginalManufacture], error) {
	if err := s.requireSession(); err != nil {
		return wmodels.CollectionResponse[*models.OriginalManufacture]{}, err
	}
	if err := s.requireDB(); err != nil {
		return wmodels.CollectionResponse[*models.OriginalManufacture]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(
		ctx,
		s.DB,
		&models.OriginalManufacture{},
		params,
	)
	if err != nil {
		return wmodels.CollectionResponse[*models.OriginalManufacture]{}, fmt.Errorf(
			"fetch original manufacture collection: %w",
			err,
		)
	}

	return wmodels.CollectionResponse[*models.OriginalManufacture]{
		Rows: rows,
		Agg:  total,
	}, nil
}

func (s *OriginalManufactureService) requireSession() error {
	if s.Session == nil {
		return apperrors.SessionRequired()
	}

	return nil
}

func (s *OriginalManufactureService) requireDB() error {
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}
