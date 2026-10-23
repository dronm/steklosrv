package services

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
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
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/dronm/ds/v4"
	"github.com/dronm/modelbind"

	"github.com/dronm/steklomarket/internal/apperrors"
	"github.com/dronm/steklomarket/internal/config"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/steklomarket/pkg/photocompose"

	"github.com/dronm/session"
	"github.com/dronm/webapp"
	wmodels "github.com/dronm/webapp/models"
)

type MediaAssetUploadFileInput struct {
	Name        string
	Description string
	IsActive    bool
	FileName    string
	ContentType string
	SizeBytes   int64
	Reader      io.Reader
	Metadata    map[string]any
}

type MediaAssetReplaceFileInput struct {
	ID          string
	FileName    string
	ContentType string
	SizeBytes   int64
	Reader      io.Reader
	Metadata    map[string]any
}

type MediaAssetService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
	Config  config.ProductImagesConfig
}

func NewMediaAssetService(cfg config.ProductImagesConfig) func(ctx webapp.ServiceContext) any {
	return func(ctx webapp.ServiceContext) any {
		return &MediaAssetService{
			DB:      ctx.DB,
			Session: ctx.Session,
			QueryID: ctx.QueryID,
			Config:  cfg,
		}
	}
}

func RegisterMediaAssetService(cfg config.ProductImagesConfig) {
	webapp.MustRegisterService(
		"MediaAsset",
		&MediaAssetService{},
		NewMediaAssetService(cfg),
		webapp.WithCRUDNotifications(),
	)
}

func (s *MediaAssetService) UploadFile(ctx context.Context, input MediaAssetUploadFileInput) (*models.MediaAsset, error) {
	if err := s.requireReady(); err != nil {
		return nil, err
	}
	if input.Reader == nil {
		return nil, webapp.BadRequest("media asset file is required", nil)
	}
	if closer, ok := input.Reader.(io.Closer); ok {
		defer closer.Close()
	}

	id, err := randomMediaAssetID()
	if err != nil {
		return nil, err
	}
	fileData, err := s.storeFile(ctx, id, input.FileName, input.ContentType, input.Reader)
	if err != nil {
		return nil, err
	}
	cleanup := true
	defer func() {
		if cleanup {
			s.removeStoredFiles(fileData.StoredPath, fileData.PreviewPath)
		}
	}()

	name := strings.TrimSpace(input.Name)
	if name == "" {
		name = strings.TrimSpace(input.FileName)
	}
	if name == "" {
		name = "image"
	}

	metadata := copyMediaMetadata(input.Metadata)
	metadata["source"] = "file"
	metadata["declared_content_type"] = input.ContentType
	metadata["declared_size_bytes"] = input.SizeBytes
	metadata["detected_content_type"] = fileData.ContentType
	metadataJSON, err := json.Marshal(metadata)
	if err != nil {
		return nil, fmt.Errorf("marshal media asset metadata: %w", err)
	}

	var createdAt, updatedAt time.Time
	err = func() error {
		poolConn, connID, err := s.DB.GetPrimary(ctx)
		if err != nil {
			return fmt.Errorf("GetPrimary(): %w", err)
		}
		defer s.DB.Release(poolConn, connID)

		err = poolConn.Conn().QueryRow(ctx, `
			INSERT INTO public.media_assets (
				id,
				name,
				description,
				original_name,
				stored_path,
				preview_path,
				content_type,
				size_bytes,
				width,
				height,
				checksum_sha256,
				metadata,
				is_active
			)
			VALUES (
				$1, $2, $3, $4, $5, NULLIF($6, ''), $7, $8,
				$9, $10, $11, $12::jsonb, $13
			) RETURNING created_at, updated_at`,
			id,
			name,
			strings.TrimSpace(input.Description),
			strings.TrimSpace(input.FileName),
			fileData.StoredPath,
			fileData.PreviewPath,
			fileData.ContentType,
			fileData.SizeBytes,
			nullableMediaInt(fileData.Width),
			nullableMediaInt(fileData.Height),
			fileData.ChecksumSHA256,
			metadataJSON,
			input.IsActive,
		).Scan(&createdAt, &updatedAt)

		return err
	}()
	if err != nil {
		return nil, fmt.Errorf("insert media asset: %w", err)
	}

	cleanup = false
	// Build the response from the committed insert. A separate Detail query
	// could fail on request cancellation after commit and hide the new id
	// from callers that must clean up an unsuccessful composed-photo save.
	var previewPath *string
	if fileData.PreviewPath != "" {
		previewPath = &fileData.PreviewPath
	}
	return s.assetFromRecord(&models.MediaAssetRecord{
		ID: id, Name: name, Description: strings.TrimSpace(input.Description),
		OriginalName: strings.TrimSpace(input.FileName), StoredPath: fileData.StoredPath,
		PreviewPath: previewPath, ContentType: fileData.ContentType,
		SizeBytes: fileData.SizeBytes, Width: fileData.Width, Height: fileData.Height,
		ChecksumSHA256: fileData.ChecksumSHA256, Metadata: metadata, IsActive: input.IsActive,
		CreatedAt: createdAt, UpdatedAt: updatedAt,
	}), nil
}

func (s *MediaAssetService) ReplaceFile(ctx context.Context, input MediaAssetReplaceFileInput) (*models.MediaAsset, error) {
	if err := s.requireReady(); err != nil {
		return nil, err
	}
	if strings.TrimSpace(input.ID) == "" {
		return nil, webapp.BadRequest("media asset id is required", nil)
	}
	if input.Reader == nil {
		return nil, webapp.BadRequest("media asset file is required", nil)
	}
	if closer, ok := input.Reader.(io.Closer); ok {
		defer closer.Close()
	}

	existing, err := s.fetchRecord(ctx, input.ID)
	if err != nil {
		return nil, err
	}
	fileData, err := s.storeFile(ctx, input.ID, input.FileName, input.ContentType, input.Reader)
	if err != nil {
		return nil, err
	}
	cleanup := true
	defer func() {
		if cleanup {
			s.removeStoredFiles(fileData.StoredPath, fileData.PreviewPath)
		}
	}()

	var rowsAffected int64
	err = func() error {
		poolConn, connID, err := s.DB.GetPrimary(ctx)
		if err != nil {
			return fmt.Errorf("GetPrimary(): %w", err)
		}
		defer s.DB.Release(poolConn, connID)

		tx, err := poolConn.Conn().Begin(ctx)
		if err != nil {
			return err
		}
		defer tx.Rollback(ctx)
		// Lock the asset before checking its version references. Carousel foreign
		// keys take a conflicting key-share lock, so a concurrent reference cannot
		// be attached between this check and the file-metadata replacement.
		var metadataJSON []byte
		if err := tx.QueryRow(ctx, `
			SELECT stored_path, preview_path, metadata FROM public.media_assets WHERE id = $1 FOR UPDATE
		`, input.ID).Scan(&existing.StoredPath, &existing.PreviewPath, &metadataJSON); err != nil {
			if errors.Is(err, ds.ErrNoRows) {
				return webapp.NotFound("media asset not found", map[string]any{"id": input.ID})
			}
			return err
		}
		if err := protectAGCCarouselAssetReplacement(ctx, tx, input.ID); err != nil {
			return err
		}
		if err := protectSavedSiteCardAssetReplacement(ctx, tx, input.ID); err != nil {
			return err
		}
		if used, err := photoOriginalAssetInUse(ctx, tx, input.ID); err != nil {
			return err
		} else if used {
			return webapp.Conflict("Исходное фото используется сохранённым результатом и не может быть заменено.", nil)
		}
		metadata := make(map[string]any)
		if err := json.Unmarshal(metadataJSON, &metadata); err != nil {
			return fmt.Errorf("read locked media asset metadata: %w", err)
		}
		if metadata == nil {
			metadata = make(map[string]any)
		}
		for key, value := range input.Metadata {
			metadata[key] = value
		}
		metadata["source"] = "file"
		metadata["declared_content_type"] = input.ContentType
		metadata["declared_size_bytes"] = input.SizeBytes
		metadata["detected_content_type"] = fileData.ContentType
		metadataJSON, err = json.Marshal(metadata)
		if err != nil {
			return fmt.Errorf("marshal media asset metadata: %w", err)
		}
		cmdTag, err := tx.Exec(ctx, `
			UPDATE public.media_assets
			SET original_name = $2,
				stored_path = $3,
				preview_path = NULLIF($4, ''),
				content_type = $5,
				size_bytes = $6,
				width = $7,
				height = $8,
				checksum_sha256 = $9,
				metadata = $10::jsonb,
				updated_at = now()
			WHERE id = $1`,
			input.ID,
			strings.TrimSpace(input.FileName),
			fileData.StoredPath,
			fileData.PreviewPath,
			fileData.ContentType,
			fileData.SizeBytes,
			nullableMediaInt(fileData.Width),
			nullableMediaInt(fileData.Height),
			fileData.ChecksumSHA256,
			metadataJSON,
		)
		if err != nil {
			return err
		}
		rowsAffected = cmdTag.RowsAffected()
		return tx.Commit(ctx)
	}()
	if err != nil {
		return nil, fmt.Errorf("replace media asset file: %w", err)
	}
	if rowsAffected == 0 {
		return nil, webapp.NotFound("media asset not found", map[string]any{"id": input.ID})
	}

	cleanup = false
	s.removeStoredFiles(existing.StoredPath, mediaAssetStringValue(existing.PreviewPath))
	return s.Detail(ctx, input.ID)
}

func protectAGCCarouselAssetReplacement(ctx context.Context, q ds.Querier, assetID string) error {
	var protected bool
	if err := q.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM public.vehicle_group_agc_carousel_items
			WHERE original_media_asset_id = $1 OR watermark_removed_media_asset_id = $1
		)
	`, assetID).Scan(&protected); err != nil {
		return fmt.Errorf("check immutable AGC photo versions: %w", err)
	}
	if protected {
		return webapp.Conflict("original and cleaned AGC photos cannot be replaced; import a new source or process the original again", map[string]any{"id": assetID})
	}
	return nil
}

func savedSiteCardAssetInUse(ctx context.Context, q ds.Querier, assetID string) (bool, error) {
	var used bool
	if err := q.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM public.site_card_assets WHERE media_asset_id = $1
		)
	`, assetID).Scan(&used); err != nil {
		return false, fmt.Errorf("check saved site card image references: %w", err)
	}
	return used, nil
}

func protectSavedSiteCardAssetReplacement(ctx context.Context, q ds.Querier, assetID string) error {
	used, err := savedSiteCardAssetInUse(ctx, q, assetID)
	if err != nil {
		return err
	}
	if used {
		return webapp.Conflict("images used by saved site cards cannot be replaced; upload or process a new image", map[string]any{"id": assetID})
	}
	return nil
}

func (s *MediaAssetService) List(ctx context.Context, params modelbind.CollectionParams) (wmodels.CollectionResponse[*models.MediaAsset], error) {
	if err := s.requireReady(); err != nil {
		return wmodels.CollectionResponse[*models.MediaAsset]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(ctx, s.DB, &models.MediaAssetRecord{}, params)
	if err != nil {
		return wmodels.CollectionResponse[*models.MediaAsset]{}, fmt.Errorf("fetch media asset collection: %w", err)
	}

	result := make([]*models.MediaAsset, 0, len(rows))
	for _, row := range rows {
		result = append(result, s.assetFromRecord(row))
	}

	return wmodels.CollectionResponse[*models.MediaAsset]{
		Rows: result,
		Agg:  total,
	}, nil
}

func (s *MediaAssetService) Detail(ctx context.Context, id string) (*models.MediaAsset, error) {
	if err := s.requireReady(); err != nil {
		return nil, err
	}

	record, err := s.fetchRecord(ctx, id)
	if err != nil {
		return nil, err
	}

	return s.assetFromRecord(record), nil
}

func (s *MediaAssetService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.MediaAssetKey, *models.MediaAssetPatch],
) (wmodels.RowsAffectedResponse, error) {
	if err := s.requireReady(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if input.Keys == nil || strings.TrimSpace(input.Keys.ID) == "" {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("media asset id is required", nil)
	}

	rowsAffected, err := webapp.UpdateModelInput(ctx, s.DB, input.Keys, input.Input, nil)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("update media asset %s: %w", input.Keys.ID, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("media asset not found", map[string]any{"id": input.Keys.ID})
	}

	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("GetPrimary(): %w", err)
	}
	defer s.DB.Release(poolConn, connID)
	if _, err := poolConn.Conn().Exec(ctx,
		`UPDATE public.media_assets SET updated_at = now() WHERE id = $1`,
		input.Keys.ID,
	); err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("touch media asset %s: %w", input.Keys.ID, err)
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *MediaAssetService) Delete(ctx context.Context, id string) (wmodels.RowsAffectedResponse, error) {
	if err := s.requireReady(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if strings.TrimSpace(id) == "" {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("media asset id is required", nil)
	}

	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("GetPrimary(): %w", err)
	}
	defer s.DB.Release(poolConn, connID)
	tx, err := poolConn.Conn().Begin(ctx)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("begin media asset deletion: %w", err)
	}
	defer tx.Rollback(ctx)
	// Keep the exact files being removed stable until their metadata is deleted.
	// Card saves lock this row before attaching their image references.
	var storedPath string
	var previewPath *string
	if err := tx.QueryRow(ctx, `
		SELECT stored_path, preview_path FROM public.media_assets WHERE id = $1 FOR UPDATE
	`, id).Scan(&storedPath, &previewPath); err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return wmodels.RowsAffectedResponse{}, webapp.NotFound("media asset not found", map[string]any{"id": id})
		}
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("lock media asset for deletion: %w", err)
	}
	if used, err := savedSiteCardAssetInUse(ctx, tx, id); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	} else if used {
		return wmodels.RowsAffectedResponse{}, webapp.Conflict("images used by saved site cards cannot be deleted", map[string]any{"id": id})
	}
	if used, err := photoOriginalAssetInUse(ctx, tx, id); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	} else if used {
		return wmodels.RowsAffectedResponse{}, webapp.Conflict("Исходное фото используется сохранённым результатом и не может быть удалено.", nil)
	}

	var used bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM public.media_set_items
			WHERE media_asset_id = $1
		)`, id).Scan(&used); err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("check media asset usage: %w", err)
	}
	if used {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest(
			"media asset is used by one or more media sets",
			map[string]any{"id": id},
		)
	}
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM public.media_bank_entries
			WHERE media_asset_id = $1
		)`, id).Scan(&used); err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("check media asset photo-bank usage: %w", err)
	}
	if used {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest(
			"media asset is used by one or more photo-bank entries",
			map[string]any{"id": id},
		)
	}
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM public.vehicle_group_photo_slots WHERE media_asset_id = $1
			UNION ALL
			SELECT 1 FROM public.vehicle_group_certificate_photos WHERE media_asset_id = $1
			UNION ALL
			SELECT 1 FROM public.vehicle_group_agc_carousel_items
			WHERE media_asset_id = $1 OR original_media_asset_id = $1 OR watermark_removed_media_asset_id = $1
			UNION ALL
			SELECT 1 FROM public.vehicle_group_vehicle_photos WHERE media_asset_id = $1
			UNION ALL
			SELECT 1 FROM public.vehicle_group_common_photos WHERE media_asset_id = $1
		)`, id).Scan(&used); err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("check vehicle group photo asset usage: %w", err)
	}
	if used {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest(
			"media asset is used by a vehicle group photo",
			map[string]any{"id": id},
		)
	}

	cmdTag, err := tx.Exec(ctx, `DELETE FROM public.media_assets WHERE id = $1`, id)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete media asset %s: %w", id, err)
	}
	if cmdTag.RowsAffected() == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("media asset not found", map[string]any{"id": id})
	}
	if err := tx.Commit(ctx); err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("commit media asset deletion: %w", err)
	}

	s.removeStoredFiles(storedPath, mediaAssetStringValue(previewPath))
	return wmodels.RowsAffectedResponse{RowsAffected: cmdTag.RowsAffected()}, nil
}

type storedMediaFile struct {
	StoredPath     string
	PreviewPath    string
	ContentType    string
	SizeBytes      int64
	Width          *int
	Height         *int
	ChecksumSHA256 string
}

func (s *MediaAssetService) storeFile(
	ctx context.Context,
	assetID string,
	originalName string,
	declaredContentType string,
	reader io.Reader,
) (storedMediaFile, error) {
	fileToken, err := randomMediaAssetID()
	if err != nil {
		return storedMediaFile{}, err
	}

	assetDirRel := path.Join("assets", assetID)
	assetDirAbs := filepath.Join(s.Config.RootDir, filepath.FromSlash(assetDirRel))
	if err := os.MkdirAll(assetDirAbs, 0o755); err != nil {
		return storedMediaFile{}, fmt.Errorf("create media asset directory: %w", err)
	}

	tmpFile, err := os.CreateTemp(assetDirAbs, ".upload-*")
	if err != nil {
		return storedMediaFile{}, fmt.Errorf("create temporary media asset file: %w", err)
	}
	tmpPath := tmpFile.Name()
	defer func() { _ = os.Remove(tmpPath) }()

	hasher := sha256.New()
	written, err := io.Copy(
		io.MultiWriter(tmpFile, hasher),
		io.LimitReader(reader, s.Config.MaxFileSize+1),
	)
	if closeErr := tmpFile.Close(); closeErr != nil && err == nil {
		err = closeErr
	}
	if err != nil {
		return storedMediaFile{}, fmt.Errorf("write media asset file: %w", err)
	}
	if written > s.Config.MaxFileSize {
		return storedMediaFile{}, webapp.BadRequest("image is too large", map[string]any{
			"max_file_size": s.Config.MaxFileSize,
		})
	}

	contentType, err := detectMediaAssetContentType(tmpPath, declaredContentType)
	if err != nil {
		return storedMediaFile{}, err
	}
	if err := s.validateContentType(contentType); err != nil {
		return storedMediaFile{}, err
	}
	ext := mediaAssetExtension(contentType)
	if ext == "" {
		ext = strings.ToLower(filepath.Ext(originalName))
	}
	if ext == "" {
		return storedMediaFile{}, webapp.BadRequest("could not determine image extension", nil)
	}

	storedRel := path.Join(assetDirRel, fileToken+ext)
	storedAbs := filepath.Join(s.Config.RootDir, filepath.FromSlash(storedRel))
	if err := os.Rename(tmpPath, storedAbs); err != nil {
		return storedMediaFile{}, fmt.Errorf("store media asset file: %w", err)
	}

	width, height := mediaAssetImageSize(storedAbs)
	previewRel := ""
	if s.Config.Preview.Enabled {
		previewRel, err = s.createPreview(ctx, assetID, fileToken, storedAbs)
		if err != nil {
			_ = os.Remove(storedAbs)
			return storedMediaFile{}, err
		}
	}

	return storedMediaFile{
		StoredPath:     storedRel,
		PreviewPath:    previewRel,
		ContentType:    contentType,
		SizeBytes:      written,
		Width:          width,
		Height:         height,
		ChecksumSHA256: hex.EncodeToString(hasher.Sum(nil)),
	}, nil
}

func (s *MediaAssetService) createPreview(
	ctx context.Context,
	assetID string,
	fileToken string,
	storedAbs string,
) (string, error) {
	format := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(s.Config.Preview.Format)), ".")
	if format == "jpeg" {
		format = "jpg"
	}
	if format == "" {
		return "", webapp.Internal("media asset preview format is empty", nil)
	}

	previewDirRel := path.Join("assets", assetID, mediaPreviewDirName(s.Config))
	previewDirAbs := filepath.Join(s.Config.RootDir, filepath.FromSlash(previewDirRel))
	if err := os.MkdirAll(previewDirAbs, 0o755); err != nil {
		return "", fmt.Errorf("create media asset preview directory: %w", err)
	}

	previewRel := path.Join(previewDirRel, fileToken+"."+format)
	previewAbs := filepath.Join(s.Config.RootDir, filepath.FromSlash(previewRel))
	thumbSize := fmt.Sprintf("%dx%d>", s.Config.Preview.Width, s.Config.Preview.Height)
	args := []string{
		storedAbs,
		"-auto-orient",
		"-thumbnail", thumbSize,
		"-strip",
	}
	if format == "jpg" {
		args = append(args, "-background", "white", "-alpha", "remove", "-alpha", "off")
	}
	args = append(args, "-quality", strconv.Itoa(s.Config.Preview.Quality), previewAbs)

	output, err := exec.CommandContext(ctx, s.Config.Preview.MagickPath, args...).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("generate media asset preview: %w: %s", err, strings.TrimSpace(string(output)))
	}

	return previewRel, nil
}

func (s *MediaAssetService) fetchRecord(ctx context.Context, id string) (*models.MediaAssetRecord, error) {
	if strings.TrimSpace(id) == "" {
		return nil, webapp.BadRequest("media asset id is required", nil)
	}

	record, err := webapp.FetchModel(
		ctx,
		s.DB,
		models.MediaAssetKey{ID: id},
		&models.MediaAssetRecord{},
	)
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("media asset not found", map[string]any{"id": id})
		}
		return nil, fmt.Errorf("fetch media asset %s: %w", id, err)
	}

	return record, nil
}

func (s *MediaAssetService) assetFromRecord(record *models.MediaAssetRecord) *models.MediaAsset {
	previewPath := mediaAssetStringValue(record.PreviewPath)
	metadata := record.Metadata
	if metadata == nil {
		metadata = make(map[string]any)
	}

	return &models.MediaAsset{
		ID:             record.ID,
		Name:           record.Name,
		Description:    record.Description,
		OriginalName:   record.OriginalName,
		StoredPath:     record.StoredPath,
		StoredURL:      s.publicURL(record.StoredPath),
		PreviewPath:    previewPath,
		PreviewURL:     s.publicURL(previewPath),
		ContentType:    record.ContentType,
		SizeBytes:      record.SizeBytes,
		Width:          record.Width,
		Height:         record.Height,
		ChecksumSHA256: record.ChecksumSHA256,
		Metadata:       metadata,
		IsActive:       record.IsActive,
		CreatedAt:      record.CreatedAt,
		UpdatedAt:      record.UpdatedAt,
	}
}

func (s *MediaAssetService) publicURL(relativePath string) string {
	if relativePath == "" || s.Config.PublicURLPrefix == "" {
		return ""
	}

	return strings.TrimRight(s.Config.PublicURLPrefix, "/") + "/" + strings.TrimLeft(relativePath, "/")
}

func (s *MediaAssetService) removeStoredFiles(paths ...string) {
	for _, relativePath := range paths {
		if relativePath == "" {
			continue
		}
		absPath := filepath.Join(s.Config.RootDir, filepath.FromSlash(relativePath))
		_ = os.Remove(absPath)
	}
}

func (s *MediaAssetService) validateContentType(contentType string) error {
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

func (s *MediaAssetService) requireReady() error {
	if s.Session == nil {
		return apperrors.SessionRequired()
	}
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}

func detectMediaAssetContentType(filePath string, declaredContentType string) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", fmt.Errorf("open media asset for content detection: %w", err)
	}
	defer file.Close()

	buf := make([]byte, 512)
	n, err := io.ReadFull(file, buf)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return "", fmt.Errorf("read media asset header: %w", err)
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

func mediaAssetImageSize(filePath string) (*int, *int) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, nil
	}
	defer file.Close()

	cfg, _, err := image.DecodeConfig(file)
	if err != nil {
		// The standard library does not decode WebP. Read bounded WebP
		// dimensions using the same container validator as photo composition.
		if _, err := file.Seek(0, io.SeekStart); err != nil {
			return nil, nil
		}
		data, err := io.ReadAll(io.LimitReader(file, photocompose.MaxFileBytes+1))
		if err != nil || int64(len(data)) > photocompose.MaxFileBytes {
			return nil, nil
		}
		width, height, err := photocompose.WebPSize(data)
		if err != nil {
			return nil, nil
		}
		return &width, &height
	}

	width := cfg.Width
	height := cfg.Height
	return &width, &height
}

func mediaAssetExtension(contentType string) string {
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

func randomMediaAssetID() (string, error) {
	buffer := make([]byte, 16)
	if _, err := rand.Read(buffer); err != nil {
		return "", fmt.Errorf("generate media asset id: %w", err)
	}

	return hex.EncodeToString(buffer), nil
}

func nullableMediaInt(value *int) any {
	if value == nil {
		return nil
	}

	return *value
}

func mediaAssetStringValue(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}

func copyMediaMetadata(metadata map[string]any) map[string]any {
	result := make(map[string]any, len(metadata))
	for key, value := range metadata {
		result[key] = value
	}

	return result
}

func mediaPreviewDirName(cfg config.ProductImagesConfig) string {
	if cfg.Preview.DirName == "" {
		return "preview"
	}

	return cfg.Preview.DirName
}
