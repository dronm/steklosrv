package services

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/dronm/ds/v4"
	"github.com/dronm/modelbind"
	"github.com/dronm/modelbind/types"

	"github.com/dronm/steklomarket/internal/apperrors"
	"github.com/dronm/steklomarket/internal/config"
	"github.com/dronm/steklomarket/internal/models"

	"github.com/dronm/session"
	"github.com/dronm/webapp"
	wmodels "github.com/dronm/webapp/models"
)

type MediaSetItemService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
	Config  config.ProductImagesConfig
}

func NewMediaSetItemService(cfg config.ProductImagesConfig) func(ctx webapp.ServiceContext) any {
	return func(ctx webapp.ServiceContext) any {
		return &MediaSetItemService{
			DB:      ctx.DB,
			Session: ctx.Session,
			QueryID: ctx.QueryID,
			Config:  cfg,
		}
	}
}

func RegisterMediaSetItemService(cfg config.ProductImagesConfig) {
	webapp.MustRegisterService(
		"MediaSetItem",
		&MediaSetItemService{},
		NewMediaSetItemService(cfg),
		webapp.WithCRUDNotifications(),
	)
}

func (s *MediaSetItemService) Create(
	ctx context.Context,
	input modelbind.ModelInput[*models.MediaSetItem],
) (map[string]any, error) {
	if err := s.requireReady(); err != nil {
		return nil, err
	}
	if input.Model == nil {
		return nil, webapp.BadRequest("media set item input is required", nil)
	}
	if err := validateMediaSetItem(input.Model.MediaSetID, input.Model.MediaAssetID, input.Model.SortOrder); err != nil {
		return nil, err
	}

	result, err := webapp.InsertModelInput(ctx, s.DB, input, nil)
	if err != nil {
		return nil, fmt.Errorf("insert media set item: %w", err)
	}

	return result, nil
}

func (s *MediaSetItemService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.MediaSetItemKey, *models.MediaSetItem],
) (wmodels.RowsAffectedResponse, error) {
	if err := s.requireReady(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if input.Keys == nil {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("media set item key is required", nil)
	}
	if err := validateMediaSetItemKey(*input.Keys); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if input.Input.Model != nil && input.Input.Model.SortOrder < 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("sort_order should not be negative", nil)
	}

	rowsAffected, err := webapp.UpdateModelInput(ctx, s.DB, input.Keys, input.Input, nil)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf(
			"update media set item %d/%s: %w",
			input.Keys.MediaSetID,
			input.Keys.MediaAssetID,
			err,
		)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, mediaSetItemNotFound(*input.Keys)
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *MediaSetItemService) Delete(
	ctx context.Context,
	key models.MediaSetItemKey,
) (wmodels.RowsAffectedResponse, error) {
	if err := s.requireReady(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if err := validateMediaSetItemKey(key); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}

	rowsAffected, err := webapp.DeleteModel(
		ctx,
		s.DB,
		[]types.DBModel{key},
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf(
			"delete media set item %d/%s: %w",
			key.MediaSetID,
			key.MediaAssetID,
			err,
		)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, mediaSetItemNotFound(key)
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *MediaSetItemService) Detail(
	ctx context.Context,
	key models.MediaSetItemKey,
) (*models.MediaSetItemResponse, error) {
	if err := s.requireReady(); err != nil {
		return nil, err
	}
	if err := validateMediaSetItemKey(key); err != nil {
		return nil, err
	}

	result, err := webapp.FetchModel(
		ctx,
		s.DB,
		models.MediaSetItemListKey{
			MediaSetID:   key.MediaSetID,
			MediaAssetID: key.MediaAssetID,
		},
		&models.MediaSetItemList{},
	)
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, mediaSetItemNotFound(key)
		}
		return nil, fmt.Errorf(
			"fetch media set item %d/%s: %w",
			key.MediaSetID,
			key.MediaAssetID,
			err,
		)
	}

	return s.toResponse(result), nil
}

func (s *MediaSetItemService) List(
	ctx context.Context,
	params modelbind.CollectionParams,
) (wmodels.CollectionResponse[*models.MediaSetItemResponse], error) {
	if err := s.requireReady(); err != nil {
		return wmodels.CollectionResponse[*models.MediaSetItemResponse]{}, err
	}

	records, total, err := webapp.FetchCollectionModel(
		ctx,
		s.DB,
		&models.MediaSetItemList{},
		params,
	)
	if err != nil {
		return wmodels.CollectionResponse[*models.MediaSetItemResponse]{}, fmt.Errorf(
			"fetch media set item collection: %w",
			err,
		)
	}

	rows := make([]*models.MediaSetItemResponse, 0, len(records))
	for _, record := range records {
		rows = append(rows, s.toResponse(record))
	}

	return wmodels.CollectionResponse[*models.MediaSetItemResponse]{
		Rows: rows,
		Agg:  total,
	}, nil
}

func (s *MediaSetItemService) toResponse(
	item *models.MediaSetItemList,
) *models.MediaSetItemResponse {
	response := &models.MediaSetItemResponse{
		MediaSetID:         item.MediaSetID,
		MediaAssetID:       item.MediaAssetID,
		SortOrder:          item.SortOrder,
		MediaAssetName:     item.MediaAssetName,
		OriginalName:       item.OriginalName,
		StoredURL:          s.publicURL(item.StoredPath),
		ContentType:        item.ContentType,
		Width:              item.Width,
		Height:             item.Height,
		MediaAssetIsActive: item.MediaAssetIsActive,
	}
	if item.PreviewPath != nil {
		response.PreviewURL = s.publicURL(*item.PreviewPath)
	}

	return response
}

func (s *MediaSetItemService) publicURL(relativePath string) string {
	if relativePath == "" || s.Config.PublicURLPrefix == "" {
		return ""
	}

	return strings.TrimRight(s.Config.PublicURLPrefix, "/") + "/" + strings.TrimLeft(relativePath, "/")
}

func validateMediaSetItem(mediaSetID int, mediaAssetID string, sortOrder int) error {
	if err := validateMediaSetItemKey(models.MediaSetItemKey{
		MediaSetID:   mediaSetID,
		MediaAssetID: mediaAssetID,
	}); err != nil {
		return err
	}
	if sortOrder < 0 {
		return webapp.BadRequest("sort_order should not be negative", nil)
	}

	return nil
}

func validateMediaSetItemKey(key models.MediaSetItemKey) error {
	if key.MediaSetID <= 0 {
		return webapp.BadRequest("media set id is required", nil)
	}
	if strings.TrimSpace(key.MediaAssetID) == "" {
		return webapp.BadRequest("media asset id is required", nil)
	}

	return nil
}

func mediaSetItemNotFound(key models.MediaSetItemKey) error {
	return webapp.NotFound("media set item not found", map[string]any{
		"media_set_id":   key.MediaSetID,
		"media_asset_id": key.MediaAssetID,
	})
}

func (s *MediaSetItemService) requireReady() error {
	if s.Session == nil {
		return apperrors.SessionRequired()
	}
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}
