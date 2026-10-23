package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/dronm/ds/v4"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/steklomarket/pkg/photoframe"
	"github.com/dronm/webapp"
)

type EditablePhotoComponent struct {
	SourceItemID int64
	Upload       MediaAssetUploadFileInput
	Framing      *photoframe.Framing
}

var equipmentFeatureLabels = []struct {
	Label string
	Codes []string
}{
	{"АНТЕННА", []string{"antenna", "era_glonass_antenna", "gps_antenna", "tv_antenna"}},
	{"ОБОГРЕВ КАМЕРЫ", []string{"camera_heat"}},
	{"ОБОГРЕВ ЩЁТОК", []string{"wiper_heat"}},
	{"ПОЛНЫЙ ОБОГРЕВ", []string{"full_heat_wire", "full_heat_film"}},
	{"МОЛДИНГ", []string{"moulding"}},
	{"ФУРНИТУРА", []string{"universal_mount", "additional_equipment", "encapsulation"}},
}

func equipmentLabels(features map[string]bool) []string {
	labels := make([]string, 0)
	for _, item := range equipmentFeatureLabels {
		for _, code := range item.Codes {
			if features[code] {
				labels = append(labels, item.Label)
				break
			}
		}
	}
	return labels
}

// Kept for callers that need the legacy equipment/default projection. Both values
// come from the same canonical context consumed by the Photo tab.
func loadCommonPhotoOptions(ctx context.Context, conn ds.Conn, groupID int, glassKind string) ([]string, *models.VehicleGroupBrandPhotoSelection, error) {
	optionContext, err := loadPhotoOptionContext(ctx, conn, groupID, glassKind)
	if err != nil {
		return nil, nil, err
	}
	var defaults *models.VehicleGroupBrandPhotoSelection
	if len(optionContext.BrandProfiles) == 1 {
		selection := optionContext.BrandProfiles[0].Selection
		defaults = &selection
	}
	return optionContext.EquipmentLabels, defaults, nil
}

func validatePhotoOptionContext(input *VehicleGroupEditablePhotoInput, optionContext *models.VehicleGroupPhotoOptionContext) error {
	if optionContext == nil || optionContext.ProductCount == 0 {
		return webapp.BadRequest("Сначала распределите товары в группу, чтобы определить опции фото.", nil)
	}
	signature := optionContext.Signature
	if input.OptionSignature != "" && input.OptionSignature != signature {
		return webapp.Conflict("Опции товаров изменились. Обновите вкладку «Фото» и повторите обработку.", nil)
	}
	input.OptionContextSignature = signature
	return nil
}

func savePhotoOptionDependency(input *VehicleGroupEditablePhotoInput, optionContext *models.VehicleGroupPhotoOptionContext) error {
	if input.Slot == "options_external" {
		input.Labels = nil
	}
	dependency := newPhotoOptionDependency(input.Slot, input.Labels, input.BrandSelection, optionContext)
	if equipmentPhotoSlot(input.Slot) {
		// Editable captions are presentation text, not catalogue option identities.
		// Preserve the option snapshot independently from the edited wording.
		dependency = newPhotoOptionDependency("options_inside", nil, nil, optionContext)
	}
	if dependency == nil {
		return nil
	}
	settings := make(map[string]json.RawMessage)
	if len(input.Settings) > 0 {
		if err := json.Unmarshal(input.Settings, &settings); err != nil {
			return fmt.Errorf("decode photo settings: %w", err)
		}
	}
	if settings == nil {
		settings = make(map[string]json.RawMessage)
	}
	if equipmentPhotoSlot(input.Slot) {
		settings["editable_captions"] = json.RawMessage("true")
	}
	if input.Slot == "options_external" {
		delete(settings, "labels")
		delete(settings, "outside_caption_codes")
		delete(settings, "editable_captions")
		settings["rendering_mode"] = json.RawMessage(`"logo_only"`)
	}
	encoded, err := json.Marshal(dependency)
	if err != nil {
		return err
	}
	settings["option_dependency"] = encoded
	input.Settings, err = json.Marshal(settings)
	return err
}

func (s *VehicleGroupPhotoService) prepareMainPhotoOptions(ctx context.Context, input *VehicleGroupEditablePhotoInput) error {
	pool, id, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return err
	}
	defer s.DB.Release(pool, id)
	optionContext, err := loadPhotoOptionContext(ctx, pool.Conn(), input.GroupID, input.GlassKind)
	if err != nil {
		return err
	}
	if err := validatePhotoOptionContext(input, optionContext); err != nil {
		return err
	}
	return savePhotoOptionDependency(input, optionContext)
}

// The owner group is already locked by saveEditablePhoto. Lock every currently
// distributed product and its option parameters before re-reading the context.
// NO KEY UPDATE conflicts with the product mutation APIs' FOR UPDATE locks but
// permits the FK KEY SHARE checks performed by product-offer synchronization.
func recheckPhotoOptions(ctx context.Context, tx ds.Tx, input VehicleGroupEditablePhotoInput) error {
	if input.OptionContextSignature == "" {
		return nil
	}
	for _, query := range []string{
		`SELECT binding.id FROM public.product_vehicle_groups binding
		 JOIN public.products p ON p.id = binding.product_id
		 WHERE binding.vehicle_group_id = $1 ORDER BY p.id,binding.id FOR NO KEY UPDATE OF binding,p`,
		`SELECT target.product_vehicle_group_id FROM public.product_vehicle_group_variants target
		 JOIN public.vehicle_group_variants variant ON variant.id = target.vehicle_group_variant_id
		 WHERE target.product_vehicle_group_id IN (SELECT id FROM public.product_vehicle_groups WHERE vehicle_group_id = $1)
		 ORDER BY target.product_vehicle_group_id,target.vehicle_group_variant_id FOR SHARE OF target,variant`,
		`SELECT target.product_vehicle_group_id FROM public.product_vehicle_group_bodies target
		 JOIN public.vehicle_group_bodies body ON body.id = target.vehicle_group_body_id
		 JOIN public.vehicle_group_variants variant ON variant.id = body.vehicle_group_variant_id
		 WHERE target.product_vehicle_group_id IN (SELECT id FROM public.product_vehicle_groups WHERE vehicle_group_id = $1)
		 ORDER BY target.product_vehicle_group_id,target.vehicle_group_body_id FOR SHARE OF target,body,variant`,
		`SELECT value.id FROM public.product_feature_parameter_values value
		 WHERE value.product_id IN (SELECT product_id FROM public.product_vehicle_groups WHERE vehicle_group_id = $1)
		 ORDER BY value.id FOR SHARE OF value`,
		`SELECT catalogue.id FROM public.glass_feature_parameter_values catalogue
		 WHERE catalogue.id IN (SELECT value.catalogue_value_id FROM public.product_feature_parameter_values value
		 JOIN public.product_vehicle_groups binding ON binding.product_id = value.product_id WHERE binding.vehicle_group_id = $1)
		 ORDER BY catalogue.id FOR SHARE OF catalogue`,
		`SELECT color.id FROM public.glass_colors color
		 WHERE color.id IN (SELECT p.glass_color_id FROM public.product_vehicle_groups binding
		 JOIN public.products p ON p.id = binding.product_id WHERE binding.vehicle_group_id = $1)
		 ORDER BY color.id FOR SHARE OF color`,
	} {
		rows, err := tx.Query(ctx, query, input.GroupID)
		if err != nil {
			return err
		}
		for rows.Next() {
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return err
		}
	}
	optionContext, err := loadPhotoOptionContext(ctx, tx, input.GroupID, input.GlassKind)
	if err != nil {
		return err
	}
	signature := optionContext.Signature
	if optionContext.ProductCount == 0 || signature != input.OptionContextSignature {
		return webapp.Conflict("Опции товаров изменились во время обработки. Обновите вкладку «Фото» и повторите обработку.", nil)
	}
	if needsReview, reasons := photoOptionReview(input.Slot, input.Settings, optionContext); needsReview {
		return webapp.Conflict("Выбранные опции фото больше не соответствуют товарам группы.", map[string]any{"review_reasons": reasons})
	}
	return nil
}

func closeEditablePhotoInputs(input VehicleGroupEditablePhotoInput) {
	if closer, ok := input.Upload.Reader.(io.Closer); ok {
		closer.Close()
	}
	for _, component := range input.Components {
		if closer, ok := component.Upload.Reader.(io.Closer); ok {
			closer.Close()
		}
	}
	if input.BankUpload != nil {
		input.BankUpload.Close()
	}
}

func (s *VehicleGroupPhotoService) prepareExtendedCommonPhoto(ctx context.Context, input *VehicleGroupEditablePhotoInput) error {
	if err := s.ready(); err != nil {
		return err
	}
	if input.Slot == "options_external" {
		input.Labels = nil
	}
	isCollage := strings.HasPrefix(input.Slot, "equipment_collage_")
	if !isCollage && len(input.Components) > 0 {
		return webapp.BadRequest("components are available only for collages", nil)
	}
	if !editablePhotoCaptions(input.Slot) && len(input.Labels) > 0 {
		return webapp.BadRequest("labels are available only for option and equipment photos", nil)
	}
	if input.Slot != "brand_properties" && input.BrandPhotoID != 0 {
		return webapp.BadRequest("brand source is available only for brand photos", nil)
	}
	if isCollage && (len(input.Components) < 1 || len(input.Components) > 4) {
		return webapp.BadRequest("Выберите от одного до четырёх фото для коллажа.", nil)
	}
	pool, id, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return err
	}
	defer s.DB.Release(pool, id)
	conn := pool.Conn()
	optionContext, err := loadPhotoOptionContext(ctx, conn, input.GroupID, input.GlassKind)
	if err != nil {
		return err
	}
	if err := validatePhotoOptionContext(input, optionContext); err != nil {
		return err
	}
	if editablePhotoCaptions(input.Slot) {
		input.Settings, _ = json.Marshal(map[string]any{"labels": input.Labels})
	}
	if isCollage {
		input.SourceSnapshots = make(map[int64]editablePhotoSource)
		for index := range input.Components {
			component := &input.Components[index]
			if component.SourceItemID == 0 {
				if component.Upload.Reader == nil {
					return webapp.BadRequest("Выберите исходное фото.", nil)
				}
				continue
			}
			if component.SourceItemID < 0 || component.Upload.Reader != nil {
				return webapp.BadRequest("Выберите файл или фото AGC.", nil)
			}
			if _, duplicate := input.SourceSnapshots[component.SourceItemID]; duplicate {
				return webapp.BadRequest("Одно фото AGC нельзя выбрать дважды для одного коллажа.", nil)
			}
			var snapshot editablePhotoSource
			var contentType string
			err = conn.QueryRow(ctx, `SELECT a.id, a.checksum_sha256, a.stored_path, a.content_type
				FROM public.vehicle_group_agc_carousel_items i JOIN public.vehicle_group_agc_carousels c ON c.id = i.carousel_id
				JOIN public.media_assets a ON a.id = i.media_asset_id
				WHERE i.id = $1 AND c.vehicle_group_id = $2 AND a.is_active
				AND (i.position >= 4 OR i.meaning_code IN ('A','OK','OSH','PO1','PO2','M1','M2','M3','F1','F2'))`, component.SourceItemID, input.GroupID).Scan(&snapshot.AssetID, &snapshot.Checksum, &snapshot.StoredPath, &contentType)
			if errors.Is(err, ds.ErrNoRows) {
				return webapp.BadRequest("Фото AGC для коллажа недоступно.", nil)
			}
			if err != nil {
				return err
			}
			filename, err := safeVehiclePhotoFile(s.ImagesConfig.RootDir, snapshot.StoredPath)
			if err != nil {
				return err
			}
			file, err := os.Open(filename)
			if err != nil {
				return err
			}
			component.Upload = MediaAssetUploadFileInput{Reader: file, FileName: filepath.Base(filename), ContentType: contentType}
			input.SourceSnapshots[component.SourceItemID] = snapshot
			input.SourceItemIDs = append(input.SourceItemIDs, component.SourceItemID)
		}
		input.Upload = input.Components[0].Upload
		input.Settings = json.RawMessage(`{"collage":true}`)
	}
	if input.Slot == "brand_properties" && input.BrandPhotoID == 0 {
		if input.BrandSelection == nil {
			return webapp.BadRequest("Выберите бренд и опции.", nil)
		}
		if err := validateBrandSelection(*input.BrandSelection); err != nil {
			return err
		}
		if !matchesPhotoBrandSelection(optionContext, *input.BrandSelection) {
			return webapp.BadRequest("Выбранное сочетание бренда и опций отсутствует у товаров группы.", nil)
		}
		input.Settings, _ = json.Marshal(map[string]any{"brand": input.BrandSelection})
	}
	if input.Slot == "brand_properties" && input.BrandPhotoID > 0 {
		if input.Upload.Reader != nil || input.SourceItemID != 0 {
			return webapp.BadRequest("Выберите файл или фото бренда из базы.", nil)
		}
		var snapshot editablePhotoSource
		var contentType string
		var selection models.VehicleGroupBrandPhotoSelection
		err = conn.QueryRow(ctx, `SELECT a.id, a.checksum_sha256, a.stored_path, a.content_type,
			p.product_brand_id, p.photo_color, p.is_acoustic, p.has_hud, p.has_full_heat_wire
			FROM public.product_brand_glass_photos p JOIN public.media_assets a ON a.id = p.media_asset_id
			WHERE p.id = $1 AND p.is_active AND a.is_active`, input.BrandPhotoID).Scan(&snapshot.AssetID, &snapshot.Checksum, &snapshot.StoredPath, &contentType, &selection.ProductBrandID, &selection.PhotoColor, &selection.IsAcoustic, &selection.HasHUD, &selection.HasFullHeatWire)
		if errors.Is(err, ds.ErrNoRows) {
			return webapp.BadRequest("Фото бренда для выбранных опций отсутствует или неактивно.", nil)
		}
		if err != nil {
			return err
		}
		if !matchesPhotoBrandSelection(optionContext, selection) {
			return webapp.BadRequest("Фото бренда не соответствует ни одному сочетанию опций товаров группы.", nil)
		}
		if input.BrandSelection != nil && *input.BrandSelection != selection {
			return webapp.BadRequest("Фото бренда не соответствует выбранным опциям.", nil)
		}
		input.BrandSelection = &selection
		filename, err := safeVehiclePhotoFile(s.ImagesConfig.RootDir, snapshot.StoredPath)
		if err != nil {
			return err
		}
		file, err := os.Open(filename)
		if err != nil {
			return err
		}
		input.BankSource, input.BankUpload = &snapshot, file
		input.Upload = MediaAssetUploadFileInput{Reader: file, FileName: filepath.Base(filename), ContentType: contentType}
		input.Settings, _ = json.Marshal(map[string]any{"brand": selection, "brand_photo_id": input.BrandPhotoID})
	}
	return savePhotoOptionDependency(input, optionContext)
}

func recheckExtendedPhotoSources(ctx context.Context, tx ds.Tx, input VehicleGroupEditablePhotoInput) error {
	for itemID, snapshot := range input.SourceSnapshots {
		var current editablePhotoSource
		err := tx.QueryRow(ctx, `SELECT a.id, a.checksum_sha256, a.stored_path
			FROM public.vehicle_group_agc_carousel_items i JOIN public.vehicle_group_agc_carousels c ON c.id = i.carousel_id
			JOIN public.media_assets a ON a.id = i.media_asset_id
			WHERE i.id = $1 AND c.vehicle_group_id = $2 AND a.is_active
			AND (i.position >= 4 OR i.meaning_code IN ('A','OK','OSH','PO1','PO2','M1','M2','M3','F1','F2'))
			FOR SHARE OF i,c,a`, itemID, input.GroupID).Scan(&current.AssetID, &current.Checksum, &current.StoredPath)
		if errors.Is(err, ds.ErrNoRows) || (err == nil && current != snapshot) {
			return webapp.BadRequest("Фото AGC изменилось во время обработки. Повторите обработку.", nil)
		}
		if err != nil {
			return err
		}
	}
	if input.BankSource != nil {
		var current editablePhotoSource
		var selection models.VehicleGroupBrandPhotoSelection
		err := tx.QueryRow(ctx, `SELECT a.id, a.checksum_sha256, a.stored_path,
			p.product_brand_id,p.photo_color,p.is_acoustic,p.has_hud,p.has_full_heat_wire
			FROM public.product_brand_glass_photos p JOIN public.media_assets a ON a.id = p.media_asset_id
			WHERE p.id = $1 AND p.is_active AND a.is_active FOR SHARE OF p,a`, input.BrandPhotoID).Scan(
			&current.AssetID, &current.Checksum, &current.StoredPath, &selection.ProductBrandID,
			&selection.PhotoColor, &selection.IsAcoustic, &selection.HasHUD, &selection.HasFullHeatWire)
		if errors.Is(err, ds.ErrNoRows) || (err == nil && (current != *input.BankSource || input.BrandSelection == nil || selection != *input.BrandSelection)) {
			return webapp.BadRequest("Фото бренда изменилось во время обработки. Повторите обработку.", nil)
		}
		if err != nil {
			return err
		}
	}

	return nil
}

func photoSourceIDsJSON(ids []int64) string {
	if ids == nil {
		return "[]"
	}
	value, _ := json.Marshal(ids)
	return string(value)
}
func photoSettingsJSON(settings json.RawMessage) string {
	if len(settings) == 0 {
		return "{}"
	}
	return string(settings)
}

// BrandPhotoFillInput links a previously uploaded asset to an exact combination.
// Filling an empty row never replaces another user's existing catalogue photo.
type BrandPhotoFillInput struct {
	models.VehicleGroupBrandPhotoSelection
	MediaAssetID string `json:"media_asset_id"`
}

func (s *ProductBrandGlassPhotoService) Lookup(ctx context.Context, selection models.VehicleGroupBrandPhotoSelection) (*models.ProductBrandGlassPhotoResponse, error) {
	if err := s.requireReady(); err != nil {
		return nil, err
	}
	if err := validateBrandSelection(selection); err != nil {
		return nil, err
	}
	pool, id, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, err
	}
	var photoID int
	err = pool.Conn().QueryRow(ctx, `SELECT id FROM public.product_brand_glass_photos WHERE product_brand_id=$1 AND photo_color=$2 AND is_acoustic=$3 AND has_hud=$4 AND has_full_heat_wire=$5`, selection.ProductBrandID, selection.PhotoColor, selection.IsAcoustic, selection.HasHUD, selection.HasFullHeatWire).Scan(&photoID)
	s.DB.Release(pool, id)
	if errors.Is(err, ds.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return s.Detail(ctx, photoID)
}
func (s *ProductBrandGlassPhotoService) Fill(ctx context.Context, input BrandPhotoFillInput) (*models.ProductBrandGlassPhotoResponse, error) {
	if err := s.requireReady(); err != nil {
		return nil, err
	}
	if err := validateBrandSelection(input.VehicleGroupBrandPhotoSelection); err != nil {
		return nil, err
	}
	assetID := strings.TrimSpace(input.MediaAssetID)
	if assetID == "" {
		return nil, webapp.BadRequest("Выберите фото для фотобанка.", nil)
	}
	if err := s.checkReferences(ctx, input.ProductBrandID, &assetID); err != nil {
		return nil, err
	}
	pool, id, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, err
	}
	var photoID int
	err = pool.Conn().QueryRow(ctx, `INSERT INTO public.product_brand_glass_photos(product_brand_id, photo_color, is_acoustic, has_hud, has_full_heat_wire, media_asset_id, is_active)
		VALUES ($1,$2,$3,$4,$5,$6,true)
		ON CONFLICT (product_brand_id, photo_color, is_acoustic, has_hud, has_full_heat_wire)
		DO UPDATE SET media_asset_id=EXCLUDED.media_asset_id, is_active=true
		WHERE product_brand_glass_photos.media_asset_id IS NULL RETURNING id`, input.ProductBrandID, input.PhotoColor, input.IsAcoustic, input.HasHUD, input.HasFullHeatWire, assetID).Scan(&photoID)
	s.DB.Release(pool, id)
	if errors.Is(err, ds.ErrNoRows) {
		return nil, webapp.Conflict("Фото для этих опций уже добавлено. Обновите выбор.", nil)
	}
	if err != nil {
		return nil, fmt.Errorf("fill brand photo: %w", err)
	}
	return s.Detail(ctx, photoID)
}
func validateBrandSelection(selection models.VehicleGroupBrandPhotoSelection) error {
	if selection.ProductBrandID <= 0 || !selection.PhotoColor.IsValid() {
		return webapp.BadRequest("Выберите бренд и цвет.", nil)
	}
	return nil
}

func brandPhotoColor(code string, athermal bool) models.PhotoColor {
	if athermal {
		return models.PhotoColorAthermal
	}
	switch strings.ToUpper(code) {
	case "BA", "BB", "BL", "BR", "BS", "BLUE":
		return models.PhotoColorBlue
	case "GA", "GB", "GC", "GN", "GR", "GS", "LG", "GREEN":
		return models.PhotoColorGreen
	case "GY", "YA", "YC", "YS", "GRAY":
		return models.PhotoColorGray
	case "BZ", "ZS", "BRONZE":
		return models.PhotoColorBronze
	case "CB", "CC", "CD", "CK", "ATHERMAL":
		return models.PhotoColorAthermal
	default:
		return models.PhotoColorClear
	}
}
