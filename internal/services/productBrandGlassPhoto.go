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
	"github.com/jackc/pgx/v5/pgconn"
)

type ProductBrandGlassPhotoService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
	Config  config.ProductImagesConfig
}

func NewProductBrandGlassPhotoService(cfg config.ProductImagesConfig) func(ctx webapp.ServiceContext) any {
	return func(ctx webapp.ServiceContext) any {
		return &ProductBrandGlassPhotoService{
			DB: ctx.DB, Session: ctx.Session, QueryID: ctx.QueryID, Config: cfg,
		}
	}
}

func RegisterProductBrandGlassPhotoService(cfg config.ProductImagesConfig) {
	webapp.MustRegisterService(
		"ProductBrandGlassPhoto",
		&ProductBrandGlassPhotoService{},
		NewProductBrandGlassPhotoService(cfg),
		webapp.WithCRUDNotifications(),
	)
}

func (s *ProductBrandGlassPhotoService) Create(
	ctx context.Context,
	input modelbind.ModelInput[*models.ProductBrandGlassPhoto],
) (map[string]any, error) {
	if err := s.requireReady(); err != nil {
		return nil, err
	}
	if input.Model == nil {
		return nil, webapp.BadRequest("Данные фото бренда обязательны", nil)
	}
	if err := validateProductBrandGlassPhoto(input.Model); err != nil {
		return nil, err
	}
	if err := s.checkReferences(ctx, input.Model.ProductBrandID, input.Model.MediaAssetID); err != nil {
		return nil, err
	}
	result, err := webapp.InsertModelInput(ctx, s.DB, input, nil)
	if err != nil {
		return nil, productBrandGlassPhotoWriteError("insert", err)
	}
	return result, nil
}

func (s *ProductBrandGlassPhotoService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.ProductBrandGlassPhotoKey, *models.ProductBrandGlassPhoto],
) (wmodels.RowsAffectedResponse, error) {
	if err := s.requireReady(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if input.Keys == nil || input.Keys.ID <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("Идентификатор фото бренда обязателен", nil)
	}
	if input.Input.Model == nil {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("Данные фото бренда обязательны", nil)
	}
	for _, field := range []string{"id", "created_at", "updated_at"} {
		if input.Input.IsPresent(field) {
			return wmodels.RowsAffectedResponse{}, webapp.BadRequest("Служебное поле нельзя изменять", map[string]any{"field": field})
		}
	}
	model := input.Input.Model
	if input.Input.IsPresent("product_brand_id") && model.ProductBrandID <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("Бренд обязателен", nil)
	}
	if input.Input.IsPresent("photo_color") && !model.PhotoColor.IsValid() {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("Недопустимый цвет фото", nil)
	}
	if input.Input.IsPresent("media_asset_id") {
		normalizeProductBrandGlassPhotoAsset(&model.MediaAssetID)
	}
	brandID := 0
	if input.Input.IsPresent("product_brand_id") {
		brandID = model.ProductBrandID
	}
	var assetID *string
	if input.Input.IsPresent("media_asset_id") {
		assetID = model.MediaAssetID
	}
	if err := s.checkReferences(ctx, brandID, assetID); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	rowsAffected, err := webapp.UpdateModelInput(ctx, s.DB, input.Keys, input.Input, nil)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, productBrandGlassPhotoWriteError("update", err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, productBrandGlassPhotoNotFound(input.Keys.ID)
	}
	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *ProductBrandGlassPhotoService) Delete(ctx context.Context, id int) (wmodels.RowsAffectedResponse, error) {
	if err := s.requireReady(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if id <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("Идентификатор фото бренда обязателен", nil)
	}
	rowsAffected, err := webapp.DeleteModel(ctx, s.DB, []types.DBModel{models.ProductBrandGlassPhotoKey{ID: id}}, nil)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete product brand glass photo %d: %w", id, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, productBrandGlassPhotoNotFound(id)
	}
	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *ProductBrandGlassPhotoService) Detail(ctx context.Context, id int) (*models.ProductBrandGlassPhotoResponse, error) {
	if err := s.requireReady(); err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, webapp.BadRequest("Идентификатор фото бренда обязателен", nil)
	}
	entry, err := webapp.FetchModel(ctx, s.DB, models.ProductBrandGlassPhotoListKey{ID: id}, &models.ProductBrandGlassPhotoList{})
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, productBrandGlassPhotoNotFound(id)
		}
		return nil, fmt.Errorf("fetch product brand glass photo %d: %w", id, err)
	}
	return s.toResponse(entry), nil
}

func (s *ProductBrandGlassPhotoService) List(
	ctx context.Context,
	params modelbind.CollectionParams,
) (wmodels.CollectionResponse[*models.ProductBrandGlassPhotoResponse], error) {
	if err := s.requireReady(); err != nil {
		return wmodels.CollectionResponse[*models.ProductBrandGlassPhotoResponse]{}, err
	}
	entries, total, err := webapp.FetchCollectionModel(ctx, s.DB, &models.ProductBrandGlassPhotoList{}, params)
	if err != nil {
		return wmodels.CollectionResponse[*models.ProductBrandGlassPhotoResponse]{}, fmt.Errorf("fetch product brand glass photos: %w", err)
	}
	rows := make([]*models.ProductBrandGlassPhotoResponse, 0, len(entries))
	for _, entry := range entries {
		rows = append(rows, s.toResponse(entry))
	}
	return wmodels.CollectionResponse[*models.ProductBrandGlassPhotoResponse]{Rows: rows, Agg: total}, nil
}

// Existing references may be inactive; administrative editing must still work.
func (s *ProductBrandGlassPhotoService) checkReferences(ctx context.Context, brandID int, assetID *string) error {
	if brandID == 0 && assetID == nil {
		return nil
	}
	conn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return fmt.Errorf("get database connection: %w", err)
	}
	defer s.DB.Release(conn, connID)
	if brandID != 0 {
		var exists bool
		if err := conn.Conn().QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM public.product_brands WHERE id = $1)`, brandID).Scan(&exists); err != nil {
			return fmt.Errorf("check product brand %d: %w", brandID, err)
		}
		if !exists {
			return webapp.BadRequest("Выбранный бренд не существует", map[string]any{"product_brand_id": brandID})
		}
	}
	if assetID != nil {
		var contentType string
		err := conn.Conn().QueryRow(ctx, `SELECT content_type FROM public.media_assets WHERE id = $1`, *assetID).Scan(&contentType)
		if errors.Is(err, ds.ErrNoRows) {
			return webapp.BadRequest("Выбранный медиафайл не существует", map[string]any{"media_asset_id": *assetID})
		}
		if err != nil {
			return fmt.Errorf("check media asset %s: %w", *assetID, err)
		}
		if !strings.HasPrefix(contentType, "image/") {
			return webapp.BadRequest("Для фото бренда необходимо выбрать изображение", nil)
		}
	}
	return nil
}

func (s *ProductBrandGlassPhotoService) toResponse(entry *models.ProductBrandGlassPhotoList) *models.ProductBrandGlassPhotoResponse {
	result := &models.ProductBrandGlassPhotoResponse{
		ID: entry.ID, ProductBrandID: entry.ProductBrandID,
		ProductBrandName: entry.ProductBrandName, ProductBrandCode: entry.ProductBrandCode, ProductBrandsRef: entry.ProductBrandsRef,
		PhotoColor: entry.PhotoColor, IsAcoustic: entry.IsAcoustic, HasHUD: entry.HasHUD,
		HasFullHeatWire: entry.HasFullHeatWire, BSZManufactured: entry.BSZManufactured,
		MediaAssetID: entry.MediaAssetID, IsActive: entry.IsActive, CreatedAt: entry.CreatedAt, UpdatedAt: entry.UpdatedAt,
		MediaAssetName: entry.MediaAssetName, OriginalName: entry.OriginalName, ContentType: entry.ContentType,
		Width: entry.Width, Height: entry.Height, MediaAssetIsActive: entry.MediaAssetIsActive,
		StoredURL: s.publicURL(entry.StoredPath),
	}
	if entry.PreviewPath != nil {
		result.PreviewURL = s.publicURL(*entry.PreviewPath)
	}
	return result
}

func (s *ProductBrandGlassPhotoService) publicURL(relativePath string) string {
	if relativePath == "" || s.Config.PublicURLPrefix == "" {
		return ""
	}
	return strings.TrimRight(s.Config.PublicURLPrefix, "/") + "/" + strings.TrimLeft(relativePath, "/")
}

func validateProductBrandGlassPhoto(photo *models.ProductBrandGlassPhoto) error {
	if photo.ProductBrandID <= 0 {
		return webapp.BadRequest("Бренд обязателен", nil)
	}
	if !photo.PhotoColor.IsValid() {
		return webapp.BadRequest("Недопустимый цвет фото", nil)
	}
	normalizeProductBrandGlassPhotoAsset(&photo.MediaAssetID)
	return nil
}

func normalizeProductBrandGlassPhotoAsset(assetID **string) {
	if *assetID == nil {
		return
	}
	value := strings.TrimSpace(**assetID)
	if value == "" {
		*assetID = nil
	} else {
		*assetID = &value
	}
}

func productBrandGlassPhotoWriteError(action string, err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return webapp.Conflict(
			"Фото с таким брендом, цветом и набором опций уже существует",
			map[string]any{"code": "product_brand_glass_photo_duplicate"},
		)
	}
	return fmt.Errorf("%s product brand glass photo: %w", action, err)
}

func productBrandGlassPhotoNotFound(id int) error {
	return webapp.NotFound("Фото бренда не найдено", map[string]any{"id": id})
}

func (s *ProductBrandGlassPhotoService) requireReady() error {
	if s.Session == nil {
		return apperrors.SessionRequired()
	}
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}
	return nil
}
