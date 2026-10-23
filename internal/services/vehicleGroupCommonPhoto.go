package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/dronm/ds/v4"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

// Applicability only controls whether the outside-photo section is used. It
// never provides text to photo composition or removes a persisted photo.
func outsidePhotoApplicable(optionContext *models.VehicleGroupPhotoOptionContext) bool {
	if optionContext == nil {
		return false
	}
	if optionContext.FirstProductID != nil && *optionContext.FirstProductID > 0 {
		for _, option := range optionContext.Options {
			if option.Code == "silkscreen_windows" && slices.Contains(option.ProductIDs, *optionContext.FirstProductID) {
				return true
			}
		}
	}
	for _, option := range optionContext.SummaryOptions {
		value := strings.TrimSpace(option.Value)
		switch option.Code {
		case "rain_light_sensor":
			if value == "+" || value == "+ ДС" {
				return true
			}
		case "camera_count":
			if value != "" && value != "-" {
				return true
			}
		}
	}
	return false
}

func commonPhotoMeaning(slot string) (string, bool) {
	switch slot {
	case "options_external":
		return "", true
	case "glass_inside":
		return "R", true
	case "options_inside":
		return "O", true
	case "equipment_collage_1", "equipment_collage_2", "brand_properties":
		return "", true
	case "equipment_1", "equipment_2", "equipment_3", "equipment_4", "equipment_5", "equipment_6", "equipment_7", "equipment_8", "equipment_9", "equipment_10":
		return "equipment", true
	default:
		return "", false
	}
}

func editablePhotoMeaning(slot string) string {
	if slot == "main" {
		return "F"
	}
	meaning, _ := commonPhotoMeaning(slot)
	return meaning
}

func (s *VehicleGroupPhotoService) Common(ctx context.Context, input VehicleGroupPhotoScopeInput) (*models.VehicleGroupCommonPhotos, error) {
	if err := s.ready(); err != nil {
		return nil, err
	}
	groupID := input.GroupID
	if groupID <= 0 {
		return nil, webapp.BadRequest("vehicle group id is required", nil)
	}
	pool, id, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, err
	}
	defer s.DB.Release(pool, id)
	glassKind, err := resolvePhotoGlassKind(ctx, pool.Conn(), groupID, input.GlassKind)
	if err != nil {
		return nil, err
	}
	result := &models.VehicleGroupCommonPhotos{VehicleGroupID: groupID, GlassKind: glassKind, Photos: make([]models.VehicleGroupCommonPhoto, 0)}
	rows, err := pool.Conn().Query(ctx, `
		SELECT p.glass_kind, p.slot, p.media_asset_id, p.template_code, p.generated_at, p.source_item_id, p.logo, p.source_item_ids, p.settings,
			a.stored_path, COALESCE(NULLIF(a.preview_path, ''), a.stored_path),
			CASE WHEN template.code IS NULL THEN NULL ELSE to_jsonb(template) END
		FROM public.vehicle_group_common_photos p
		JOIN public.media_assets a ON a.id = p.media_asset_id
		LEFT JOIN public.media_bank_entries_list template ON template.code = p.template_code
		WHERE p.vehicle_group_id = $1 AND p.glass_kind = $2 ORDER BY p.slot
	`, groupID, glassKind)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var photo models.VehicleGroupCommonPhoto
		var stored, preview string
		var templateJSON, sourceIDs []byte
		if err := rows.Scan(&photo.GlassKind, &photo.Slot, &photo.MediaAssetID, &photo.TemplateCode, &photo.GeneratedAt, &photo.SourceItemID, &photo.Logo, &sourceIDs, &photo.Settings, &stored, &preview, &templateJSON); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(sourceIDs, &photo.SourceItemIDs); err != nil {
			return nil, err
		}
		photo.ImageURL, photo.PreviewURL = s.Assets.publicURL(stored), s.Assets.publicURL(preview)
		if len(templateJSON) > 0 {
			var template models.MediaBankEntryList
			if err := json.Unmarshal(templateJSON, &template); err != nil {
				return nil, fmt.Errorf("decode common photo template: %w", err)
			}
			bank := &MediaBankEntryService{Config: s.ImagesConfig}
			photo.Template = bank.toResponse(&template)
		}
		result.Photos = append(result.Photos, photo)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()
	result.OptionContext, err = loadPhotoOptionContext(ctx, pool.Conn(), groupID, glassKind)
	if err != nil {
		return nil, err
	}
	result.EquipmentLabels = result.OptionContext.EquipmentLabels
	if len(result.OptionContext.BrandProfiles) == 1 {
		selection := result.OptionContext.BrandProfiles[0].Selection
		result.BrandDefaults = &selection
	}
	for index := range result.Photos {
		photo := &result.Photos[index]
		photo.NeedsReview, photo.ReviewReasons = photoOptionReview(photo.Slot, photo.Settings, result.OptionContext)
	}
	return result, nil
}

func (s *VehicleGroupPhotoService) CommonProcess(ctx context.Context, input VehicleGroupEditablePhotoInput) (*models.VehicleGroupCommonPhotos, error) {
	if err := ValidatePhotoGlassKind(input.GlassKind); err != nil {
		closeEditablePhotoInputs(input)
		return nil, err
	}
	if _, common := commonPhotoMeaning(input.Slot); !common || input.VehicleID != 0 {
		closeEditablePhotoInputs(input)
		return nil, webapp.BadRequest("unknown common photo slot", nil)
	}
	input.Texts = []string{"", "", "", "", ""}
	if input.Slot == "options_external" {
		input.Labels = nil
	}
	if err := validateEditablePhotoProcessInput(input); err != nil {
		closeEditablePhotoInputs(input)
		return nil, err
	}
	if err := s.prepareExtendedCommonPhoto(ctx, &input); err != nil {
		closeEditablePhotoInputs(input)
		return nil, err
	}
	if err := s.processEditablePhoto(ctx, input); err != nil {
		return nil, err
	}
	return s.Common(ctx, VehicleGroupPhotoScopeInput{GroupID: input.GroupID, GlassKind: input.GlassKind})
}

func (s *VehicleGroupPhotoService) CommonDelete(ctx context.Context, input VehicleGroupEditablePhotoInput) (*models.VehicleGroupCommonPhotos, error) {
	if err := ValidatePhotoGlassKind(input.GlassKind); err != nil {
		return nil, err
	}
	if _, common := commonPhotoMeaning(input.Slot); !common || input.VehicleID != 0 {
		return nil, webapp.BadRequest("unknown common photo slot", nil)
	}
	if _, err := s.Common(ctx, VehicleGroupPhotoScopeInput{GroupID: input.GroupID, GlassKind: input.GlassKind}); err != nil {
		return nil, err
	}
	pool, id, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, err
	}
	var previousID string
	err = pool.Conn().QueryRow(ctx, `
		DELETE FROM public.vehicle_group_common_photos
		WHERE vehicle_group_id = $1 AND glass_kind = $2 AND slot = $3 RETURNING media_asset_id
	`, input.GroupID, input.GlassKind, input.Slot).Scan(&previousID)
	s.DB.Release(pool, id)
	if err != nil && !errors.Is(err, ds.ErrNoRows) {
		return nil, err
	}
	if previousID != "" {
		s.cleanupGeneratedPhotoAsset(previousID)
	}
	return s.Common(ctx, VehicleGroupPhotoScopeInput{GroupID: input.GroupID, GlassKind: input.GlassKind})
}
