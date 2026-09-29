package services

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/dronm/ds/v4"
	"github.com/dronm/modelbind"
	"github.com/dronm/modelbind/types"
	"github.com/dronm/session"
	"github.com/dronm/steklomarket/internal/apperrors"
	"github.com/dronm/steklomarket/internal/config"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
	wmodels "github.com/dronm/webapp/models"
)

// MediaBankEntryService manages names and stable codes for reusable images.
// Media assets continue to own the actual files and previews.
type MediaBankEntryService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
	Config  config.ProductImagesConfig
}

func NewMediaBankEntryService(cfg config.ProductImagesConfig) func(ctx webapp.ServiceContext) any {
	return func(ctx webapp.ServiceContext) any {
		return &MediaBankEntryService{
			DB:      ctx.DB,
			Session: ctx.Session,
			QueryID: ctx.QueryID,
			Config:  cfg,
		}
	}
}

func RegisterMediaBankEntryService(cfg config.ProductImagesConfig) {
	webapp.MustRegisterService(
		"MediaBankEntry",
		&MediaBankEntryService{},
		NewMediaBankEntryService(cfg),
		webapp.WithCRUDNotifications(),
	)
}

func (s *MediaBankEntryService) Create(
	ctx context.Context,
	input modelbind.ModelInput[*models.MediaBankEntryCreate],
) (map[string]any, error) {
	if err := s.requireReady(); err != nil {
		return nil, err
	}
	if input.Model == nil {
		return nil, webapp.BadRequest("media bank entry input is required", nil)
	}
	if err := validateMediaBankEntry(input.Model); err != nil {
		return nil, err
	}
	if err := s.checkMediaAsset(ctx, input.Model.MediaAssetID); err != nil {
		return nil, err
	}

	result, err := webapp.InsertModelInput(ctx, s.DB, input, nil)
	if err != nil {
		return nil, fmt.Errorf("insert media bank entry: %w", err)
	}
	if result == nil {
		result = make(map[string]any)
	}
	result["code"] = input.Model.Code
	return result, nil
}

func (s *MediaBankEntryService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.MediaBankEntryKey, *models.MediaBankEntryPatch],
) (wmodels.RowsAffectedResponse, error) {
	if err := s.requireReady(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if input.Keys == nil {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("media bank entry code is required", nil)
	}
	input.Keys.Code = strings.TrimSpace(input.Keys.Code)
	if err := validateMediaBankCode(input.Keys.Code, "code"); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if input.Input.Model == nil {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("media bank entry input is required", nil)
	}
	if input.Input.IsPresent("code") || input.Input.Model.Code != nil {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("code cannot be changed", nil)
	}
	if err := validateMediaBankEntryPatch(&input.Input); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if input.Input.IsPresent("media_asset_id") {
		if err := s.checkMediaAsset(ctx, input.Input.Model.MediaAssetID); err != nil {
			return wmodels.RowsAffectedResponse{}, err
		}
	}
	rowsAffected, err := webapp.UpdateModelInput(ctx, s.DB, input.Keys, input.Input, nil)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("update media bank entry %s: %w", input.Keys.Code, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, mediaBankEntryNotFound(input.Keys.Code)
	}
	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *MediaBankEntryService) Delete(
	ctx context.Context,
	code string,
) (wmodels.RowsAffectedResponse, error) {
	if err := s.requireReady(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	code = strings.TrimSpace(code)
	if err := validateMediaBankCode(code, "code"); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}

	rowsAffected, err := webapp.DeleteModel(ctx, s.DB, []types.DBModel{
		models.MediaBankEntryKey{Code: code},
	}, nil)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete media bank entry %s: %w", code, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, mediaBankEntryNotFound(code)
	}
	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

// Detail is the administrative lookup; inactive entries remain visible here.
func (s *MediaBankEntryService) Detail(ctx context.Context, code string) (*models.MediaBankEntryResponse, error) {
	if err := s.requireReady(); err != nil {
		return nil, err
	}
	code = strings.TrimSpace(code)
	if err := validateMediaBankCode(code, "code"); err != nil {
		return nil, err
	}

	entry, err := webapp.FetchModel(
		ctx,
		s.DB,
		models.MediaBankEntryListKey{Code: code},
		&models.MediaBankEntryList{},
	)
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, mediaBankEntryNotFound(code)
		}
		return nil, fmt.Errorf("fetch media bank entry %s: %w", code, err)
	}
	return s.toResponse(entry), nil
}

// Resolve returns the file selected by a stable code for card generation.
// An inactive catalog entry or inactive media asset cannot be used in a card.
func (s *MediaBankEntryService) Resolve(ctx context.Context, code string) (*models.MediaBankEntryResponse, error) {
	entry, err := s.Detail(ctx, code)
	if err != nil {
		return nil, err
	}
	if !entry.IsActive || !entry.MediaAssetIsActive {
		return nil, webapp.NotFound("active media bank entry not found", map[string]any{"code": code})
	}
	return entry, nil
}

func (s *MediaBankEntryService) List(
	ctx context.Context,
	params modelbind.CollectionParams,
) (wmodels.CollectionResponse[*models.MediaBankEntryResponse], error) {
	if err := s.requireReady(); err != nil {
		return wmodels.CollectionResponse[*models.MediaBankEntryResponse]{}, err
	}

	entries, total, err := webapp.FetchCollectionModel(ctx, s.DB, &models.MediaBankEntryList{}, params)
	if err != nil {
		return wmodels.CollectionResponse[*models.MediaBankEntryResponse]{}, fmt.Errorf("fetch media bank entries: %w", err)
	}
	rows := make([]*models.MediaBankEntryResponse, 0, len(entries))
	for _, entry := range entries {
		rows = append(rows, s.toResponse(entry))
	}
	return wmodels.CollectionResponse[*models.MediaBankEntryResponse]{Rows: rows, Agg: total}, nil
}

// Categories suggests previously used codes, including codes from inactive entries.
// New categories can still be entered directly when creating or editing an entry.
func (s *MediaBankEntryService) Categories(ctx context.Context, prefix string) ([]string, error) {
	if err := s.requireReady(); err != nil {
		return nil, err
	}

	conn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, fmt.Errorf("get database connection for media bank categories: %w", err)
	}
	defer s.DB.Release(conn, connID)

	rows, err := conn.Conn().Query(ctx, `
		SELECT DISTINCT category_code
		FROM public.media_bank_entries
		WHERE starts_with(category_code, lower($1::text))
		ORDER BY category_code
		LIMIT 30
	`, strings.TrimSpace(prefix))
	if err != nil {
		return nil, fmt.Errorf("fetch media bank categories: %w", err)
	}
	defer rows.Close()

	categories := make([]string, 0)
	for rows.Next() {
		var category string
		if err := rows.Scan(&category); err != nil {
			return nil, fmt.Errorf("scan media bank category: %w", err)
		}
		categories = append(categories, category)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate media bank categories: %w", err)
	}
	return categories, nil
}

func (s *MediaBankEntryService) checkMediaAsset(ctx context.Context, id string) error {
	conn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return fmt.Errorf("get database connection: %w", err)
	}
	defer s.DB.Release(conn, connID)

	var exists bool
	if err := conn.Conn().QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM public.media_assets WHERE id = $1)
	`, id).Scan(&exists); err != nil {
		return fmt.Errorf("check media asset %s: %w", id, err)
	}
	if !exists {
		return webapp.BadRequest("media_asset_id does not reference an existing media asset", map[string]any{"media_asset_id": id})
	}
	return nil
}

func (s *MediaBankEntryService) toResponse(entry *models.MediaBankEntryList) *models.MediaBankEntryResponse {
	result := &models.MediaBankEntryResponse{
		Code:               entry.Code,
		Name:               entry.Name,
		Description:        entry.Description,
		CategoryCode:       entry.CategoryCode,
		MediaAssetID:       entry.MediaAssetID,
		SubjectYear:        entry.SubjectYear,
		LayoutOrientation:  entry.LayoutOrientation,
		FormatLabel:        entry.FormatLabel,
		IsActive:           entry.IsActive,
		CreatedAt:          entry.CreatedAt,
		UpdatedAt:          entry.UpdatedAt,
		MediaAssetName:     entry.MediaAssetName,
		OriginalName:       entry.OriginalName,
		StoredURL:          s.publicURL(entry.StoredPath),
		ContentType:        entry.ContentType,
		Width:              entry.Width,
		Height:             entry.Height,
		MediaAssetIsActive: entry.MediaAssetIsActive,
	}
	if entry.PreviewPath != nil {
		result.PreviewURL = s.publicURL(*entry.PreviewPath)
	}
	return result
}

func (s *MediaBankEntryService) publicURL(relativePath string) string {
	if relativePath == "" || s.Config.PublicURLPrefix == "" {
		return ""
	}
	return strings.TrimRight(s.Config.PublicURLPrefix, "/") + "/" + strings.TrimLeft(relativePath, "/")
}

func validateMediaBankEntry(entry *models.MediaBankEntryCreate) error {
	if err := validateMediaBankCode(entry.Code, "code"); err != nil {
		return err
	}
	entry.Code = strings.TrimSpace(entry.Code)
	entry.Name = strings.TrimSpace(entry.Name)
	if entry.Name == "" {
		return webapp.BadRequest("name is required", nil)
	}
	entry.Description = strings.TrimSpace(entry.Description)
	if err := validateMediaBankCode(entry.CategoryCode, "category_code"); err != nil {
		return err
	}
	entry.CategoryCode = strings.TrimSpace(entry.CategoryCode)
	entry.MediaAssetID = strings.TrimSpace(entry.MediaAssetID)
	if entry.MediaAssetID == "" {
		return webapp.BadRequest("media_asset_id is required", nil)
	}
	if err := validateMediaBankYear(entry.SubjectYear); err != nil {
		return err
	}
	if err := validateMediaBankOrientation(&entry.LayoutOrientation); err != nil {
		return err
	}
	entry.FormatLabel = strings.TrimSpace(entry.FormatLabel)
	return nil
}

func validateMediaBankEntryPatch(input *modelbind.ModelInput[*models.MediaBankEntryPatch]) error {
	entry := input.Model
	if input.IsPresent("name") {
		entry.Name = strings.TrimSpace(entry.Name)
		if entry.Name == "" {
			return webapp.BadRequest("name is required", nil)
		}
	}
	if input.IsPresent("description") {
		entry.Description = strings.TrimSpace(entry.Description)
	}
	if input.IsPresent("category_code") {
		if err := validateMediaBankCode(entry.CategoryCode, "category_code"); err != nil {
			return err
		}
		entry.CategoryCode = strings.TrimSpace(entry.CategoryCode)
	}
	if input.IsPresent("media_asset_id") {
		entry.MediaAssetID = strings.TrimSpace(entry.MediaAssetID)
		if entry.MediaAssetID == "" {
			return webapp.BadRequest("media_asset_id is required", nil)
		}
	}
	if input.IsPresent("subject_year") {
		if err := validateMediaBankYear(entry.SubjectYear); err != nil {
			return err
		}
	}
	if input.IsPresent("layout_orientation") {
		if err := validateMediaBankOrientation(&entry.LayoutOrientation); err != nil {
			return err
		}
	}
	if input.IsPresent("format_label") {
		entry.FormatLabel = strings.TrimSpace(entry.FormatLabel)
	}
	return nil
}

func validateMediaBankCode(code string, field string) error {
	code = strings.TrimSpace(code)
	if code == "" {
		return webapp.BadRequest(field+" is required", nil)
	}
	if !cardConfigurationCodePattern.MatchString(code) {
		return webapp.BadRequest(
			field+" must start with a lowercase letter and contain only lowercase letters, digits and underscores",
			nil,
		)
	}
	return nil
}

func validateMediaBankYear(year *int) error {
	if year != nil && (*year < 1 || *year > 9999) {
		return webapp.BadRequest("subject_year must be between 1 and 9999", nil)
	}
	return nil
}

func validateMediaBankOrientation(orientation **string) error {
	if *orientation == nil {
		return nil
	}
	value := strings.TrimSpace(**orientation)
	if value == "" {
		*orientation = nil
		return nil
	}
	if value != "landscape" && value != "portrait" && value != "square" {
		return webapp.BadRequest("layout_orientation must be landscape, portrait or square", nil)
	}
	*orientation = &value
	return nil
}

func mediaBankEntryNotFound(code string) error {
	return webapp.NotFound("media bank entry not found", map[string]any{"code": code})
}

func (s *MediaBankEntryService) requireReady() error {
	if s.Session == nil {
		return apperrors.SessionRequired()
	}
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}
	return nil
}
