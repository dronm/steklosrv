package services

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/dronm/ds/v4"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

type VehicleGroupPhotoScopeInput struct {
	GroupID   int
	GlassKind string
}

func photoGlassKinds() []models.VehicleGroupPhotoGlassKind {
	return []models.VehicleGroupPhotoGlassKind{
		{Code: "windshield", Name: "Ветровые"},
		{Code: "rear_glass", Name: "Задние"},
		{Code: "side_glass", Name: "Боковые"},
		{Code: "other", Name: "Прочие"},
	}
}

func ValidatePhotoGlassKind(kind string) error {
	switch kind {
	case "windshield", "rear_glass", "side_glass", "other":
		return nil
	default:
		return webapp.BadRequest("glass_kind must be windshield, rear_glass, side_glass or other", nil)
	}
}

func resolvePhotoGlassKind(ctx context.Context, queryer vehicleGroupAnalogueQueryer, groupID int, requested string) (string, error) {
	if groupID <= 0 {
		return "", webapp.BadRequest("vehicle group id is required", nil)
	}
	if requested != "" {
		if err := ValidatePhotoGlassKind(requested); err != nil {
			return "", err
		}
	}
	var selected string
	err := queryer.QueryRow(ctx, `
		SELECT COALESCE(settings.selected_glass_kind, 'windshield')
		FROM public.vehicle_groups AS vehicle_group
		LEFT JOIN public.vehicle_group_photo_settings AS settings
			ON settings.vehicle_group_id = vehicle_group.id
		WHERE vehicle_group.id = $1
	`, groupID).Scan(&selected)
	if errors.Is(err, ds.ErrNoRows) {
		return "", webapp.NotFound("vehicle group not found", nil)
	}
	if err != nil {
		return "", err
	}
	if requested != "" {
		return requested, nil
	}
	return selected, ValidatePhotoGlassKind(selected)
}

func (s *VehicleGroupPhotoService) VehicleSettings(ctx context.Context, input VehicleGroupPhotoScopeInput) (*models.VehicleGroupVehiclePhotos, error) {
	if err := s.ready(); err != nil {
		return nil, err
	}
	if err := ValidatePhotoGlassKind(input.GlassKind); err != nil {
		return nil, err
	}
	pool, id, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, err
	}
	if _, err := resolvePhotoGlassKind(ctx, pool.Conn(), input.GroupID, input.GlassKind); err != nil {
		s.DB.Release(pool, id)
		return nil, err
	}
	_, err = pool.Conn().Exec(ctx, `
		INSERT INTO public.vehicle_group_photo_settings(vehicle_group_id, selected_glass_kind)
		VALUES ($1, $2)
		ON CONFLICT (vehicle_group_id) DO UPDATE SET selected_glass_kind = EXCLUDED.selected_glass_kind
	`, input.GroupID, input.GlassKind)
	s.DB.Release(pool, id)
	if err != nil {
		return nil, err
	}
	return s.VehiclePhotos(ctx, input)
}

func (s *VehicleGroupPhotoService) VehicleRecalculate(ctx context.Context, input VehicleGroupPhotoScopeInput) (*models.VehicleGroupVehiclePhotos, error) {
	if err := s.ready(); err != nil {
		return nil, err
	}
	if err := ValidatePhotoGlassKind(input.GlassKind); err != nil {
		return nil, err
	}
	pool, id, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, err
	}
	tx, err := pool.Conn().Begin(ctx)
	if err != nil {
		s.DB.Release(pool, id)
		return nil, err
	}
	if err := lockPhotoVariantSources(ctx, tx); err != nil {
		tx.Rollback(ctx)
		s.DB.Release(pool, id)
		return nil, err
	}
	_, err = tx.Exec(ctx, `DELETE FROM public.vehicle_group_photo_variant_sync WHERE vehicle_group_id = $1 AND glass_kind = $2`, input.GroupID, input.GlassKind)
	if err == nil {
		_, err = ensurePhotoVariants(ctx, tx, input.GroupID, input.GlassKind)
	}
	if err == nil {
		err = tx.Commit(ctx)
	} else {
		tx.Rollback(ctx)
	}
	s.DB.Release(pool, id)
	if err != nil {
		return nil, err
	}
	return s.VehiclePhotos(ctx, input)
}

func findPhotoVariant(vehicles []models.VehicleGroupPhotoVehicle, vehicleID int) (*models.VehicleGroupPhotoVehicle, error) {
	for index := range vehicles {
		if vehicles[index].ID == vehicleID {
			return &vehicles[index], nil
		}
	}
	return nil, webapp.NotFound("vehicle is not in the selected glass-kind photo variants", map[string]any{"vehicle_id": vehicleID})
}

func photoVehicleSettings(settings json.RawMessage, signature string) (json.RawMessage, error) {
	values := make(map[string]json.RawMessage)
	if len(settings) > 0 {
		if err := json.Unmarshal(settings, &values); err != nil {
			return nil, err
		}
	}
	encoded, err := json.Marshal(signature)
	if err != nil {
		return nil, err
	}
	values["vehicle_signature"] = encoded
	return json.Marshal(values)
}

func photoVehicleReview(slot string, settings json.RawMessage, signature, glassCaption string) []string {
	if slot != "main" && slot != "catalog" {
		return []string{}
	}
	var stored struct {
		VehicleSignature        string  `json:"vehicle_signature"`
		CatalogCaptionsRendered bool    `json:"catalog_captions_rendered"`
		GlassCaption            *string `json:"glass_caption"`
	}
	if json.Unmarshal(settings, &stored) != nil {
		return []string{"Не удалось определить параметры обработанного фото. Повторите обработку."}
	}
	if slot == "catalog" && !stored.CatalogCaptionsRendered {
		return []string{"Добавлены подписи автомобиля. Повторите обработку фото из справочника."}
	}
	if stored.VehicleSignature == "" || stored.VehicleSignature != signature {
		return []string{"Изменились параметры автомобиля или годы выпуска. Повторите обработку фото."}
	}
	if slot == "main" && (stored.GlassCaption == nil || *stored.GlassCaption != glassCaption) {
		return []string{"Изменилось название типа стекла. Повторите обработку главного фото."}
	}
	return []string{}
}

func recheckMainPhotoCaption(ctx context.Context, conn vehicleGroupAnalogueQueryer, input VehicleGroupEditablePhotoInput) error {
	if input.Slot != "main" {
		return nil
	}
	var caption string
	if err := conn.QueryRow(ctx, `SELECT photo_caption FROM public.product_kinds WHERE code = $1`, input.GlassKind).Scan(&caption); err != nil {
		return err
	}
	if input.GlassCaptionContext == nil || *input.GlassCaptionContext != caption {
		return webapp.Conflict("Название типа стекла изменилось во время обработки. Обновите вкладку и повторите обработку.", nil)
	}
	return nil
}

func (s *VehicleGroupPhotoService) prepareVehiclePhotoSnapshot(ctx context.Context, input *VehicleGroupEditablePhotoInput) error {
	pool, id, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return err
	}
	defer s.DB.Release(pool, id)
	tx, err := pool.Conn().Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	vehicles, err := ensurePhotoVariants(ctx, tx, input.GroupID, input.GlassKind)
	if err != nil {
		return err
	}
	vehicle, err := findPhotoVariant(vehicles, input.VehicleID)
	if err != nil {
		return err
	}
	if input.VehicleSignature != "" && input.VehicleSignature != vehicle.Signature {
		return webapp.Conflict("Автомобиль изменился. Обновите вкладку и повторите обработку.", nil)
	}
	input.VehicleContextSignature = vehicle.Signature
	input.Settings, err = photoVehicleSettings(input.Settings, vehicle.Signature)
	if err != nil {
		return err
	}
	if input.Slot == "catalog" || input.Slot == "main" {
		var values map[string]json.RawMessage
		if err := json.Unmarshal(input.Settings, &values); err != nil {
			return err
		}
		if input.Slot == "catalog" {
			values["catalog_captions_rendered"] = json.RawMessage("true")
		} else {
			var caption string
			if err := tx.QueryRow(ctx, `SELECT photo_caption FROM public.product_kinds WHERE code = $1`, input.GlassKind).Scan(&caption); err != nil {
				return err
			}
			input.GlassCaptionContext = &caption
			values["glass_caption"], err = json.Marshal(caption)
			if err != nil {
				return err
			}
		}
		input.Settings, err = json.Marshal(values)
		if err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// This includes archived variants and all glass kinds: saved images continue to
// use their AGC source until explicitly cleared, regardless of selected tab.
func loadAllPhotoSourceItemIDs(ctx context.Context, queryer vehicleGroupAnalogueQueryer, groupID int) ([]int64, error) {
	rows, err := queryer.Query(ctx, `
		SELECT source_id FROM (
			SELECT source_item_id AS source_id FROM public.vehicle_group_vehicle_photos WHERE vehicle_group_id = $1
			UNION
			SELECT source_item_id FROM public.vehicle_group_common_photos WHERE vehicle_group_id = $1
			UNION
			SELECT source.value::bigint FROM public.vehicle_group_common_photos AS photo
			CROSS JOIN LATERAL jsonb_array_elements_text(photo.source_item_ids) AS source(value)
			WHERE photo.vehicle_group_id = $1
		) AS sources WHERE source_id IS NOT NULL ORDER BY source_id
	`, groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]int64, 0)
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		result = append(result, id)
	}
	return result, rows.Err()
}

type VehicleGroupPhotoReuseInput struct {
	GroupID         int
	GlassKind       string
	VehicleID       int
	SourceVehicleID int
	Slot            string
}

func (s *VehicleGroupPhotoService) VehicleReuse(ctx context.Context, input VehicleGroupPhotoReuseInput) (*models.VehicleGroupVehiclePhotos, error) {
	if err := s.ready(); err != nil {
		return nil, err
	}
	if err := validateEditablePhotoInput(VehicleGroupEditablePhotoInput{GroupID: input.GroupID, VehicleID: input.VehicleID, GlassKind: input.GlassKind, Slot: input.Slot}); err != nil {
		return nil, err
	}
	if _, common := commonPhotoMeaning(input.Slot); common || input.SourceVehicleID <= 0 || input.SourceVehicleID == input.VehicleID {
		return nil, webapp.BadRequest("choose an archived vehicle photo and an active target vehicle", nil)
	}
	pool, id, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, err
	}
	tx, err := pool.Conn().Begin(ctx)
	if err != nil {
		s.DB.Release(pool, id)
		return nil, err
	}
	previousID, err := reuseArchivedPhoto(ctx, tx, input)
	if err == nil {
		err = tx.Commit(ctx)
	} else {
		tx.Rollback(ctx)
	}
	s.DB.Release(pool, id)
	if err != nil {
		return nil, err
	}
	if previousID != "" {
		// Referenced reused assets are retained by media asset usage checks.
		s.cleanupGeneratedPhotoAsset(previousID)
	}
	return s.VehiclePhotos(ctx, VehicleGroupPhotoScopeInput{GroupID: input.GroupID, GlassKind: input.GlassKind})
}

func reuseArchivedPhoto(ctx context.Context, tx ds.Tx, input VehicleGroupPhotoReuseInput) (string, error) {
	vehicles, err := ensurePhotoVariants(ctx, tx, input.GroupID, input.GlassKind)
	if err != nil {
		return "", err
	}
	if _, err := findPhotoVariant(vehicles, input.VehicleID); err != nil {
		return "", err
	}
	var group int
	if err := tx.QueryRow(ctx, `SELECT id FROM public.vehicle_groups WHERE id = $1 FOR UPDATE`, input.GroupID).Scan(&group); err != nil {
		return "", err
	}
	var previousID string
	err = tx.QueryRow(ctx, `SELECT media_asset_id FROM public.vehicle_group_vehicle_photos WHERE vehicle_group_id = $1 AND photo_variant_id = $2 AND slot = $3`, input.GroupID, input.VehicleID, input.Slot).Scan(&previousID)
	if err != nil && !errors.Is(err, ds.ErrNoRows) {
		return "", err
	}
	result, err := tx.Exec(ctx, `
		INSERT INTO public.vehicle_group_vehicle_photos(vehicle_group_id,photo_variant_id,slot,media_asset_id,texts,template_code,generated_at,source_item_id,logo,settings)
		SELECT photo.vehicle_group_id,$2,photo.slot,photo.media_asset_id,photo.texts,photo.template_code,photo.generated_at,photo.source_item_id,photo.logo,photo.settings
		FROM public.vehicle_group_vehicle_photos AS photo
		JOIN public.vehicle_group_photo_variants AS variant ON variant.id = photo.photo_variant_id AND variant.vehicle_group_id = photo.vehicle_group_id
		WHERE photo.vehicle_group_id = $1 AND photo.photo_variant_id = $3 AND photo.slot = $4 AND variant.glass_kind = $5 AND NOT variant.is_active
		ON CONFLICT(vehicle_group_id,photo_variant_id,slot) DO UPDATE SET
			media_asset_id = EXCLUDED.media_asset_id,texts = EXCLUDED.texts,template_code = EXCLUDED.template_code,
			generated_at = EXCLUDED.generated_at,source_item_id = EXCLUDED.source_item_id,logo = EXCLUDED.logo,settings = EXCLUDED.settings
	`, input.GroupID, input.VehicleID, input.SourceVehicleID, input.Slot, input.GlassKind)
	if err != nil {
		return "", err
	}
	if result.RowsAffected() == 0 {
		return "", webapp.NotFound("archived photo is not available in this owner group and glass kind", nil)
	}
	return previousID, nil
}
