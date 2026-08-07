package services

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/dronm/ds/v4"
	"github.com/jackc/pgx/v5"

	"github.com/dronm/steklomarket/internal/apperrors"
	"github.com/dronm/steklomarket/internal/config"
	"github.com/dronm/steklomarket/internal/models"

	"github.com/dronm/session"
	"github.com/dronm/webapp"
	wmodels "github.com/dronm/webapp/models"
)

type ProductImageUploadFileInput struct {
	ProductID   int
	Name        string
	ContentType string
	SizeBytes   int64
	Reader      io.Reader
	Metadata    map[string]any
}

type ProductImageService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
	Config  config.ProductImagesConfig
}

func NewProductImageService(cfg config.ProductImagesConfig) func(ctx webapp.ServiceContext) any {
	return func(ctx webapp.ServiceContext) any {
		return &ProductImageService{
			DB:      ctx.DB,
			Session: ctx.Session,
			QueryID: ctx.QueryID,
			Config:  cfg,
		}
	}
}

func RegisterProductImageService(cfg config.ProductImagesConfig) {
	webapp.MustRegisterService(
		"ProductImage",
		&ProductImageService{},
		NewProductImageService(cfg),
		webapp.WithCRUDNotifications(),
	)
}

func (s *ProductImageService) List(ctx context.Context, productID int) ([]models.ProductImage, error) {
	if err := s.requireSession(); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if productID <= 0 {
		return nil, webapp.BadRequest("product id is required", nil)
	}

	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, fmt.Errorf("GetPrimary(): %w", err)
	}
	defer s.DB.Release(poolConn, connID)
	conn := poolConn.Conn()

	rows, err := conn.Query(ctx, productImageSelectSQL+`
		WHERE product_id = $1
		ORDER BY sort_order, created_at, id`, productID)
	if err != nil {
		return nil, fmt.Errorf("select product images: %w", err)
	}
	defer rows.Close()

	images := make([]models.ProductImage, 0)
	for rows.Next() {
		image, err := s.scanProductImage(rows)
		if err != nil {
			return nil, err
		}
		images = append(images, image)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate product images: %w", err)
	}

	return images, nil
}

func (s *ProductImageService) UploadFile(ctx context.Context, input ProductImageUploadFileInput) (*models.ProductImage, error) {
	if err := s.requireSession(); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if input.ProductID <= 0 {
		return nil, webapp.BadRequest("product id is required", nil)
	}
	if input.Reader == nil {
		return nil, webapp.BadRequest("image file is required", nil)
	}
	if closer, ok := input.Reader.(io.Closer); ok {
		defer closer.Close()
	}

	metadata := cloneMetadata(input.Metadata)
	metadata["source"] = "file"
	metadata["declared_content_type"] = input.ContentType
	metadata["declared_size_bytes"] = input.SizeBytes

	return s.storeFromReader(ctx, input.ProductID, input.Name, input.ContentType, input.Reader, metadata)
}

func (s *ProductImageService) UploadFromURL(ctx context.Context, input models.ProductImageURLUploadInput) (*models.ProductImage, error) {
	if err := s.requireSession(); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if input.ProductID <= 0 {
		return nil, webapp.BadRequest("product id is required", nil)
	}
	if strings.TrimSpace(input.URL) == "" {
		return nil, webapp.BadRequest("image url is required", nil)
	}

	parsedURL, err := url.Parse(input.URL)
	if err != nil {
		return nil, webapp.BadRequest("invalid image url", map[string]any{"error": err.Error()})
	}
	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return nil, webapp.BadRequest("image url should use http or https", nil)
	}

	timeout, err := s.Config.DownloadTimeoutDuration()
	if err != nil {
		return nil, err
	}

	client := &http.Client{Timeout: timeout}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, input.URL, nil)
	if err != nil {
		return nil, fmt.Errorf("create image download request: %w", err)
	}
	req.Header.Set("User-Agent", "steklomarket-image-loader/1.0")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("download image: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, webapp.BadRequest("image download returned non-success status", map[string]any{
			"status_code": resp.StatusCode,
		})
	}
	if resp.ContentLength > s.Config.MaxFileSize {
		return nil, webapp.BadRequest("image is too large", map[string]any{
			"max_file_size":  s.Config.MaxFileSize,
			"content_length": resp.ContentLength,
		})
	}

	name := strings.TrimSpace(input.Name)
	if name == "" {
		name = imageNameFromResponse(resp, parsedURL)
	}

	metadata := map[string]any{
		"source":                  "url",
		"url":                     input.URL,
		"download_status_code":    resp.StatusCode,
		"declared_content_type":   resp.Header.Get("Content-Type"),
		"declared_content_length": resp.ContentLength,
	}

	return s.storeFromReader(ctx, input.ProductID, name, resp.Header.Get("Content-Type"), resp.Body, metadata)
}

func (s *ProductImageService) Delete(ctx context.Context, input models.ProductImageDeleteInput) (wmodels.RowsAffectedResponse, error) {
	if err := s.requireSession(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if input.ProductID <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("product id is required", nil)
	}
	if input.ImageID == "" {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("image id is required", nil)
	}

	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("GetPrimary(): %w", err)
	}
	defer s.DB.Release(poolConn, connID)
	conn := poolConn.Conn()

	image, err := s.fetchImage(ctx, input.ProductID, input.ImageID)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}

	cmdTag, err := conn.Exec(ctx,
		`DELETE FROM public.product_images
		WHERE product_id = $1 AND id = $2`,
		input.ProductID,
		input.ImageID,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete product image: %w", err)
	}
	if cmdTag.RowsAffected() == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("product image not found", map[string]any{
			"product_id": input.ProductID,
			"image_id":   input.ImageID,
		})
	}

	if err := s.removeImageFiles(image); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}

	return wmodels.RowsAffectedResponse{RowsAffected: cmdTag.RowsAffected()}, nil
}

func (s *ProductImageService) DeleteByImageID(ctx context.Context, imageID string) (wmodels.RowsAffectedResponse, error) {
	if imageID == "" {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("image id is required", nil)
	}

	image, err := s.fetchImageByID(ctx, imageID)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}

	return s.Delete(ctx, models.ProductImageDeleteInput{
		ProductID: image.ProductID,
		ImageID:   image.ID,
	})
}

func (s *ProductImageService) MoveUpByImageID(ctx context.Context, imageID string) ([]models.ProductImage, error) {
	return s.moveByImageID(ctx, imageID, "up")
}

func (s *ProductImageService) MoveDownByImageID(ctx context.Context, imageID string) ([]models.ProductImage, error) {
	return s.moveByImageID(ctx, imageID, "down")
}

func (s *ProductImageService) RemoveWatermarksByImageID(ctx context.Context, imageID string) (*models.ProductImage, error) {
	if imageID == "" {
		return nil, webapp.BadRequest("image id is required", nil)
	}

	image, err := s.fetchImageByID(ctx, imageID)
	if err != nil {
		return nil, err
	}

	return s.RemoveWatermarks(ctx, models.ProductImageRemoveWatermarkInput{
		ProductID: image.ProductID,
		ImageID:   image.ID,
	})
}

func (s *ProductImageService) moveByImageID(ctx context.Context, imageID string, direction string) ([]models.ProductImage, error) {
	if imageID == "" {
		return nil, webapp.BadRequest("image id is required", nil)
	}

	image, err := s.fetchImageByID(ctx, imageID)
	if err != nil {
		return nil, err
	}

	return s.Move(ctx, models.ProductImageMoveInput{
		ProductID: image.ProductID,
		ImageID:   image.ID,
		Direction: direction,
	})
}

func (s *ProductImageService) Move(ctx context.Context, input models.ProductImageMoveInput) ([]models.ProductImage, error) {
	if err := s.requireSession(); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if input.ProductID <= 0 {
		return nil, webapp.BadRequest("product id is required", nil)
	}
	if input.ImageID == "" {
		return nil, webapp.BadRequest("image id is required", nil)
	}
	if input.Direction != "up" && input.Direction != "down" {
		return nil, webapp.BadRequest("direction should be up or down", nil)
	}

	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, fmt.Errorf("GetPrimary(): %w", err)
	}
	defer s.DB.Release(poolConn, connID)
	conn := poolConn.Conn()

	tx, err := conn.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin product image move: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var currentOrder int
	if err := tx.QueryRow(ctx,
		`SELECT sort_order
		FROM public.product_images
		WHERE product_id = $1 AND id = $2
		FOR UPDATE`,
		input.ProductID,
		input.ImageID,
	).Scan(&currentOrder); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, webapp.NotFound("product image not found", map[string]any{
				"product_id": input.ProductID,
				"image_id":   input.ImageID,
			})
		}
		return nil, fmt.Errorf("select current product image order: %w", err)
	}

	operator := "<"
	order := "DESC"
	if input.Direction == "down" {
		operator = ">"
		order = "ASC"
	}

	var targetID string
	var targetOrder int
	query := fmt.Sprintf(`SELECT id, sort_order
		FROM public.product_images
		WHERE product_id = $1 AND sort_order %s $2
		ORDER BY sort_order %s
		LIMIT 1
		FOR UPDATE`, operator, order)
	if err := tx.QueryRow(ctx, query, input.ProductID, currentOrder).Scan(&targetID, &targetOrder); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			if err := tx.Commit(ctx); err != nil {
				return nil, fmt.Errorf("commit no-op product image move: %w", err)
			}
			return s.List(ctx, input.ProductID)
		}
		return nil, fmt.Errorf("select target product image order: %w", err)
	}

	if _, err := tx.Exec(ctx,
		`UPDATE public.product_images
		SET sort_order = -1, updated_at = now()
		WHERE product_id = $1 AND id = $2`,
		input.ProductID,
		input.ImageID,
	); err != nil {
		return nil, fmt.Errorf("temporarily update current image order: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`UPDATE public.product_images
		SET sort_order = $3, updated_at = now()
		WHERE product_id = $1 AND id = $2`,
		input.ProductID,
		targetID,
		currentOrder,
	); err != nil {
		return nil, fmt.Errorf("update target image order: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`UPDATE public.product_images
		SET sort_order = $3, updated_at = now()
		WHERE product_id = $1 AND id = $2`,
		input.ProductID,
		input.ImageID,
		targetOrder,
	); err != nil {
		return nil, fmt.Errorf("update current image order: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit product image move: %w", err)
	}

	return s.List(ctx, input.ProductID)
}

func (s *ProductImageService) SetOrder(ctx context.Context, input models.ProductImageSetOrderInput) ([]models.ProductImage, error) {
	if err := s.requireSession(); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if input.ProductID <= 0 {
		return nil, webapp.BadRequest("product id is required", nil)
	}
	if len(input.Images) == 0 {
		return nil, webapp.BadRequest("images order is required", nil)
	}

	seenIDs := make(map[string]struct{}, len(input.Images))
	seenOrders := make(map[int]struct{}, len(input.Images))
	for _, item := range input.Images {
		if item.ID == "" {
			return nil, webapp.BadRequest("image id is required", nil)
		}
		if item.SortOrder <= 0 {
			return nil, webapp.BadRequest("sort_order should be positive", nil)
		}
		if _, ok := seenIDs[item.ID]; ok {
			return nil, webapp.BadRequest("duplicate image id in order request", map[string]any{"image_id": item.ID})
		}
		if _, ok := seenOrders[item.SortOrder]; ok {
			return nil, webapp.BadRequest("duplicate sort_order in order request", map[string]any{"sort_order": item.SortOrder})
		}
		seenIDs[item.ID] = struct{}{}
		seenOrders[item.SortOrder] = struct{}{}
	}

	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, fmt.Errorf("GetPrimary(): %w", err)
	}
	defer s.DB.Release(poolConn, connID)
	conn := poolConn.Conn()

	tx, err := conn.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin product image reorder: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	sort.Slice(input.Images, func(i, j int) bool {
		return input.Images[i].SortOrder < input.Images[j].SortOrder
	})

	for i, item := range input.Images {
		cmdTag, err := tx.Exec(ctx,
			`UPDATE public.product_images
			SET sort_order = $3, updated_at = now()
			WHERE product_id = $1 AND id = $2`,
			input.ProductID,
			item.ID,
			-100000-i,
		)
		if err != nil {
			return nil, fmt.Errorf("temporarily update product image order: %w", err)
		}
		if cmdTag.RowsAffected() != 1 {
			return nil, webapp.NotFound("product image not found", map[string]any{
				"product_id": input.ProductID,
				"image_id":   item.ID,
			})
		}
	}

	for _, item := range input.Images {
		if _, err := tx.Exec(ctx,
			`UPDATE public.product_images
			SET sort_order = $3, updated_at = now()
			WHERE product_id = $1 AND id = $2`,
			input.ProductID,
			item.ID,
			item.SortOrder,
		); err != nil {
			return nil, fmt.Errorf("update product image order: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit product image reorder: %w", err)
	}

	return s.List(ctx, input.ProductID)
}

func (s *ProductImageService) storeFromReader(
	ctx context.Context,
	productID int,
	originalName string,
	declaredContentType string,
	reader io.Reader,
	metadata map[string]any,
) (*models.ProductImage, error) {
	if err := s.ensureProductExists(ctx, productID); err != nil {
		return nil, err
	}

	imageID, err := randomImageID()
	if err != nil {
		return nil, err
	}

	productDirRel := path.Join("products", strconv.Itoa(productID))
	productDirAbs := filepath.Join(s.Config.RootDir, filepath.FromSlash(productDirRel))
	if err := os.MkdirAll(productDirAbs, 0o755); err != nil {
		return nil, fmt.Errorf("create product image directory: %w", err)
	}

	tmpFile, err := os.CreateTemp(productDirAbs, ".upload-*")
	if err != nil {
		return nil, fmt.Errorf("create temporary product image file: %w", err)
	}
	tmpPath := tmpFile.Name()
	defer func() { _ = os.Remove(tmpPath) }()

	written, err := io.Copy(tmpFile, io.LimitReader(reader, s.Config.MaxFileSize+1))
	if closeErr := tmpFile.Close(); closeErr != nil && err == nil {
		err = closeErr
	}
	if err != nil {
		return nil, fmt.Errorf("write product image file: %w", err)
	}
	if written > s.Config.MaxFileSize {
		return nil, webapp.BadRequest("image is too large", map[string]any{
			"max_file_size": s.Config.MaxFileSize,
		})
	}

	contentType, err := detectFileContentType(tmpPath, declaredContentType)
	if err != nil {
		return nil, err
	}
	if err := s.validateContentType(contentType); err != nil {
		return nil, err
	}

	ext := extensionByContentType(contentType)
	if ext == "" {
		ext = strings.ToLower(filepath.Ext(originalName))
	}
	if ext == "" {
		return nil, webapp.BadRequest("could not determine image extension", nil)
	}

	storedRel := path.Join(productDirRel, imageID+ext)
	storedAbs := filepath.Join(s.Config.RootDir, filepath.FromSlash(storedRel))
	if err := os.Rename(tmpPath, storedAbs); err != nil {
		return nil, fmt.Errorf("store product image file: %w", err)
	}

	width, height := imageSize(storedAbs)

	previewRel := ""
	if s.Config.Preview.Enabled {
		previewRel, err = s.createPreview(ctx, productID, imageID, storedAbs)
		if err != nil {
			_ = os.Remove(storedAbs)
			return nil, err
		}
	}

	metadata = cloneMetadata(metadata)
	metadata["detected_content_type"] = contentType
	metadataJSON, err := json.Marshal(metadata)
	if err != nil {
		_ = os.Remove(storedAbs)
		if previewRel != "" {
			_ = os.Remove(filepath.Join(s.Config.RootDir, filepath.FromSlash(previewRel)))
		}
		return nil, fmt.Errorf("marshal product image metadata: %w", err)
	}

	image, err := s.insertImage(ctx, models.ProductImage{
		ID:           imageID,
		ProductID:    productID,
		OriginalName: strings.TrimSpace(originalName),
		StoredPath:   storedRel,
		PreviewPath:  previewRel,
		ContentType:  contentType,
		SizeBytes:    written,
		Width:        width,
		Height:       height,
	}, metadataJSON)
	if err != nil {
		_ = os.Remove(storedAbs)
		if previewRel != "" {
			_ = os.Remove(filepath.Join(s.Config.RootDir, filepath.FromSlash(previewRel)))
		}
		return nil, err
	}

	return image, nil
}

func (s *ProductImageService) insertImage(ctx context.Context, image models.ProductImage, metadataJSON []byte) (*models.ProductImage, error) {
	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, fmt.Errorf("GetPrimary(): %w", err)
	}
	defer s.DB.Release(poolConn, connID)
	conn := poolConn.Conn()

	row := conn.QueryRow(ctx, `WITH next_sort AS (
			SELECT COALESCE(MAX(sort_order), 0) + 1 AS sort_order
			FROM public.product_images
			WHERE product_id = $1
		)
		INSERT INTO public.product_images (
			id,
			product_id,
			sort_order,
			original_name,
			stored_path,
			preview_path,
			content_type,
			size_bytes,
			width,
			height,
			metadata
		)
		SELECT
			$2,
			$1,
			next_sort.sort_order,
			$3,
			$4,
			NULLIF($5, ''),
			$6,
			$7,
			$8,
			$9,
			$10::jsonb
		FROM next_sort
		RETURNING
			id,
			product_id,
			sort_order,
			original_name,
			stored_path,
			preview_path,
			content_type,
			size_bytes,
			width,
			height,
			metadata,
			created_at,
			updated_at`,
		image.ProductID,
		image.ID,
		image.OriginalName,
		image.StoredPath,
		image.PreviewPath,
		image.ContentType,
		image.SizeBytes,
		nullableInt(image.Width),
		nullableInt(image.Height),
		metadataJSON,
	)

	stored, err := s.scanProductImage(row)
	if err != nil {
		return nil, fmt.Errorf("insert product image metadata: %w", err)
	}

	return &stored, nil
}

func (s *ProductImageService) ensureProductExists(ctx context.Context, productID int) error {
	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return fmt.Errorf("GetPrimary(): %w", err)
	}
	defer s.DB.Release(poolConn, connID)
	conn := poolConn.Conn()

	var exists bool
	if err := conn.QueryRow(ctx,
		`SELECT EXISTS (
			SELECT 1
			FROM public.products
			WHERE id = $1
		)`,
		productID,
	).Scan(&exists); err != nil {
		return fmt.Errorf("check product exists: %w", err)
	}
	if !exists {
		return webapp.NotFound("product not found", map[string]any{"id": productID})
	}

	return nil
}

func (s *ProductImageService) fetchImageByID(ctx context.Context, imageID string) (models.ProductImage, error) {
	if err := s.requireSession(); err != nil {
		return models.ProductImage{}, err
	}
	if err := s.requireDB(); err != nil {
		return models.ProductImage{}, err
	}
	if imageID == "" {
		return models.ProductImage{}, webapp.BadRequest("image id is required", nil)
	}

	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return models.ProductImage{}, fmt.Errorf("GetPrimary(): %w", err)
	}
	defer s.DB.Release(poolConn, connID)
	conn := poolConn.Conn()

	row := conn.QueryRow(ctx, productImageSelectSQL+`
		WHERE id = $1`, imageID)
	image, err := s.scanProductImage(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.ProductImage{}, webapp.NotFound("product image not found", map[string]any{
				"image_id": imageID,
			})
		}
		return models.ProductImage{}, err
	}

	return image, nil
}

func (s *ProductImageService) fetchImage(ctx context.Context, productID int, imageID string) (models.ProductImage, error) {
	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return models.ProductImage{}, fmt.Errorf("GetPrimary(): %w", err)
	}
	defer s.DB.Release(poolConn, connID)
	conn := poolConn.Conn()

	row := conn.QueryRow(ctx, productImageSelectSQL+`
		WHERE product_id = $1 AND id = $2`, productID, imageID)
	image, err := s.scanProductImage(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.ProductImage{}, webapp.NotFound("product image not found", map[string]any{
				"product_id": productID,
				"image_id":   imageID,
			})
		}
		return models.ProductImage{}, err
	}

	return image, nil
}

const productImageSelectSQL = `SELECT
	id,
	product_id,
	sort_order,
	original_name,
	stored_path,
	preview_path,
	content_type,
	size_bytes,
	width,
	height,
	metadata,
	created_at,
	updated_at
FROM public.product_images
`

type productImageScanner interface {
	Scan(dest ...any) error
}

func (s *ProductImageService) scanProductImage(row productImageScanner) (models.ProductImage, error) {
	var image models.ProductImage
	var previewPath sql.NullString
	var width sql.NullInt64
	var height sql.NullInt64
	var metadata []byte

	if err := row.Scan(
		&image.ID,
		&image.ProductID,
		&image.SortOrder,
		&image.OriginalName,
		&image.StoredPath,
		&previewPath,
		&image.ContentType,
		&image.SizeBytes,
		&width,
		&height,
		&metadata,
		&image.CreatedAt,
		&image.UpdatedAt,
	); err != nil {
		return models.ProductImage{}, err
	}

	if previewPath.Valid {
		image.PreviewPath = previewPath.String
	}
	if width.Valid {
		value := int(width.Int64)
		image.Width = &value
	}
	if height.Valid {
		value := int(height.Int64)
		image.Height = &value
	}
	if len(metadata) > 0 {
		if err := json.Unmarshal(metadata, &image.Metadata); err != nil {
			return models.ProductImage{}, fmt.Errorf("unmarshal product image metadata: %w", err)
		}
	}
	if image.Metadata == nil {
		image.Metadata = make(map[string]any)
	}
	image.StoredURL = s.publicURL(image.StoredPath)
	if image.PreviewPath != "" {
		image.PreviewURL = s.publicURL(image.PreviewPath)
	}

	return image, nil
}

func (s *ProductImageService) publicURL(relativePath string) string {
	if relativePath == "" || s.Config.PublicURLPrefix == "" {
		return ""
	}
	return strings.TrimRight(s.Config.PublicURLPrefix, "/") + "/" + strings.TrimLeft(relativePath, "/")
}

func (s *ProductImageService) removeImageFiles(image models.ProductImage) error {
	for _, relativePath := range []string{image.StoredPath, image.PreviewPath} {
		if relativePath == "" {
			continue
		}
		absPath := filepath.Join(s.Config.RootDir, filepath.FromSlash(relativePath))
		if err := os.Remove(absPath); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("remove product image file %q: %w", relativePath, err)
		}
	}

	return nil
}

func (s *ProductImageService) validateContentType(contentType string) error {
	allowed := s.Config.AllowedContentTypes
	if len(allowed) == 0 {
		allowed = []string{"image/jpeg", "image/png", "image/webp", "image/gif"}
	}
	for _, allowedContentType := range allowed {
		if contentType == allowedContentType {
			return nil
		}
	}

	return webapp.BadRequest("unsupported image content type", map[string]any{
		"content_type": contentType,
		"allowed":      allowed,
	})
}

func (s *ProductImageService) requireDB() error {
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}

func (s *ProductImageService) requireSession() error {
	if s.Session == nil {
		return apperrors.SessionRequired()
	}

	return nil
}

func detectFileContentType(filePath string, declaredContentType string) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", fmt.Errorf("open product image for content detection: %w", err)
	}
	defer file.Close()

	buf := make([]byte, 512)
	n, err := io.ReadFull(file, buf)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return "", fmt.Errorf("read product image header: %w", err)
	}

	detected := http.DetectContentType(buf[:n])
	if detected != "application/octet-stream" {
		return detected, nil
	}

	declared, _, err := mime.ParseMediaType(declaredContentType)
	if err == nil && strings.HasPrefix(declared, "image/") {
		return declared, nil
	}

	return "", webapp.BadRequest("could not detect image content type", nil)
}

func imageSize(filePath string) (*int, *int) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, nil
	}
	defer file.Close()

	cfg, _, err := image.DecodeConfig(file)
	if err != nil {
		return nil, nil
	}

	width := cfg.Width
	height := cfg.Height
	return &width, &height
}

func imageNameFromResponse(resp *http.Response, parsedURL *url.URL) string {
	if contentDisposition := resp.Header.Get("Content-Disposition"); contentDisposition != "" {
		_, params, err := mime.ParseMediaType(contentDisposition)
		if err == nil {
			if filename := strings.TrimSpace(params["filename"]); filename != "" {
				return filepath.Base(filename)
			}
		}
	}

	name := path.Base(parsedURL.Path)
	if name == "." || name == "/" || name == "" {
		return "image"
	}

	return name
}

func extensionByContentType(contentType string) string {
	switch contentType {
	case "image/jpeg":
		return ".jpg"
	case "image/png":
		return ".png"
	case "image/webp":
		return ".webp"
	case "image/gif":
		return ".gif"
	default:
		return ""
	}
}

func limitBytes(value []byte, limit int) []byte {
	if limit <= 0 || len(value) <= limit {
		return value
	}
	return value[:limit]
}

func nullableInt(value *int) any {
	if value == nil {
		return nil
	}
	return *value
}

func randomImageID() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate product image id: %w", err)
	}
	return hex.EncodeToString(buf), nil
}

func cloneMetadata(metadata map[string]any) map[string]any {
	result := make(map[string]any)
	for key, value := range metadata {
		result[key] = value
	}
	return result
}
/*
func mergeMetadata(metadata map[string]any, patch map[string]any) map[string]any {
	result := cloneMetadata(metadata)
	for key, value := range patch {
		result[key] = value
	}
	return result
}
*/
