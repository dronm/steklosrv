package services

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/dronm/ds/v4"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/steklomarket/pkg/photocompose"
	"github.com/dronm/webapp"
	"log/slog"
)

type VehicleGroupSubgroupPhotoInput struct {
	GroupID      int
	VariantID    int
	Slot         string
	Texts        []string
	TemplateCode *string
	SourceItemID int64
	Upload       MediaAssetUploadFileInput
}

func validateSubgroupPhotoInput(input VehicleGroupSubgroupPhotoInput) error {
	if input.GroupID <= 0 || input.VariantID <= 0 {
		return webapp.BadRequest("vehicle group and subgroup ids are required", nil)
	}
	if input.Slot != "main" && input.Slot != "catalog" && input.Slot != "customer" {
		return webapp.BadRequest("unknown subgroup photo slot", nil)
	}
	if input.SourceItemID < 0 || (input.SourceItemID > 0 && input.Slot != "main") {
		return webapp.BadRequest("front source is only available for the main photo", nil)
	}
	if input.TemplateCode != nil {
		if err := validateMediaBankCode(*input.TemplateCode, "template_code"); err != nil {
			return webapp.BadRequest("Некорректный код шаблона из фотобанка.", nil)
		}
	}
	if input.Texts != nil {
		if len(input.Texts) != 5 {
			return webapp.BadRequest("five photo text fields are required", nil)
		}
		for _, value := range input.Texts {
			if utf8.RuneCountInString(value) > 4000 {
				return webapp.BadRequest("photo text is too long", nil)
			}
		}
	}
	return nil
}

func validateSubgroupPhotoProcessInput(input VehicleGroupSubgroupPhotoInput) error {
	if err := validateSubgroupPhotoInput(input); err != nil {
		return err
	}
	if input.Texts == nil {
		return webapp.BadRequest("five photo text fields are required", nil)
	}
	if input.Slot == "main" && input.TemplateCode == nil {
		return webapp.BadRequest("Выберите шаблон главного фото из фотобанка.", nil)
	}
	return nil
}

func (s *VehicleGroupPhotoService) Subgroups(ctx context.Context, groupID int) (*models.VehicleGroupSubgroupPhotos, error) {
	if err := s.ready(); err != nil {
		return nil, err
	}
	glass := &VehicleGroupGlassService{DB: s.DB, Session: s.Session}
	hierarchy, err := glass.Context(ctx, groupID)
	if err != nil {
		return nil, err
	}
	result := &models.VehicleGroupSubgroupPhotos{Variants: hierarchy.Variants, Photos: make([]models.VehicleGroupSubgroupPhoto, 0)}
	pool, id, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, err
	}
	defer s.DB.Release(pool, id)
	conn := pool.Conn()
	err = conn.QueryRow(ctx, `
		SELECT g.article_num,
			CASE WHEN g.brand_default_name = 'rus' THEN b.name_rus ELSE b.name END,
			trim(concat_ws(' ', NULLIF(b.name_rus, ''), NULLIF(m.name_rus, '')))
		FROM public.vehicle_groups g
		JOIN public.vehicle_models m ON m.id = g.vehicle_model_id
		JOIN public.vehicle_brands b ON b.id = m.vehicle_brand_id
		WHERE g.id = $1`, groupID).Scan(&result.Article, &result.Brand, &result.RussianName)
	if err != nil {
		return nil, err
	}
	rows, err := conn.Query(ctx, `
		SELECT p.vehicle_group_variant_id, p.slot, p.media_asset_id, p.texts, p.template_code, p.generated_at,
			a.stored_path, COALESCE(NULLIF(a.preview_path, ''), a.stored_path),
			CASE WHEN template.code IS NULL THEN NULL ELSE to_jsonb(template) END
		FROM public.vehicle_group_subgroup_photos p
		JOIN public.vehicle_group_variants v ON v.id = p.vehicle_group_variant_id
		JOIN public.media_assets a ON a.id = p.media_asset_id
		LEFT JOIN public.media_bank_entries_list template ON template.code = p.template_code
		WHERE v.vehicle_group_id = $1 ORDER BY v.id, p.slot`, groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var p models.VehicleGroupSubgroupPhoto
		var stored, preview string
		var texts, templateJSON []byte
		if err := rows.Scan(&p.VariantID, &p.Slot, &p.MediaAssetID, &texts, &p.TemplateCode, &p.GeneratedAt, &stored, &preview, &templateJSON); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(texts, &p.Texts); err != nil {
			return nil, err
		}
		p.ImageURL, p.PreviewURL = s.Assets.publicURL(stored), s.Assets.publicURL(preview)
		if len(templateJSON) > 0 {
			var template models.MediaBankEntryList
			if err := json.Unmarshal(templateJSON, &template); err != nil {
				return nil, err
			}
			bank := &MediaBankEntryService{Config: s.ImagesConfig}
			p.Template = bank.toResponse(&template)
		}
		result.Photos = append(result.Photos, p)
	}
	return result, rows.Err()
}

type subgroupPhotoTemplate struct {
	Code        string
	AssetID     string
	Checksum    string
	StoredPath  string
	ContentType string
	LocalPath   string
}

type subgroupPhotoSource struct {
	AssetID    string
	Checksum   string
	StoredPath string
}

// SubgroupProcess snapshots inputs before deterministic local composition. A
// previous persisted photo is replaced only after rendering and validation pass.
func (s *VehicleGroupPhotoService) SubgroupProcess(ctx context.Context, input VehicleGroupSubgroupPhotoInput) (*models.VehicleGroupSubgroupPhotos, error) {
	if closer, ok := input.Upload.Reader.(io.Closer); ok {
		defer closer.Close()
	}
	if err := s.ready(); err != nil {
		return nil, err
	}
	input.TemplateCode = normalizeSubgroupPhotoTemplateCode(input.TemplateCode)
	if err := validateSubgroupPhotoProcessInput(input); err != nil {
		return nil, err
	}
	template, err := s.resolveSubgroupPhotoTemplate(ctx, input.TemplateCode)
	if err != nil {
		return nil, err
	}
	work, err := os.MkdirTemp("", "steklo-subgroup-inputs-*")
	if err != nil {
		return nil, fmt.Errorf("create photo snapshot directory: %w", err)
	}
	defer os.RemoveAll(work)
	limit := s.ImagesConfig.MaxFileSize
	if limit <= 0 || limit > photocompose.MaxFileBytes {
		limit = photocompose.MaxFileBytes
	}
	// Snapshot the selected template before reading a possibly slow upload.
	var templatePath string
	if template != nil {
		file, err := os.Open(template.LocalPath)
		if err != nil {
			return nil, subgroupPhotoTemplateUnavailable(template.Code)
		}
		templatePath = filepath.Join(work, "template")
		digest, err := snapshotSubgroupPhoto(ctx, file, templatePath, limit)
		file.Close()
		if err != nil {
			return nil, err
		}
		if !strings.EqualFold(digest, template.Checksum) {
			return nil, webapp.BadRequest("Файл шаблона изменился. Обновите фотобанк и повторите обработку.", nil)
		}
	}
	source, err := s.prepareSubgroupPhotoSource(ctx, &input)
	if err != nil {
		return nil, err
	}
	if closer, ok := input.Upload.Reader.(io.Closer); ok {
		defer closer.Close()
	}
	if input.Upload.Reader == nil {
		return nil, webapp.BadRequest("Выберите исходное фото.", nil)
	}
	metadata := map[string]any{"origin": "vehicle_group_subgroup_photo", "variant_id": input.VariantID, "processing": "original"}
	if template != nil {
		sourcePath := filepath.Join(work, "source")
		digest, err := snapshotSubgroupPhoto(ctx, input.Upload.Reader, sourcePath, limit)
		if err != nil {
			return nil, err
		}
		if source != nil && !strings.EqualFold(digest, source.Checksum) {
			return nil, webapp.BadRequest("Исходное фото F изменилось. Загрузите его заново и повторите обработку.", nil)
		}
		rendering := s.ImagesConfig.VehicleGroupPhotos.SubgroupRendering
		timeout, err := rendering.TimeoutDuration()
		if err != nil {
			return nil, fmt.Errorf("configure subgroup rendering: %w", err)
		}
		magick := rendering.MagickPath
		if magick == "" {
			magick = s.ImagesConfig.Preview.MagickPath
		}
		renderer, err := photocompose.New(photocompose.Config{PythonPath: rendering.PythonPath, ScriptsDir: rendering.ScriptsDir, MagickPath: magick, Timeout: timeout})
		if err != nil {
			return nil, err
		}
		mode, layout := "frame", rendering.CarLayoutPath
		if input.Slot == "main" {
			mode, layout = "main", rendering.MainLayoutPath
		}
		result, err := renderer.Render(ctx, photocompose.Request{Mode: mode, SourcePath: sourcePath, TemplatePath: templatePath, Texts: input.Texts, LayoutPath: layout})
		if err != nil {
			if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
				return nil, err
			}
			return nil, subgroupPhotoRenderError(err)
		}
		input.Upload.Reader = bytes.NewReader(result.Data)
		input.Upload.FileName = fmt.Sprintf("subgroup-%d-%s.webp", input.VariantID, input.Slot)
		input.Upload.ContentType, input.Upload.SizeBytes = "image/webp", int64(len(result.Data))
		metadata["processing"], metadata["render_mode"] = "python_"+mode, mode
		metadata["template_code"], metadata["template_media_asset_id"], metadata["template_checksum_sha256"] = template.Code, template.AssetID, template.Checksum
		metadata["source_checksum_sha256"] = digest
		metadata["render_width"], metadata["render_height"] = result.Width, result.Height
		if source != nil {
			metadata["source_item_id"], metadata["source_media_asset_id"] = input.SourceItemID, source.AssetID
		}
	}
	input.Upload.Name = fmt.Sprintf("Subgroup %d %s", input.VariantID, input.Slot)
	input.Upload.IsActive, input.Upload.Metadata = true, metadata
	asset, err := s.Assets.UploadFile(ctx, input.Upload)
	if err != nil {
		return nil, err
	}
	previousID, err := s.saveSubgroupPhoto(ctx, input, asset.ID, template, source)
	if err != nil {
		s.cleanupSubgroupPhotoAsset(asset.ID)
		return nil, err
	}
	if previousID != "" {
		s.cleanupSubgroupPhotoAsset(previousID)
	}
	return s.Subgroups(ctx, input.GroupID)
}

func subgroupPhotoRenderError(err error) error {
	message := "Не удалось обработать фото. Проверьте исходное изображение, шаблон и настройки обработки."
	var diagnostic *photocompose.RenderError
	if errors.As(err, &diagnostic) {
		switch diagnostic.Code {
		case "TEMPLATE_OPAQUE":
			message = "Шаблон авто должен иметь прозрачную область для фото. Выберите прозрачный шаблон PNG или WebP из фотобанка."
		case "MAIN_TEMPLATE_SIZE":
			message = "Шаблон главного фото должен иметь размер 1200 × 1600 пикселей. Выберите подготовленный шаблон из фотобанка."
		case "SUBJECT_NOT_FOUND":
			message = "На исходном изображении не найдено стекло. Выберите другое фото стекла с видимым объектом."
		case "SOURCE_TRANSPARENT":
			message = "Исходное фото полностью прозрачное. Выберите изображение с видимым объектом."
		case "TEXT_OVERFLOW":
			message = "Текст не помещается в шаблон главного фото. Сократите текст в соответствующем поле."
		case "INVALID_IMAGE":
			message = "Не удалось прочитать исходное фото или шаблон. Выберите исправное изображение PNG, JPEG, WebP или GIF."
		case "RENDER_UNAVAILABLE":
			message = "Обработка фото недоступна. Проверьте установку Python, ImageMagick и файлов шаблонов на сервере."
		}
	}
	slog.Warn("subgroup photo composition failed", "error", err)
	return webapp.BadRequest(message, nil)
}

// Cleanup must still run when the rendering/request context has expired.
func (s *VehicleGroupPhotoService) cleanupSubgroupPhotoAsset(id string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	s.tryDeleteGeneratedAsset(ctx, id)
}

func snapshotSubgroupPhoto(ctx context.Context, reader io.Reader, filename string, limit int64) (string, error) {
	file, err := os.OpenFile(filename, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return "", err
	}
	hasher := sha256.New()
	bounded := io.LimitReader(reader, limit+1)
	buffer := make([]byte, 32<<10)
	var count int64
	for {
		if err = ctx.Err(); err != nil {
			break
		}
		var n int
		n, err = bounded.Read(buffer)
		if n > 0 {
			count += int64(n)
			if count > limit {
				err = webapp.BadRequest("Изображение превышает допустимый размер.", nil)
				break
			}
			if _, writeErr := io.MultiWriter(file, hasher).Write(buffer[:n]); writeErr != nil {
				err = writeErr
				break
			}
		}
		if errors.Is(err, io.EOF) {
			err = nil
			break
		}
		if err != nil {
			break
		}
	}
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return "", err
	}
	if count == 0 {
		return "", webapp.BadRequest("Исходное изображение пустое.", nil)
	}
	return hex.EncodeToString(hasher.Sum(nil)), nil
}

// Release the database connection before UploadFile, which uses its own connection.
func (s *VehicleGroupPhotoService) prepareSubgroupPhotoSource(ctx context.Context, input *VehicleGroupSubgroupPhotoInput) (*subgroupPhotoSource, error) {
	pool, id, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, err
	}
	defer s.DB.Release(pool, id)
	var variantID int
	err = pool.Conn().QueryRow(ctx, `SELECT id FROM public.vehicle_group_variants WHERE id = $1 AND vehicle_group_id = $2`, input.VariantID, input.GroupID).Scan(&variantID)
	if errors.Is(err, ds.ErrNoRows) {
		return nil, webapp.NotFound("subgroup not found in this vehicle group", nil)
	}
	if err != nil {
		return nil, err
	}
	if input.SourceItemID == 0 {
		return nil, nil
	}
	if input.Upload.Reader != nil {
		return nil, webapp.BadRequest("choose either a file or a front photo", nil)
	}
	var source subgroupPhotoSource
	var contentType string
	err = pool.Conn().QueryRow(ctx, `
		SELECT a.id, a.checksum_sha256, a.stored_path, a.content_type FROM public.vehicle_group_agc_carousel_items i
		JOIN public.vehicle_group_agc_carousels c ON c.id = i.carousel_id
		JOIN public.media_assets a ON a.id = i.media_asset_id
		WHERE i.id = $1 AND c.vehicle_group_id = $2 AND i.meaning_code = 'F' AND a.is_active`, input.SourceItemID, input.GroupID).Scan(&source.AssetID, &source.Checksum, &source.StoredPath, &contentType)
	if errors.Is(err, ds.ErrNoRows) {
		return nil, webapp.BadRequest("front photo is no longer available; reload F", nil)
	}
	if err != nil {
		return nil, err
	}
	filename, err := safeVehiclePhotoFile(s.ImagesConfig.RootDir, source.StoredPath)
	if err != nil {
		return nil, err
	}
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	input.Upload.Reader, input.Upload.FileName, input.Upload.ContentType = file, filepath.Base(filename), contentType
	return &source, nil
}

func (s *VehicleGroupPhotoService) saveSubgroupPhoto(ctx context.Context, input VehicleGroupSubgroupPhotoInput, assetID string, template *subgroupPhotoTemplate, source *subgroupPhotoSource) (string, error) {
	pool, id, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return "", err
	}
	defer s.DB.Release(pool, id)
	tx, err := pool.Conn().Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)
	// Recheck ownership after upload and serialize replacements for this subgroup.
	var variantID int
	err = tx.QueryRow(ctx, `SELECT id FROM public.vehicle_group_variants WHERE id = $1 AND vehicle_group_id = $2 FOR UPDATE`, input.VariantID, input.GroupID).Scan(&variantID)
	if errors.Is(err, ds.ErrNoRows) {
		return "", webapp.NotFound("subgroup not found in this vehicle group", nil)
	}
	if err != nil {
		return "", err
	}
	if template != nil {
		var current subgroupPhotoTemplate
		var active, assetActive bool
		err = tx.QueryRow(ctx, `
			SELECT e.media_asset_id, a.checksum_sha256, a.stored_path, e.is_active, a.is_active, a.content_type
			FROM public.media_bank_entries e JOIN public.media_assets a ON a.id = e.media_asset_id
			WHERE e.code = $1 FOR SHARE OF e, a`, template.Code).Scan(&current.AssetID, &current.Checksum, &current.StoredPath, &active, &assetActive, &current.ContentType)
		if errors.Is(err, ds.ErrNoRows) || (err == nil && (!active || !assetActive)) {
			return "", subgroupPhotoTemplateUnavailable(template.Code)
		}
		if err != nil {
			return "", err
		}
		if current.AssetID != template.AssetID || current.Checksum != template.Checksum || current.StoredPath != template.StoredPath || current.ContentType != template.ContentType {
			return "", webapp.BadRequest("Шаблон изменился во время обработки. Повторите обработку с актуальным шаблоном.", nil)
		}
	}
	if source != nil {
		var current subgroupPhotoSource
		err = tx.QueryRow(ctx, `
			SELECT a.id, a.checksum_sha256, a.stored_path
			FROM public.vehicle_group_agc_carousel_items i
			JOIN public.vehicle_group_agc_carousels c ON c.id = i.carousel_id
			JOIN public.media_assets a ON a.id = i.media_asset_id
			WHERE i.id = $1 AND c.vehicle_group_id = $2 AND i.meaning_code = 'F' AND a.is_active
			FOR SHARE OF i, c, a`, input.SourceItemID, input.GroupID).Scan(&current.AssetID, &current.Checksum, &current.StoredPath)
		if errors.Is(err, ds.ErrNoRows) || (err == nil && current != *source) {
			return "", webapp.BadRequest("Фото F изменилось во время обработки. Загрузите его заново и повторите обработку.", nil)
		}
		if err != nil {
			return "", err
		}
	}
	var previousID string
	err = tx.QueryRow(ctx, `SELECT media_asset_id FROM public.vehicle_group_subgroup_photos WHERE vehicle_group_variant_id = $1 AND slot = $2`, input.VariantID, input.Slot).Scan(&previousID)
	if err != nil && !errors.Is(err, ds.ErrNoRows) {
		return "", err
	}
	texts, err := json.Marshal(input.Texts)
	if err != nil {
		return "", err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO public.vehicle_group_subgroup_photos (vehicle_group_variant_id, slot, media_asset_id, texts, template_code)
		VALUES ($1, $2, $3, $4::jsonb, $5)
		ON CONFLICT (vehicle_group_variant_id, slot) DO UPDATE SET
			media_asset_id = EXCLUDED.media_asset_id, texts = EXCLUDED.texts,
			template_code = EXCLUDED.template_code, generated_at = now()`, input.VariantID, input.Slot, assetID, string(texts), input.TemplateCode)
	if err != nil {
		return "", err
	}
	if err := tx.Commit(ctx); err != nil {
		return "", err
	}
	return previousID, nil
}

func normalizeSubgroupPhotoTemplateCode(code *string) *string {
	if code == nil {
		return nil
	}
	value := strings.TrimSpace(*code)
	if value == "" {
		return nil
	}
	return &value
}

func (s *VehicleGroupPhotoService) resolveSubgroupPhotoTemplate(ctx context.Context, code *string) (*subgroupPhotoTemplate, error) {
	if code == nil {
		return nil, nil
	}
	pool, id, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, err
	}
	defer s.DB.Release(pool, id)
	template := &subgroupPhotoTemplate{Code: *code}
	err = pool.Conn().QueryRow(ctx, `
		SELECT e.media_asset_id, a.checksum_sha256, a.stored_path, a.content_type
		FROM public.media_bank_entries e JOIN public.media_assets a ON a.id = e.media_asset_id
		WHERE e.code = $1 AND e.is_active AND a.is_active`, *code).Scan(&template.AssetID, &template.Checksum, &template.StoredPath, &template.ContentType)
	if errors.Is(err, ds.ErrNoRows) {
		return nil, subgroupPhotoTemplateUnavailable(*code)
	}
	if err != nil {
		return nil, err
	}
	if err := validateSubgroupPhotoTemplateContentType(template.ContentType); err != nil {
		return nil, err
	}
	template.LocalPath, err = safeVehiclePhotoFile(s.ImagesConfig.RootDir, template.StoredPath)
	if err != nil {
		return nil, err
	}
	return template, nil
}

func validateSubgroupPhotoTemplateContentType(contentType string) error {
	value, _, err := mime.ParseMediaType(strings.TrimSpace(contentType))
	if err == nil {
		switch strings.ToLower(value) {
		case "image/png", "image/jpeg", "image/webp", "image/gif":
			return nil
		}
	}
	return webapp.BadRequest("Шаблон из фотобанка должен быть изображением PNG, JPEG, WebP или GIF.", nil)
}

func subgroupPhotoTemplateUnavailable(code string) error {
	return webapp.BadRequest("Выбранный шаблон из фотобанка недоступен. Выберите другое активное изображение.", map[string]any{"template_code": code})
}

func (s *VehicleGroupPhotoService) SubgroupDelete(ctx context.Context, input VehicleGroupSubgroupPhotoInput) (*models.VehicleGroupSubgroupPhotos, error) {
	if err := s.ready(); err != nil {
		return nil, err
	}
	if err := validateSubgroupPhotoInput(input); err != nil {
		return nil, err
	}
	pool, id, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, err
	}
	var previousID string
	err = pool.Conn().QueryRow(ctx, `
		DELETE FROM public.vehicle_group_subgroup_photos p USING public.vehicle_group_variants v
		WHERE p.vehicle_group_variant_id = v.id AND v.vehicle_group_id = $1
			AND v.id = $2 AND p.slot = $3 RETURNING p.media_asset_id`, input.GroupID, input.VariantID, input.Slot).Scan(&previousID)
	s.DB.Release(pool, id)
	if err != nil && !errors.Is(err, ds.ErrNoRows) {
		return nil, err
	}
	if previousID != "" {
		s.tryDeleteGeneratedAsset(ctx, previousID)
	}
	return s.Subgroups(ctx, input.GroupID)
}
