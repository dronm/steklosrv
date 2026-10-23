package services

import (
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
	"github.com/dronm/steklomarket/pkg/photoframe"
	"github.com/dronm/webapp"
	"log/slog"
)

type VehicleGroupEditablePhotoInput struct {
	GroupID                 int
	GlassKind               string
	VehicleSignature        string
	VehicleContextSignature string
	GlassCaptionContext     *string
	VehicleID               int
	Slot                    string
	Texts                   []string
	Logo                    bool
	// TemplateCode is resolved by the service, never selected by the client.
	TemplateCode    *string
	SourceItemID    int64
	Upload          MediaAssetUploadFileInput
	Components      []EditablePhotoComponent
	Labels          []string
	BrandPhotoID    int
	BrandSelection  *models.VehicleGroupBrandPhotoSelection
	OptionSignature string
	// OptionContextSignature is the server snapshot rechecked before publication.
	OptionContextSignature string
	Settings               json.RawMessage
	SourceItemIDs          []int64
	SourceSnapshots        map[int64]editablePhotoSource
	BankSource             *editablePhotoSource
	BankUpload             io.Closer
	Framing                *photoframe.Framing
}

func validateEditablePhotoInput(input VehicleGroupEditablePhotoInput) error {
	meaning, common := commonPhotoMeaning(input.Slot)
	if err := ValidatePhotoGlassKind(input.GlassKind); err != nil {
		return err
	}
	if input.GroupID <= 0 || (!common && input.VehicleID <= 0) || (common && input.VehicleID != 0) {
		return webapp.BadRequest("vehicle group and vehicle ids are required", nil)
	}
	if !common && input.Slot != "main" && input.Slot != "catalog" && input.Slot != "customer" {
		return webapp.BadRequest("unknown vehicle photo slot", nil)
	}
	if input.SourceItemID < 0 || (input.SourceItemID > 0 && input.Slot != "main" && (!common || meaning == "")) {
		return webapp.BadRequest("AGC source is not available for this photo slot", nil)
	}
	if input.TemplateCode != nil {
		if err := validateMediaBankCode(*input.TemplateCode, "template_code"); err != nil {
			return webapp.BadRequest("Некорректный код шаблона из фотобанка.", nil)
		}
	}
	if input.Slot != "customer" && input.Texts != nil {
		if len(input.Texts) != 5 && (input.Slot != "catalog" || len(input.Texts) != 3) {
			return webapp.BadRequest("five photo text fields are required", nil)
		}
		for _, value := range input.Texts {
			if utf8.RuneCountInString(value) > 4000 {
				return webapp.BadRequest("photo text is too long", nil)
			}
		}
	}
	if len(input.Labels) > 40 {
		return webapp.BadRequest("at most forty photo caption lines are allowed", nil)
	}
	if len(input.Labels) > 0 && !editablePhotoCaptions(input.Slot) {
		return webapp.BadRequest("labels are available only for option and equipment photos", nil)
	}
	for _, label := range input.Labels {
		if utf8.RuneCountInString(label) > 4000 {
			return webapp.BadRequest("photo caption is too long", nil)
		}
	}
	return nil
}

// The established storage shape has five strings. Catalogue photos expose
// only the three vehicle fields, in their own order, without changing that shape.
func normalizeEditablePhotoTexts(input *VehicleGroupEditablePhotoInput) {
	if input.Slot == "customer" {
		// Customer photos have no captions. Keep the established storage shape
		// while ignoring text submitted by older clients.
		input.Texts = []string{"", "", "", "", ""}
		return
	}
	if input.Slot != "catalog" {
		return
	}
	if len(input.Texts) == 3 {
		input.Texts = append(append([]string(nil), input.Texts...), "", "")
	} else if len(input.Texts) == 5 {
		// Older clients submitted the hidden main-photo defaults for this slot.
		input.Texts = []string{input.Texts[1], input.Texts[2], input.Texts[3], "", ""}
	}
}

func equipmentPhotoSlot(slot string) bool {
	return strings.HasPrefix(slot, "equipment_") && !strings.HasPrefix(slot, "equipment_collage_")
}

func editablePhotoCaptions(slot string) bool {
	return slot == "options_inside" || equipmentPhotoSlot(slot)
}

func editablePhotoRenderContent(input VehicleGroupEditablePhotoInput) (string, []string, []string) {
	switch input.Slot {
	case "main":
		return "main", input.Texts, nil
	case "catalog":
		return "catalog", input.Texts[:3], nil
	case "options_external":
		return "frame", nil, nil
	case "options_inside":
		return "options", nil, input.Labels
	default:
		if equipmentPhotoSlot(input.Slot) || len(input.Components) > 0 {
			return "equipment", nil, input.Labels
		}
		return "frame", nil, nil
	}
}

func editablePhotoNeedsRendering(input VehicleGroupEditablePhotoInput, template *editablePhotoTemplate) bool {
	if input.Slot == "options_external" {
		return template != nil
	}
	return template != nil || input.Slot == "catalog" || editablePhotoCaptions(input.Slot) || len(input.Components) > 0
}

func editablePhotoRenderRequest(input VehicleGroupEditablePhotoInput, sourcePath, templatePath string) photocompose.Request {
	mode, texts, labels := editablePhotoRenderContent(input)
	return photocompose.Request{Mode: mode, SourcePath: sourcePath, TemplatePath: templatePath, Texts: texts, Labels: labels}
}

func validateEditablePhotoProcessInput(input VehicleGroupEditablePhotoInput) error {
	if err := validateEditablePhotoInput(input); err != nil {
		return err
	}
	if input.Slot != "customer" && input.Texts == nil {
		return webapp.BadRequest("five photo text fields are required", nil)
	}
	return nil
}

func predefinedPhotoTemplate(slot string, logo bool) *string {
	code := ""
	if slot == "main" {
		code = "main_template"
	} else if logo {
		code = "logo_template"
	}
	if code == "" {
		return nil
	}
	return &code
}

func (s *VehicleGroupPhotoService) VehiclePhotos(ctx context.Context, input VehicleGroupPhotoScopeInput) (*models.VehicleGroupVehiclePhotos, error) {
	if err := s.ready(); err != nil {
		return nil, err
	}
	groupID := input.GroupID
	result := &models.VehicleGroupVehiclePhotos{VehicleGroupID: groupID, GlassKinds: photoGlassKinds(), Photos: make([]models.VehicleGroupVehiclePhoto, 0), AllSourceItemIDs: make([]int64, 0)}
	pool, id, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, err
	}
	defer s.DB.Release(pool, id)
	conn, err := pool.Conn().Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer conn.Rollback(ctx)
	if err := lockPhotoVariantSources(ctx, conn); err != nil {
		return nil, err
	}
	result.GlassKind, err = resolvePhotoGlassKind(ctx, conn, groupID, input.GlassKind)
	if err != nil {
		return nil, err
	}
	result.Vehicles, err = ensurePhotoVariants(ctx, conn, groupID, result.GlassKind)
	if err != nil {
		return nil, err
	}
	result.ArchivedVehicles, err = loadArchivedPhotoVariants(ctx, conn, groupID, result.GlassKind)
	if err != nil {
		return nil, err
	}
	result.ArchivedPhotos = make([]models.VehicleGroupVehiclePhoto, 0)
	visible := make(map[int]bool, len(result.Vehicles))
	for _, vehicle := range result.Vehicles {
		visible[vehicle.ID] = true
	}
	err = conn.QueryRow(ctx, `
		SELECT g.article_num,
			CASE WHEN g.brand_default_name = 'rus' THEN b.name_rus ELSE b.name END,
			COALESCE(kind.photo_caption, '')
		FROM public.vehicle_groups g
		JOIN public.vehicle_models m ON m.id = g.vehicle_model_id
		JOIN public.vehicle_brands b ON b.id = m.vehicle_brand_id
		LEFT JOIN public.product_kinds AS kind ON kind.code = $2
		WHERE g.id = $1`, groupID, result.GlassKind).Scan(&result.Article, &result.Brand, &result.GlassCaption)
	if err != nil {
		return nil, err
	}
	rows, err := conn.Query(ctx, `
		SELECT p.photo_variant_id, p.slot, p.media_asset_id, p.texts, p.template_code, p.generated_at, p.source_item_id, p.logo, p.settings,
			a.stored_path, COALESCE(NULLIF(a.preview_path, ''), a.stored_path),
			CASE WHEN template.code IS NULL THEN NULL ELSE to_jsonb(template) END
		FROM public.vehicle_group_vehicle_photos p
		JOIN public.vehicle_group_photo_variants AS variant ON variant.id = p.photo_variant_id AND variant.vehicle_group_id = p.vehicle_group_id
		JOIN public.media_assets a ON a.id = p.media_asset_id
		LEFT JOIN public.media_bank_entries_list template ON template.code = p.template_code
		WHERE p.vehicle_group_id = $1 AND variant.glass_kind = $2
		ORDER BY p.photo_variant_id, p.slot`, groupID, result.GlassKind)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var p models.VehicleGroupVehiclePhoto
		var stored, preview string
		var texts, templateJSON []byte
		if err := rows.Scan(&p.VehicleID, &p.Slot, &p.MediaAssetID, &texts, &p.TemplateCode, &p.GeneratedAt, &p.SourceItemID, &p.Logo, &p.Settings, &stored, &preview, &templateJSON); err != nil {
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
		if visible[p.VehicleID] {
			result.Photos = append(result.Photos, p)
		} else {
			result.ArchivedPhotos = append(result.ArchivedPhotos, p)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()
	optionContext, err := loadPhotoOptionContext(ctx, conn, groupID, result.GlassKind)
	if err != nil {
		return nil, err
	}
	for index := range result.Photos {
		photo := &result.Photos[index]
		photo.NeedsReview, photo.ReviewReasons = photoOptionReview(photo.Slot, photo.Settings, optionContext)
		vehicle, err := findPhotoVariant(result.Vehicles, photo.VehicleID)
		if err != nil {
			return nil, err
		}
		photo.ReviewReasons = append(photo.ReviewReasons, photoVehicleReview(photo.Slot, photo.Settings, vehicle.Signature, result.GlassCaption)...)
		photo.NeedsReview = len(photo.ReviewReasons) > 0
	}
	result.AllSourceItemIDs, err = loadAllPhotoSourceItemIDs(ctx, conn, groupID)
	if err != nil {
		return nil, err
	}
	if err := conn.Commit(ctx); err != nil {
		return nil, err
	}
	return result, nil
}

type editablePhotoTemplate struct {
	Code        string
	AssetID     string
	Checksum    string
	StoredPath  string
	ContentType string
	LocalPath   string
}

type editablePhotoSource struct {
	AssetID    string
	Checksum   string
	StoredPath string
}

// VehicleProcess snapshots inputs before deterministic local composition. A
// previous persisted photo is replaced only after rendering and validation pass.
func (s *VehicleGroupPhotoService) VehicleProcess(ctx context.Context, input VehicleGroupEditablePhotoInput) (*models.VehicleGroupVehiclePhotos, error) {
	if _, common := commonPhotoMeaning(input.Slot); common {
		if closer, ok := input.Upload.Reader.(io.Closer); ok {
			closer.Close()
		}
		return nil, webapp.BadRequest("common photos use the group-level endpoint", nil)
	}
	if err := s.processEditablePhoto(ctx, input); err != nil {
		return nil, err
	}
	return s.VehiclePhotos(ctx, VehicleGroupPhotoScopeInput{GroupID: input.GroupID, GlassKind: input.GlassKind})
}

func (s *VehicleGroupPhotoService) processEditablePhoto(ctx context.Context, input VehicleGroupEditablePhotoInput) error {
	defer closeEditablePhotoInputs(input)
	if err := s.ready(); err != nil {
		return err
	}
	input.TemplateCode = predefinedPhotoTemplate(input.Slot, input.Logo)
	if input.Slot == "main" {
		input.Logo = false
	}
	normalizeEditablePhotoTexts(&input)
	if err := validateEditablePhotoProcessInput(input); err != nil {
		return err
	}
	if input.Slot == "main" {
		if err := s.prepareMainPhotoOptions(ctx, &input); err != nil {
			return err
		}
	}
	if _, common := commonPhotoMeaning(input.Slot); !common {
		if err := s.prepareVehiclePhotoSnapshot(ctx, &input); err != nil {
			return err
		}
	}
	template, err := s.resolveEditablePhotoTemplate(ctx, input.TemplateCode)
	if err != nil {
		return err
	}
	work, err := os.MkdirTemp("", "steklo-photo-inputs-*")
	if err != nil {
		return fmt.Errorf("create photo snapshot directory: %w", err)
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
			return editablePhotoTemplateUnavailable(template.Code)
		}
		templatePath = filepath.Join(work, "template")
		digest, err := snapshotPhotoInput(ctx, file, templatePath, limit)
		file.Close()
		if err != nil {
			return err
		}
		if !strings.EqualFold(digest, template.Checksum) {
			return webapp.BadRequest("Файл шаблона изменился. Обновите фотобанк и повторите обработку.", nil)
		}
	}
	source, err := s.prepareEditablePhotoSource(ctx, &input)
	if err != nil {
		return err
	}
	if closer, ok := input.Upload.Reader.(io.Closer); ok {
		defer closer.Close()
	}
	if input.Upload.Reader == nil {
		return webapp.BadRequest("Выберите исходное фото.", nil)
	}
	metadata := map[string]any{"origin": "vehicle_group_vehicle_photo", "vehicle_group_id": input.GroupID, "vehicle_id": input.VehicleID, "glass_kind": input.GlassKind, "processing": "original"}
	if _, common := commonPhotoMeaning(input.Slot); common {
		metadata["origin"], metadata["vehicle_group_id"], metadata["slot"] = "vehicle_group_common_photo", input.GroupID, input.Slot
		delete(metadata, "vehicle_id")
	}
	if source != nil {
		metadata["source_item_id"], metadata["source_media_asset_id"] = input.SourceItemID, source.AssetID
	}
	// Snapshot and frame every source, even when text/logo composition is disabled.
	sourcePath := filepath.Join(work, "source")
	digest, err := snapshotPhotoInput(ctx, input.Upload.Reader, sourcePath, limit)
	if err != nil {
		return err
	}
	expectedSource := source
	if expectedSource == nil {
		expectedSource = input.BankSource
	}
	if expectedSource == nil && len(input.Components) > 0 {
		if snapshot, exists := input.SourceSnapshots[input.Components[0].SourceItemID]; exists {
			expectedSource = &snapshot
		}
	}
	if expectedSource != nil && !strings.EqualFold(digest, expectedSource.Checksum) {
		return webapp.BadRequest("Исходное фото изменилось. Загрузите его заново и повторите обработку.", nil)
	}
	framing := sourceFraming(input.Framing, expectedSource != nil)
	if len(input.Components) > 0 {
		framing = sourceFraming(input.Components[0].Framing, input.Components[0].SourceItemID > 0)
	}
	sourceFormat, err := s.sourcePhotoFormat(input.Slot)
	if err != nil {
		return err
	}
	framed, err := s.framePhotoWithFormat(ctx, sourcePath, framing, sourceFormat)
	if err != nil {
		return err
	}
	framedPath := filepath.Join(work, "framed-source.webp")
	if err := os.WriteFile(framedPath, framed.Data, 0o600); err != nil {
		return err
	}
	rawPaths := []string{sourcePath}
	if editablePhotoNeedsRendering(input, template) {
		rendering := s.ImagesConfig.VehicleGroupPhotos.PhotoRendering
		timeout, err := rendering.TimeoutDuration()
		if err != nil {
			return fmt.Errorf("configure vehicle group photo rendering: %w", err)
		}
		magick := rendering.MagickPath
		if magick == "" {
			magick = s.ImagesConfig.Preview.MagickPath
		}
		renderer, err := photocompose.New(photocompose.Config{PythonPath: rendering.PythonPath, ScriptsDir: rendering.ScriptsDir, MagickPath: magick, Timeout: timeout})
		if err != nil {
			return err
		}
		request := editablePhotoRenderRequest(input, framedPath, templatePath)
		request.PreserveFraming = input.Slot == "main"
		mode := request.Mode
		if mode == "main" {
			request.LayoutPath = rendering.MainLayoutPath
		} else if mode == "frame" {
			request.LayoutPath = rendering.CarLayoutPath
		}
		if mode == "equipment" {
			request.SourcePaths = []string{framedPath}
			extraComponents := input.Components
			if len(extraComponents) > 0 {
				extraComponents = extraComponents[1:]
			}
			for index, component := range extraComponents {
				componentPath := filepath.Join(work, fmt.Sprintf("source-%d", index+1))
				digest, err := snapshotPhotoInput(ctx, component.Upload.Reader, componentPath, limit)
				if err != nil {
					return err
				}
				if snapshot, exists := input.SourceSnapshots[component.SourceItemID]; exists && digest != snapshot.Checksum {
					return webapp.BadRequest("Фото AGC изменилось. Повторите обработку.", nil)
				}
				rawPaths = append(rawPaths, componentPath)
				componentFraming := sourceFraming(component.Framing, component.SourceItemID > 0)
				framedComponent, err := s.framePhoto(ctx, componentPath, componentFraming)
				if err != nil {
					return err
				}
				componentFramedPath := componentPath + ".webp"
				if err := os.WriteFile(componentFramedPath, framedComponent.Data, 0o600); err != nil {
					return err
				}
				request.SourcePaths = append(request.SourcePaths, componentFramedPath)
			}
		}
		result, err := renderer.Render(ctx, request)
		if err != nil {
			if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
				return err
			}
			return editablePhotoRenderError(err)
		}
		framed = &photoframe.Result{Data: result.Data, Width: result.Width, Height: result.Height}
		format := s.photoOutputFormat()
		if result.Width != format.Width || result.Height != format.Height {
			// Fit the completed composition as a whole; never crop its text or logo.
			framed, err = s.normalizePhotoBytes(ctx, work, result.Data)
			if err != nil {
				return err
			}
		}
		metadata["processing"], metadata["render_mode"] = "python_"+mode, mode
		if template != nil {
			metadata["template_code"], metadata["template_media_asset_id"], metadata["template_checksum_sha256"] = template.Code, template.AssetID, template.Checksum
		}
	} else {
		metadata["processing"] = "framed"
	}
	originalInput := input
	input.Upload = framedUpload(input.Upload, framed)
	metadata["source_checksum_sha256"] = digest
	metadata["render_width"], metadata["render_height"], metadata["framing"] = framed.Width, framed.Height, framing
	metadata["source_frame_format"] = sourceFormat
	originalIDs, originalURLs := make([]string, 0), make([]string, 0)
	createdOriginalIDs := make([]string, 0)
	originalsPublished := false
	defer func() {
		if !originalsPublished {
			for _, id := range createdOriginalIDs {
				s.cleanupGeneratedPhotoAsset(id)
			}
		}
	}()
	for index, filename := range rawPaths {
		var originalID, originalURL string
		if len(input.Components) > 0 {
			if snapshot, exists := input.SourceSnapshots[input.Components[index].SourceItemID]; exists {
				originalID, originalURL = snapshot.AssetID, s.Assets.publicURL(snapshot.StoredPath)
			}
		} else if expectedSource != nil {
			originalID, originalURL = expectedSource.AssetID, s.Assets.publicURL(expectedSource.StoredPath)
		}
		if originalID == "" {
			// Retain the original upload for future edits; the final result is separate.
			originalID, originalURL, err = s.savePhotoOriginal(ctx, filename, originalInput, index)
			if err != nil {
				return err
			}
			createdOriginalIDs = append(createdOriginalIDs, originalID)
		}
		originalIDs, originalURLs = append(originalIDs, originalID), append(originalURLs, originalURL)
	}
	if err := framedPhotoSettings(&input, framing, s.photoOutputFormat(), sourceFormat, originalIDs, originalURLs); err != nil {
		return err
	}
	metadata["original_media_asset_ids"] = originalIDs
	input.Upload.Name = fmt.Sprintf("Vehicle %d %s", input.VehicleID, input.Slot)
	if _, common := commonPhotoMeaning(input.Slot); common {
		input.Upload.Name = fmt.Sprintf("Vehicle group %d %s", input.GroupID, input.Slot)
	}
	input.Upload.IsActive, input.Upload.Metadata = true, metadata
	asset, err := s.Assets.UploadFile(ctx, input.Upload)
	if err != nil {
		return err
	}
	previousID, err := s.saveEditablePhoto(ctx, input, asset.ID, template, source)
	if err != nil {
		s.cleanupGeneratedPhotoAsset(asset.ID)
		return err
	}
	originalsPublished = true
	if previousID != "" {
		s.cleanupGeneratedPhotoAsset(previousID)
	}
	return nil
}

func editablePhotoRenderError(err error) error {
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
	slog.Warn("vehicle group photo composition failed", "error", err)
	return webapp.BadRequest(message, nil)
}

// Cleanup must still run when the rendering/request context has expired.
func (s *VehicleGroupPhotoService) cleanupGeneratedPhotoAsset(id string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	s.tryDeleteGeneratedAsset(ctx, id)
}

func snapshotPhotoInput(ctx context.Context, reader io.Reader, filename string, limit int64) (string, error) {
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
func (s *VehicleGroupPhotoService) prepareEditablePhotoSource(ctx context.Context, input *VehicleGroupEditablePhotoInput) (*editablePhotoSource, error) {
	pool, id, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, err
	}
	defer s.DB.Release(pool, id)
	if _, common := commonPhotoMeaning(input.Slot); common {
		var groupID int
		err = pool.Conn().QueryRow(ctx, `SELECT id FROM public.vehicle_groups WHERE id = $1`, input.GroupID).Scan(&groupID)
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("vehicle group not found", nil)
		}
		if err != nil {
			return nil, err
		}
	} else if input.VehicleContextSignature == "" {
		return nil, webapp.BadRequest("vehicle photo context is required", nil)
	}
	if input.BankSource != nil {
		return nil, nil
	}
	if len(input.Components) > 0 {
		return nil, nil
	}
	if input.SourceItemID == 0 {
		return nil, nil
	}
	if input.Upload.Reader != nil {
		return nil, webapp.BadRequest("choose either a file or an AGC photo", nil)
	}
	var source editablePhotoSource
	var contentType string
	err = pool.Conn().QueryRow(ctx, `
		SELECT a.id, a.checksum_sha256, a.stored_path, a.content_type FROM public.vehicle_group_agc_carousel_items i
		JOIN public.vehicle_group_agc_carousels c ON c.id = i.carousel_id
		JOIN public.media_assets a ON a.id = i.media_asset_id
		WHERE i.id = $1 AND c.vehicle_group_id = $2 AND (i.meaning_code = $3 OR ($3 = 'equipment' AND (i.position >= 4 OR i.meaning_code IN ('A', 'OK', 'OSH', 'PO1', 'PO2', 'M1', 'M2', 'M3', 'F1', 'F2')))) AND a.is_active`, input.SourceItemID, input.GroupID, editablePhotoMeaning(input.Slot)).Scan(&source.AssetID, &source.Checksum, &source.StoredPath, &contentType)
	if errors.Is(err, ds.ErrNoRows) {
		return nil, webapp.BadRequest("Фото AGC недоступно или его обозначение изменилось. Выберите актуальное фото.", nil)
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

func (s *VehicleGroupPhotoService) saveEditablePhoto(ctx context.Context, input VehicleGroupEditablePhotoInput, assetID string, template *editablePhotoTemplate, source *editablePhotoSource) (string, error) {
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
	// The source lock also serializes distribution/product changes. Take it
	// before owner rows and avoid acquiring distribution advisories afterward.
	// Source invalidation locks are taken before owner rows, matching the BEFORE
	// STATEMENT source triggers. A concurrent Bodies change commits after this
	// photo or is reconciled before its signature is checked.
	if err := lockPhotoVariantSources(ctx, tx); err != nil {
		return "", err
	}
	_, common := commonPhotoMeaning(input.Slot)
	if err := lockPhotoOriginals(ctx, tx, input.Settings); err != nil {
		return "", err
	}
	if !common {
		vehicles, err := ensurePhotoVariants(ctx, tx, input.GroupID, input.GlassKind)
		if err != nil {
			return "", err
		}
		vehicle, err := findPhotoVariant(vehicles, input.VehicleID)
		if err != nil {
			return "", err
		}
		if vehicle.Signature != input.VehicleContextSignature {
			return "", webapp.Conflict("Автомобиль изменился во время обработки. Обновите вкладку и повторите обработку.", nil)
		}
		if err := recheckMainPhotoCaption(ctx, tx, input); err != nil {
			return "", err
		}
	}
	var groupID int
	err = tx.QueryRow(ctx, `SELECT id FROM public.vehicle_groups WHERE id = $1 FOR UPDATE`, input.GroupID).Scan(&groupID)
	if errors.Is(err, ds.ErrNoRows) {
		return "", webapp.NotFound("vehicle group not found", nil)
	}
	if err != nil {
		return "", err
	}
	if template != nil {
		var current editablePhotoTemplate
		var active, assetActive bool
		err = tx.QueryRow(ctx, `
			SELECT e.media_asset_id, a.checksum_sha256, a.stored_path, e.is_active, a.is_active, a.content_type
			FROM public.media_bank_entries e JOIN public.media_assets a ON a.id = e.media_asset_id
			WHERE e.code = $1 FOR SHARE OF e, a`, template.Code).Scan(&current.AssetID, &current.Checksum, &current.StoredPath, &active, &assetActive, &current.ContentType)
		if errors.Is(err, ds.ErrNoRows) || (err == nil && (!active || !assetActive)) {
			return "", editablePhotoTemplateUnavailable(template.Code)
		}
		if err != nil {
			return "", err
		}
		if current.AssetID != template.AssetID || current.Checksum != template.Checksum || current.StoredPath != template.StoredPath || current.ContentType != template.ContentType {
			return "", webapp.BadRequest("Шаблон изменился во время обработки. Повторите обработку с актуальным шаблоном.", nil)
		}
	}
	if source != nil {
		var current editablePhotoSource
		err = tx.QueryRow(ctx, `
			SELECT a.id, a.checksum_sha256, a.stored_path
			FROM public.vehicle_group_agc_carousel_items i
			JOIN public.vehicle_group_agc_carousels c ON c.id = i.carousel_id
			JOIN public.media_assets a ON a.id = i.media_asset_id
			WHERE i.id = $1 AND c.vehicle_group_id = $2 AND (i.meaning_code = $3 OR ($3 = 'equipment' AND (i.position >= 4 OR i.meaning_code IN ('A', 'OK', 'OSH', 'PO1', 'PO2', 'M1', 'M2', 'M3', 'F1', 'F2')))) AND a.is_active
			FOR SHARE OF i, c, a`, input.SourceItemID, input.GroupID, editablePhotoMeaning(input.Slot)).Scan(&current.AssetID, &current.Checksum, &current.StoredPath)
		if errors.Is(err, ds.ErrNoRows) || (err == nil && current != *source) {
			return "", webapp.BadRequest("Фото AGC изменилось во время обработки. Загрузите его заново и повторите обработку.", nil)
		}
		if err != nil {
			return "", err
		}
	}
	if err := recheckExtendedPhotoSources(ctx, tx, input); err != nil {
		return "", err
	}
	if err := recheckPhotoOptions(ctx, tx, input); err != nil {
		return "", err
	}
	var previousID string
	if common {
		err = tx.QueryRow(ctx, `SELECT media_asset_id FROM public.vehicle_group_common_photos WHERE vehicle_group_id = $1 AND glass_kind = $2 AND slot = $3`, input.GroupID, input.GlassKind, input.Slot).Scan(&previousID)
	} else {
		err = tx.QueryRow(ctx, `SELECT media_asset_id FROM public.vehicle_group_vehicle_photos WHERE vehicle_group_id = $1 AND photo_variant_id = $2 AND slot = $3`, input.GroupID, input.VehicleID, input.Slot).Scan(&previousID)
	}
	if err != nil && !errors.Is(err, ds.ErrNoRows) {
		return "", err
	}
	texts, err := json.Marshal(input.Texts)
	if err != nil {
		return "", err
	}
	var sourceItemID *int64
	if source != nil {
		sourceItemID = &input.SourceItemID
	}
	if common {
		_, err = tx.Exec(ctx, `
			INSERT INTO public.vehicle_group_common_photos(vehicle_group_id, glass_kind, slot, media_asset_id, template_code, source_item_id, logo, source_item_ids, settings)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8::jsonb, $9::jsonb)
			ON CONFLICT (vehicle_group_id, glass_kind, slot) DO UPDATE SET
				media_asset_id = EXCLUDED.media_asset_id, template_code = EXCLUDED.template_code,
				source_item_id = EXCLUDED.source_item_id, logo = EXCLUDED.logo, source_item_ids = EXCLUDED.source_item_ids, settings = EXCLUDED.settings, generated_at = now()
		`, input.GroupID, input.GlassKind, input.Slot, assetID, input.TemplateCode, sourceItemID, input.Logo, photoSourceIDsJSON(input.SourceItemIDs), photoSettingsJSON(input.Settings))
	} else {
		_, err = tx.Exec(ctx, `
		INSERT INTO public.vehicle_group_vehicle_photos (vehicle_group_id, photo_variant_id, slot, media_asset_id, texts, template_code, source_item_id, logo, settings)
		VALUES ($1, $2, $3, $4, $5::jsonb, $6, $7, $8, $9::jsonb)
		ON CONFLICT (vehicle_group_id, photo_variant_id, slot) DO UPDATE SET
			media_asset_id = EXCLUDED.media_asset_id, texts = EXCLUDED.texts,
			template_code = EXCLUDED.template_code, source_item_id = EXCLUDED.source_item_id,
			logo = EXCLUDED.logo, settings = EXCLUDED.settings, generated_at = now()`, input.GroupID, input.VehicleID, input.Slot, assetID, string(texts), input.TemplateCode, sourceItemID, input.Logo, photoSettingsJSON(input.Settings))
	}
	if err != nil {
		return "", err
	}
	if err := tx.Commit(ctx); err != nil {
		return "", err
	}
	return previousID, nil
}

func (s *VehicleGroupPhotoService) resolveEditablePhotoTemplate(ctx context.Context, code *string) (*editablePhotoTemplate, error) {
	if code == nil {
		return nil, nil
	}
	pool, id, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, err
	}
	defer s.DB.Release(pool, id)
	template := &editablePhotoTemplate{Code: *code}
	err = pool.Conn().QueryRow(ctx, `
		SELECT e.media_asset_id, a.checksum_sha256, a.stored_path, a.content_type
		FROM public.media_bank_entries e JOIN public.media_assets a ON a.id = e.media_asset_id
		WHERE e.code = $1 AND e.is_active AND a.is_active`, *code).Scan(&template.AssetID, &template.Checksum, &template.StoredPath, &template.ContentType)
	if errors.Is(err, ds.ErrNoRows) {
		return nil, editablePhotoTemplateUnavailable(*code)
	}
	if err != nil {
		return nil, err
	}
	if err := validateEditablePhotoTemplateContentType(template.ContentType); err != nil {
		return nil, err
	}
	template.LocalPath, err = safeVehiclePhotoFile(s.ImagesConfig.RootDir, template.StoredPath)
	if err != nil {
		return nil, err
	}
	return template, nil
}

func validateEditablePhotoTemplateContentType(contentType string) error {
	value, _, err := mime.ParseMediaType(strings.TrimSpace(contentType))
	if err == nil {
		switch strings.ToLower(value) {
		case "image/png", "image/jpeg", "image/webp", "image/gif":
			return nil
		}
	}
	return webapp.BadRequest("Шаблон из фотобанка должен быть изображением PNG, JPEG, WebP или GIF.", nil)
}

func editablePhotoTemplateUnavailable(code string) error {
	return webapp.BadRequest(fmt.Sprintf("Изображение «%s» из фотобанка недоступно. Проверьте наличие файла и активность записи.", code), map[string]any{"template_code": code})
}

func (s *VehicleGroupPhotoService) VehicleDelete(ctx context.Context, input VehicleGroupEditablePhotoInput) (*models.VehicleGroupVehiclePhotos, error) {
	if _, common := commonPhotoMeaning(input.Slot); common {
		return nil, webapp.BadRequest("common photos use the group-level endpoint", nil)
	}
	if err := s.ready(); err != nil {
		return nil, err
	}
	if err := validateEditablePhotoInput(input); err != nil {
		return nil, err
	}
	pool, id, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, err
	}
	var previousID string
	err = pool.Conn().QueryRow(ctx, `
 DELETE FROM public.vehicle_group_vehicle_photos AS photo
 USING public.vehicle_group_photo_variants AS variant
 WHERE photo.vehicle_group_id = $1 AND photo.photo_variant_id = $2 AND photo.slot = $3
	AND variant.vehicle_group_id = photo.vehicle_group_id AND variant.id = photo.photo_variant_id AND variant.glass_kind = $4
 RETURNING photo.media_asset_id`, input.GroupID, input.VehicleID, input.Slot, input.GlassKind).Scan(&previousID)
	s.DB.Release(pool, id)
	if err != nil && !errors.Is(err, ds.ErrNoRows) {
		return nil, err
	}
	if previousID != "" {
		s.tryDeleteGeneratedAsset(ctx, previousID)
	}
	return s.VehiclePhotos(ctx, VehicleGroupPhotoScopeInput{GroupID: input.GroupID, GlassKind: input.GlassKind})
}
