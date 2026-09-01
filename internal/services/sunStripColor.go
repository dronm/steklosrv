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

type SunStripColorService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewSunStripColorService(ctx webapp.ServiceContext) any {
	return &SunStripColorService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterSunStripColorService() {
	webapp.MustRegisterService(
		"SunStripColor",
		&SunStripColorService{},
		NewSunStripColorService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *SunStripColorService) Create(
	ctx context.Context,
	input modelbind.ModelInput[*models.SunStripColor],
) (map[string]any, error) {
	if err := s.requireSession(); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if input.Model == nil || input.Model.Code == "" || input.Model.ProductBrandGroupID <= 0 || input.Model.EurocodeGlassTypeCode == "" {
		return nil, webapp.BadRequest(
			"sun-strip color code, product brand group id and Eurocode glass type are required",
			nil,
		)
	}

	result, err := webapp.InsertModelInput(ctx, s.DB, input, nil)
	if err != nil {
		return nil, fmt.Errorf("insert sun-strip color: %w", err)
	}

	return result, nil
}

func (s *SunStripColorService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.SunStripColorKey, *models.SunStripColor],
) (wmodels.RowsAffectedResponse, error) {
	if err := s.requireSession(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if input.Keys == nil || input.Keys.ID <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("sun-strip color id is required", nil)
	}

	rowsAffected, err := webapp.UpdateModelInput(ctx, s.DB, input.Keys, input.Input, nil)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("update sun-strip color %d: %w", input.Keys.ID, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, sunStripColorNotFound(input.Keys.ID)
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *SunStripColorService) Delete(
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
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("sun-strip color id is required", nil)
	}

	rowsAffected, err := webapp.DeleteModel(
		ctx,
		s.DB,
		[]types.DBModel{models.SunStripColorKey{ID: id}},
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete sun-strip color %d: %w", id, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, sunStripColorNotFound(id)
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *SunStripColorService) Detail(
	ctx context.Context,
	id int,
) (*models.SunStripColor, error) {
	if err := s.requireSession(); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, webapp.BadRequest("sun-strip color id is required", nil)
	}

	result, err := webapp.FetchModel(
		ctx,
		s.DB,
		models.SunStripColorKey{ID: id},
		&models.SunStripColor{},
	)
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, sunStripColorNotFound(id)
		}
		return nil, fmt.Errorf("fetch sun-strip color %d: %w", id, err)
	}

	return result, nil
}

func (s *SunStripColorService) List(
	ctx context.Context,
	params modelbind.CollectionParams,
) (wmodels.CollectionResponse[*models.SunStripColor], error) {
	if err := s.requireSession(); err != nil {
		return wmodels.CollectionResponse[*models.SunStripColor]{}, err
	}
	if err := s.requireDB(); err != nil {
		return wmodels.CollectionResponse[*models.SunStripColor]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(ctx, s.DB, &models.SunStripColor{}, params)
	if err != nil {
		return wmodels.CollectionResponse[*models.SunStripColor]{}, fmt.Errorf(
			"fetch sun-strip color collection: %w",
			err,
		)
	}

	return wmodels.CollectionResponse[*models.SunStripColor]{
		Rows: rows,
		Agg:  total,
	}, nil
}

func sunStripColorNotFound(id int) error {
	return webapp.NotFound("sun-strip color not found", map[string]any{"id": id})
}

func (s *SunStripColorService) requireSession() error {
	if s.Session == nil {
		return apperrors.SessionRequired()
	}

	return nil
}

func (s *SunStripColorService) requireDB() error {
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}
