package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/dronm/ds/v4"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/steklomarket/pkg/watermark"
	"github.com/dronm/webapp"
)

func (s *ProductImageService) RemoveWatermarks(ctx context.Context, input models.ProductImageRemoveWatermarkInput) (*models.ProductImage, error) {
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
	if !s.Config.RemoveWatermarks.Enabled {
		return nil, webapp.BadRequest("product image watermark removal is disabled", nil)
	}

	image, err := s.fetchImage(ctx, input.ProductID, input.ImageID)
	if err != nil {
		return nil, err
	}

	storedAbs := filepath.Join(s.Config.RootDir, filepath.FromSlash(image.StoredPath))
	if _, err := os.Stat(storedAbs); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, webapp.NotFound("product image file not found", map[string]any{
				"image_id":    image.ID,
				"stored_path": image.StoredPath,
			})
		}
		return nil, fmt.Errorf("stat product image file: %w", err)
	}

	processingTimeout, err := s.Config.RemoveWatermarks.TimeoutDuration()
	if err != nil {
		return nil, err
	}
	processingCtx := ctx
	cancel := func() {}
	if processingTimeout > 0 {
		processingCtx, cancel = context.WithTimeout(ctx, processingTimeout)
	}
	defer cancel()

	productDirRel := path.Join("products", strconv.Itoa(input.ProductID))
	productDirAbs := filepath.Join(s.Config.RootDir, filepath.FromSlash(productDirRel))
	if err := os.MkdirAll(productDirAbs, 0o755); err != nil {
		return nil, fmt.Errorf("create product image directory: %w", err)
	}

	processedFile, err := os.CreateTemp(productDirAbs, ".remove-watermarks-*")
	if err != nil {
		return nil, fmt.Errorf("create temporary processed image file: %w", err)
	}
	processedAbs := processedFile.Name()
	if err := processedFile.Close(); err != nil {
		_ = os.Remove(processedAbs)
		return nil, fmt.Errorf("close temporary processed image file: %w", err)
	}
	defer func() { _ = os.Remove(processedAbs) }()

	prompt := strings.TrimSpace(s.Config.RemoveWatermarks.Prompt)
	if prompt == "" {
		return nil, fmt.Errorf("prompt is not set")
	}

	if err := s.processWatermarkRemoval(processingCtx, image, storedAbs, processedAbs, prompt); err != nil {
		return nil, err
	}

	contentType, err := detectFileContentType(processedAbs, "")
	if err != nil {
		return nil, err
	}
	if err := s.validateContentType(contentType); err != nil {
		return nil, err
	}

	ext := extensionByContentType(contentType)
	if ext == "" {
		return nil, webapp.BadRequest("could not determine processed image extension", map[string]any{
			"content_type": contentType,
		})
	}

	stat, err := os.Stat(processedAbs)
	if err != nil {
		return nil, fmt.Errorf("stat processed product image file: %w", err)
	}
	if stat.Size() <= 0 {
		return nil, webapp.Internal("processed product image is empty", nil)
	}
	if stat.Size() > s.Config.MaxFileSize {
		return nil, webapp.BadRequest("processed image is too large", map[string]any{
			"max_file_size": s.Config.MaxFileSize,
		})
	}

	width, height := imageSize(processedAbs)
	newStoredRel := path.Join(productDirRel, image.ID+ext)
	newStoredAbs := filepath.Join(s.Config.RootDir, filepath.FromSlash(newStoredRel))

	metadataPatch := map[string]any{
		"watermarks_removed":       true,
		"watermark_removal_mode":   s.watermarkRemovalMode(),
		"watermark_removal_prompt": prompt,
		"detected_content_type":    contentType,
	}

	updatedImage, err := s.replaceProductImageFile(ctx, image, processedAbs, newStoredRel, newStoredAbs, contentType, stat.Size(), width, height, metadataPatch)
	if err != nil {
		return nil, err
	}

	return updatedImage, nil
}

func (s *ProductImageService) processWatermarkRemoval(ctx context.Context, image models.ProductImage, inputAbs string, outputAbs string, prompt string) error {
	return s.processWatermarks(ctx, image, inputAbs, outputAbs, prompt, s.watermarkRemovalMode())
}

func (s *ProductImageService) watermarkRemovalMode() string {
	mode := strings.ToLower(strings.TrimSpace(s.Config.RemoveWatermarks.Mode))
	if mode == "" {
		return "api"
	}
	return mode
}

func (s *ProductImageService) removeWatermarksWithScript(ctx context.Context, image models.ProductImage, inputAbs string, outputAbs string, prompt string) error {
	return s.processWatermarks(ctx, image, inputAbs, outputAbs, prompt, "script")
}

func (s *ProductImageService) removeWatermarksWithAPI(ctx context.Context, image models.ProductImage, inputAbs string, outputAbs string, prompt string) error {
	return s.processWatermarks(ctx, image, inputAbs, outputAbs, prompt, "api")
}

func (s *ProductImageService) processWatermarks(ctx context.Context, image models.ProductImage, inputAbs string, outputAbs string, prompt string, mode string) error {
	images := s.Config
	images.RemoveWatermarks.Mode = mode
	images.RemoveWatermarks.Prompt = prompt
	processor, err := newWatermarkProcessor(images)
	if err != nil {
		return err
	}
	_, err = processor.Process(ctx, watermark.Source{
		InputPath:    inputAbs,
		OutputPath:   outputAbs,
		OriginalName: image.OriginalName,
		ID:           image.ID,
		ProductID:    image.ProductID,
		QueryID:      s.QueryID,
	})
	return err
}

func (s *ProductImageService) replaceProductImageFile(
	ctx context.Context,
	image models.ProductImage,
	processedAbs string,
	newStoredRel string,
	newStoredAbs string,
	contentType string,
	sizeBytes int64,
	width *int,
	height *int,
	metadataPatch map[string]any,
) (*models.ProductImage, error) {
	oldStoredAbs := filepath.Join(s.Config.RootDir, filepath.FromSlash(image.StoredPath))
	oldPreviewAbs := ""
	if image.PreviewPath != "" {
		oldPreviewAbs = filepath.Join(s.Config.RootDir, filepath.FromSlash(image.PreviewPath))
	}

	oldStoredBackup := oldStoredAbs + ".bak"
	oldPreviewBackup := ""
	if oldPreviewAbs != "" {
		oldPreviewBackup = oldPreviewAbs + ".bak"
	}

	_ = os.Remove(oldStoredBackup)
	if oldPreviewBackup != "" {
		_ = os.Remove(oldPreviewBackup)
	}

	if err := os.Rename(oldStoredAbs, oldStoredBackup); err != nil {
		return nil, fmt.Errorf("backup product image before watermark removal: %w", err)
	}
	storedReplaced := false
	previewReplaced := false
	rollback := func() {
		if storedReplaced {
			_ = os.Remove(newStoredAbs)
		}
		_ = os.Rename(oldStoredBackup, oldStoredAbs)
		if previewReplaced && oldPreviewAbs != "" {
			_ = os.Remove(oldPreviewAbs)
		}
		if oldPreviewBackup != "" {
			_ = os.Rename(oldPreviewBackup, oldPreviewAbs)
		}
	}

	if err := os.Rename(processedAbs, newStoredAbs); err != nil {
		rollback()
		return nil, fmt.Errorf("replace product image file after watermark removal: %w", err)
	}
	storedReplaced = true

	if oldPreviewAbs != "" {
		if err := os.Rename(oldPreviewAbs, oldPreviewBackup); err != nil && !errors.Is(err, os.ErrNotExist) {
			rollback()
			return nil, fmt.Errorf("backup product image preview before watermark removal: %w", err)
		}
	}

	newPreviewRel := ""
	if s.Config.Preview.Enabled {
		previewRel, err := s.createPreview(ctx, image.ProductID, image.ID, newStoredAbs)
		if err != nil {
			rollback()
			return nil, err
		}
		newPreviewRel = previewRel
		previewReplaced = true
	}

	metadataPatch = cloneMetadata(metadataPatch)
	metadataPatch["watermark_removed_at"] = time.Now().UTC().Format(time.RFC3339)
	metadataJSON, err := json.Marshal(metadataPatch)
	if err != nil {
		rollback()
		return nil, fmt.Errorf("marshal product image watermark removal metadata: %w", err)
	}

	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		rollback()
		return nil, fmt.Errorf("GetPrimary(): %w", err)
	}
	defer s.DB.Release(poolConn, connID)
	conn := poolConn.Conn()

	row := conn.QueryRow(ctx,
		`UPDATE public.product_images
		SET stored_path = $3,
			preview_path = NULLIF($4, ''),
			content_type = $5,
			size_bytes = $6,
			width = $7,
			height = $8,
			metadata = COALESCE(metadata, '{}'::jsonb) || $9::jsonb,
			updated_at = now()
		WHERE product_id = $1 AND id = $2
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
		newStoredRel,
		newPreviewRel,
		contentType,
		sizeBytes,
		nullableInt(width),
		nullableInt(height),
		metadataJSON,
	)

	updatedImage, err := s.scanProductImage(row)
	if err != nil {
		rollback()
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("product image not found", map[string]any{
				"product_id": image.ProductID,
				"image_id":   image.ID,
			})
		}
		return nil, fmt.Errorf("update product image after watermark removal: %w", err)
	}

	_ = os.Remove(oldStoredBackup)
	if oldPreviewBackup != "" {
		_ = os.Remove(oldPreviewBackup)
	}
	if image.StoredPath != "" && image.StoredPath != newStoredRel {
		_ = os.Remove(oldStoredAbs)
	}

	return &updatedImage, nil
}
