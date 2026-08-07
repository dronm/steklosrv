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

type GlassFeatureParameterValueService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewGlassFeatureParameterValueService(ctx webapp.ServiceContext) any {
	return &GlassFeatureParameterValueService{DB: ctx.DB, Session: ctx.Session, QueryID: ctx.QueryID}
}

func RegisterGlassFeatureParameterValueService() {
	webapp.MustRegisterService(
		"GlassFeatureParameterValue",
		&GlassFeatureParameterValueService{},
		NewGlassFeatureParameterValueService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *GlassFeatureParameterValueService) Create(
	ctx context.Context,
	input modelbind.ModelInput[*models.GlassFeatureParameterValue],
) (map[string]any, error) {
	if err := requireCatalogueService(s.Session, s.DB); err != nil {
		return nil, err
	}
	if input.Model == nil || input.Model.SortOrder <= 0 {
		return nil, webapp.BadRequest("positive sort_order is required", nil)
	}
	result, err := webapp.InsertModelInput(ctx, s.DB, input, nil)
	if err != nil {
		return nil, fmt.Errorf("insert glass feature parameter value: %w", err)
	}
	return result, nil
}

func (s *GlassFeatureParameterValueService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.GlassFeatureParameterValueKey, *models.GlassFeatureParameterValue],
) (wmodels.RowsAffectedResponse, error) {
	if err := requireCatalogueService(s.Session, s.DB); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if input.Keys == nil || input.Keys.ID <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("feature parameter value id is required", nil)
	}
	if input.Input.Model == nil {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("feature parameter value input is required", nil)
	}
	if input.Input.IsPresent("parameter_code") {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("parameter_code is immutable", nil)
	}
	if input.Input.IsPresent("code") {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("code is immutable", nil)
	}
	if input.Input.IsPresent("sort_order") && input.Input.Model.SortOrder <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("sort_order must be positive", nil)
	}
	rowsAffected, err := webapp.UpdateModelInput(ctx, s.DB, input.Keys, input.Input, nil)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("update glass feature parameter value %d: %w", input.Keys.ID, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("glass feature parameter value not found", map[string]any{"id": input.Keys.ID})
	}
	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *GlassFeatureParameterValueService) Delete(
	ctx context.Context,
	id int,
) (wmodels.RowsAffectedResponse, error) {
	if err := requireCatalogueService(s.Session, s.DB); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	rowsAffected, err := webapp.DeleteModel(ctx, s.DB, []types.DBModel{models.GlassFeatureParameterValueKey{ID: id}}, nil)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete glass feature parameter value %d: %w", id, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("glass feature parameter value not found", map[string]any{"id": id})
	}
	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *GlassFeatureParameterValueService) Detail(
	ctx context.Context,
	id int,
) (*models.GlassFeatureParameterValue, error) {
	if err := requireCatalogueService(s.Session, s.DB); err != nil {
		return nil, err
	}
	result, err := webapp.FetchModel(ctx, s.DB, models.GlassFeatureParameterValueKey{ID: id}, &models.GlassFeatureParameterValue{})
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("glass feature parameter value not found", map[string]any{"id": id})
		}
		return nil, fmt.Errorf("fetch glass feature parameter value %d: %w", id, err)
	}
	return result, nil
}

func (s *GlassFeatureParameterValueService) List(
	ctx context.Context,
	params modelbind.CollectionParams,
) (wmodels.CollectionResponse[*models.GlassFeatureParameterValueList], error) {
	if err := requireCatalogueService(s.Session, s.DB); err != nil {
		return wmodels.CollectionResponse[*models.GlassFeatureParameterValueList]{}, err
	}
	rows, total, err := webapp.FetchCollectionModel(ctx, s.DB, &models.GlassFeatureParameterValueList{}, params)
	if err != nil {
		return wmodels.CollectionResponse[*models.GlassFeatureParameterValueList]{}, fmt.Errorf("fetch glass feature parameter value collection: %w", err)
	}
	return wmodels.CollectionResponse[*models.GlassFeatureParameterValueList]{Rows: rows, Agg: total}, nil
}
