package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/dronm/ds/v4"
	"github.com/dronm/modelbind"
	"github.com/dronm/modelbind/types"
	"github.com/dronm/session"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
	wmodels "github.com/dronm/webapp/models"
)

type GlassFeatureParameterFeatureService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewGlassFeatureParameterFeatureService(ctx webapp.ServiceContext) any {
	return &GlassFeatureParameterFeatureService{DB: ctx.DB, Session: ctx.Session, QueryID: ctx.QueryID}
}

func RegisterGlassFeatureParameterFeatureService() {
	webapp.MustRegisterService(
		"GlassFeatureParameterFeature",
		&GlassFeatureParameterFeatureService{},
		NewGlassFeatureParameterFeatureService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *GlassFeatureParameterFeatureService) Create(
	ctx context.Context,
	input modelbind.ModelInput[*models.GlassFeatureParameterFeature],
) (map[string]any, error) {
	if err := requireCatalogueService(s.Session, s.DB); err != nil {
		return nil, err
	}
	result, err := webapp.InsertModelInput(ctx, s.DB, input, nil)
	if err != nil {
		return nil, fmt.Errorf("insert glass feature parameter mapping: %w", err)
	}
	return result, nil
}

func (s *GlassFeatureParameterFeatureService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.GlassFeatureParameterFeatureKey, *models.GlassFeatureParameterFeature],
) (wmodels.RowsAffectedResponse, error) {
	if err := requireCatalogueService(s.Session, s.DB); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if input.Keys == nil || input.Keys.ID <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("feature parameter mapping id is required", nil)
	}
	rowsAffected, err := webapp.UpdateModelInput(ctx, s.DB, input.Keys, input.Input, nil)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("update glass feature parameter mapping %d: %w", input.Keys.ID, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("glass feature parameter mapping not found", map[string]any{"id": input.Keys.ID})
	}
	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *GlassFeatureParameterFeatureService) Delete(
	ctx context.Context,
	id int,
) (wmodels.RowsAffectedResponse, error) {
	if err := requireCatalogueService(s.Session, s.DB); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	rowsAffected, err := webapp.DeleteModel(ctx, s.DB, []types.DBModel{models.GlassFeatureParameterFeatureKey{ID: id}}, nil)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete glass feature parameter mapping %d: %w", id, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("glass feature parameter mapping not found", map[string]any{"id": id})
	}
	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *GlassFeatureParameterFeatureService) Detail(
	ctx context.Context,
	id int,
) (*models.GlassFeatureParameterFeature, error) {
	if err := requireCatalogueService(s.Session, s.DB); err != nil {
		return nil, err
	}
	result, err := webapp.FetchModel(ctx, s.DB, models.GlassFeatureParameterFeatureKey{ID: id}, &models.GlassFeatureParameterFeature{})
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("glass feature parameter mapping not found", map[string]any{"id": id})
		}
		return nil, fmt.Errorf("fetch glass feature parameter mapping %d: %w", id, err)
	}
	return result, nil
}

func (s *GlassFeatureParameterFeatureService) List(
	ctx context.Context,
	params modelbind.CollectionParams,
) (wmodels.CollectionResponse[*models.GlassFeatureParameterFeatureList], error) {
	if err := requireCatalogueService(s.Session, s.DB); err != nil {
		return wmodels.CollectionResponse[*models.GlassFeatureParameterFeatureList]{}, err
	}
	rows, total, err := webapp.FetchCollectionModel(ctx, s.DB, &models.GlassFeatureParameterFeatureList{}, params)
	if err != nil {
		return wmodels.CollectionResponse[*models.GlassFeatureParameterFeatureList]{}, fmt.Errorf("fetch glass feature parameter mapping collection: %w", err)
	}
	return wmodels.CollectionResponse[*models.GlassFeatureParameterFeatureList]{Rows: rows, Agg: total}, nil
}
