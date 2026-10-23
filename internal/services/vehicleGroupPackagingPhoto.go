package services

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/dronm/ds/v4"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/steklomarket/pkg/photocompose"
	"github.com/dronm/webapp"
)

type photoTransactionStarter interface {
	Begin(context.Context) (ds.Tx, error)
}

func (s *VehicleGroupPhotoService) savePhotoSettings(ctx context.Context, conn photoTransactionStarter, input models.VehicleGroupPhotoSettingsRequest) error {
	tx, err := conn.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var groupID int
	if err := tx.QueryRow(ctx, `SELECT id FROM public.vehicle_groups WHERE id = $1 FOR UPDATE`, input.VehicleGroupID).Scan(&groupID); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO public.vehicle_group_photo_settings(vehicle_group_id, logo)
		VALUES ($1, $2::boolean)
		ON CONFLICT (vehicle_group_id) DO UPDATE SET
			logo = EXCLUDED.logo
	`, input.VehicleGroupID, input.Logo)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

type packagingPhotoInputs struct {
	Source   editablePhotoTemplate
	Template editablePhotoTemplate
}

func generatedGroupPhoto(kind string) bool {
	return kind == "agc_certificate" || kind == "framed_photo_bank"
}

func (s *VehicleGroupPhotoService) composePackagingPhoto(ctx context.Context, groupID int, source vehiclePhotoBankSource) (MediaAssetUploadFileInput, *packagingPhotoInputs, error) {
	var upload MediaAssetUploadFileInput
	template, err := s.resolveEditablePhotoTemplate(ctx, predefinedPhotoTemplate("packaging", true))
	if err != nil {
		return upload, nil, err
	}
	if template == nil {
		return upload, nil, editablePhotoTemplateUnavailable("logo_template")
	}
	photo, err := s.resolveEditablePhotoTemplate(ctx, &source.Code)
	if err != nil {
		return upload, nil, err
	}
	if photo.AssetID != source.AssetID || photo.StoredPath != source.StoredPath {
		return upload, nil, webapp.BadRequest("Фото упаковки изменилось. Повторите загрузку.", nil)
	}
	work, err := os.MkdirTemp("", "steklo-packaging-inputs-*")
	if err != nil {
		return upload, nil, err
	}
	defer os.RemoveAll(work)
	paths := []string{filepath.Join(work, "source"), filepath.Join(work, "template")}
	limit := s.ImagesConfig.MaxFileSize
	if limit <= 0 || limit > photocompose.MaxFileBytes {
		limit = photocompose.MaxFileBytes
	}
	for index, entry := range []*editablePhotoTemplate{photo, template} {
		file, err := os.Open(entry.LocalPath)
		if err != nil {
			return upload, nil, editablePhotoTemplateUnavailable(entry.Code)
		}
		digest, err := snapshotPhotoInput(ctx, file, paths[index], limit)
		file.Close()
		if err != nil {
			return upload, nil, err
		}
		if !strings.EqualFold(digest, entry.Checksum) {
			return upload, nil, webapp.BadRequest("Изображение из фотобанка изменилось. Повторите загрузку.", nil)
		}
	}
	rendering := s.ImagesConfig.VehicleGroupPhotos.PhotoRendering
	timeout, err := rendering.TimeoutDuration()
	if err != nil {
		return upload, nil, err
	}
	magick := rendering.MagickPath
	if magick == "" {
		magick = s.ImagesConfig.Preview.MagickPath
	}
	renderer, err := photocompose.New(photocompose.Config{
		PythonPath: rendering.PythonPath, ScriptsDir: rendering.ScriptsDir,
		MagickPath: magick, Timeout: timeout,
	})
	if err != nil {
		return upload, nil, err
	}
	result, err := renderer.Render(ctx, photocompose.Request{
		Mode: "frame", SourcePath: paths[0], TemplatePath: paths[1], LayoutPath: rendering.CarLayoutPath,
	})
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return upload, nil, err
		}
		return upload, nil, editablePhotoRenderError(err)
	}
	upload = MediaAssetUploadFileInput{
		Name: fmt.Sprintf("Packaging for vehicle group %d", groupID), IsActive: true,
		FileName: "packaging.webp", ContentType: "image/webp",
		SizeBytes: int64(len(result.Data)), Reader: bytes.NewReader(result.Data),
		Metadata: map[string]any{
			"origin": "vehicle_group_photo", "slot": "packaging", "vehicle_group_id": groupID,
			"processing": "python_frame", "render_mode": "frame", "bank_code": source.Code,
			"source_media_asset_id": photo.AssetID, "source_checksum_sha256": photo.Checksum,
			"template_code": template.Code, "template_media_asset_id": template.AssetID,
			"template_checksum_sha256": template.Checksum,
			"render_width":             result.Width, "render_height": result.Height,
		},
	}
	upload, err = s.normalizeGroupPhotoUpload(ctx, upload)
	if err != nil {
		return upload, nil, err
	}
	return upload, &packagingPhotoInputs{Source: *photo, Template: *template}, nil
}

func (s *VehicleGroupPhotoService) verifyPackagingInputs(ctx context.Context, tx ds.Tx, inputs *packagingPhotoInputs) error {
	for _, expected := range []editablePhotoTemplate{inputs.Source, inputs.Template} {
		var current editablePhotoTemplate
		var active bool
		err := tx.QueryRow(ctx, `
			SELECT e.media_asset_id, a.checksum_sha256, a.stored_path, a.content_type,
				e.is_active AND a.is_active
			FROM public.media_bank_entries e JOIN public.media_assets a ON a.id = e.media_asset_id
			WHERE e.code = $1 FOR SHARE OF e, a`, expected.Code).Scan(
			&current.AssetID, &current.Checksum, &current.StoredPath, &current.ContentType, &active)
		if errors.Is(err, ds.ErrNoRows) || (err == nil && (!active ||
			current.AssetID != expected.AssetID || current.Checksum != expected.Checksum ||
			current.StoredPath != expected.StoredPath || current.ContentType != expected.ContentType)) {
			return webapp.BadRequest("Фото или шаблон упаковки изменились во время обработки. Повторите загрузку.", nil)
		}
		if err != nil {
			return err
		}
	}
	return nil
}
