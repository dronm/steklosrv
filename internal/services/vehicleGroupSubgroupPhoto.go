package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"unicode/utf8"

	"github.com/dronm/ds/v4"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

type VehicleGroupSubgroupPhotoInput struct {
	GroupID      int
	VariantID    int
	Slot         string
	Texts        []string
	Logo         bool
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
		SELECT p.vehicle_group_variant_id, p.slot, p.media_asset_id, p.texts, p.logo, p.generated_at,
			a.stored_path, COALESCE(NULLIF(a.preview_path, ''), a.stored_path)
		FROM public.vehicle_group_subgroup_photos p
		JOIN public.vehicle_group_variants v ON v.id = p.vehicle_group_variant_id
		JOIN public.media_assets a ON a.id = p.media_asset_id
		WHERE v.vehicle_group_id = $1 ORDER BY v.id, p.slot`, groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var p models.VehicleGroupSubgroupPhoto
		var stored, preview string
		var texts []byte
		if err := rows.Scan(&p.VariantID, &p.Slot, &p.MediaAssetID, &texts, &p.Logo, &p.GeneratedAt, &stored, &preview); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(texts, &p.Texts); err != nil {
			return nil, err
		}
		p.ImageURL, p.PreviewURL = s.Assets.publicURL(stored), s.Assets.publicURL(preview)
		result.Photos = append(result.Photos, p)
	}
	return result, rows.Err()
}

// SubgroupProcess intentionally stores the original image. Text, logo composition,
// and watermark removal are reserved for a later processing implementation.
func (s *VehicleGroupPhotoService) SubgroupProcess(ctx context.Context, input VehicleGroupSubgroupPhotoInput) (*models.VehicleGroupSubgroupPhotos, error) {
	if closer, ok := input.Upload.Reader.(io.Closer); ok {
		defer closer.Close()
	}
	if err := s.ready(); err != nil {
		return nil, err
	}
	if err := validateSubgroupPhotoInput(input); err != nil {
		return nil, err
	}
	if input.Texts == nil {
		return nil, webapp.BadRequest("five photo text fields are required", nil)
	}
	if err := s.prepareSubgroupPhotoSource(ctx, &input); err != nil {
		return nil, err
	}
	if closer, ok := input.Upload.Reader.(io.Closer); ok {
		defer closer.Close()
	}
	if input.Upload.Reader == nil {
		return nil, webapp.BadRequest("select a photo first", nil)
	}
	input.Upload.Name = fmt.Sprintf("Subgroup %d %s", input.VariantID, input.Slot)
	input.Upload.IsActive = true
	input.Upload.Metadata = map[string]any{"origin": "vehicle_group_subgroup_photo", "variant_id": input.VariantID, "processing": "original"}
	asset, err := s.Assets.UploadFile(ctx, input.Upload)
	if err != nil {
		return nil, err
	}
	previousID, err := s.saveSubgroupPhoto(ctx, input, asset.ID)
	if err != nil {
		s.tryDeleteGeneratedAsset(ctx, asset.ID)
		return nil, err
	}
	if previousID != "" {
		s.tryDeleteGeneratedAsset(ctx, previousID)
	}
	return s.Subgroups(ctx, input.GroupID)
}

// Release the database connection before UploadFile, which uses its own connection.
func (s *VehicleGroupPhotoService) prepareSubgroupPhotoSource(ctx context.Context, input *VehicleGroupSubgroupPhotoInput) error {
	pool, id, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return err
	}
	defer s.DB.Release(pool, id)
	var variantID int
	err = pool.Conn().QueryRow(ctx, `SELECT id FROM public.vehicle_group_variants WHERE id = $1 AND vehicle_group_id = $2`, input.VariantID, input.GroupID).Scan(&variantID)
	if errors.Is(err, ds.ErrNoRows) {
		return webapp.NotFound("subgroup not found in this vehicle group", nil)
	}
	if err != nil {
		return err
	}
	if input.SourceItemID == 0 {
		return nil
	}
	if input.Upload.Reader != nil {
		return webapp.BadRequest("choose either a file or a front photo", nil)
	}
	var stored, contentType string
	err = pool.Conn().QueryRow(ctx, `
		SELECT a.stored_path, a.content_type FROM public.vehicle_group_agc_carousel_items i
		JOIN public.vehicle_group_agc_carousels c ON c.id = i.carousel_id
		JOIN public.media_assets a ON a.id = i.media_asset_id
		WHERE i.id = $1 AND c.vehicle_group_id = $2 AND i.meaning_code = 'F'`, input.SourceItemID, input.GroupID).Scan(&stored, &contentType)
	if errors.Is(err, ds.ErrNoRows) {
		return webapp.BadRequest("front photo is no longer available; reload F", nil)
	}
	if err != nil {
		return err
	}
	filename, err := safeVehiclePhotoFile(s.ImagesConfig.RootDir, stored)
	if err != nil {
		return err
	}
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	input.Upload.Reader, input.Upload.FileName, input.Upload.ContentType = file, filepath.Base(filename), contentType
	return nil
}

func (s *VehicleGroupPhotoService) saveSubgroupPhoto(ctx context.Context, input VehicleGroupSubgroupPhotoInput, assetID string) (string, error) {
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
		INSERT INTO public.vehicle_group_subgroup_photos (vehicle_group_variant_id, slot, media_asset_id, texts, logo)
		VALUES ($1, $2, $3, $4::jsonb, $5)
		ON CONFLICT (vehicle_group_variant_id, slot) DO UPDATE SET
			media_asset_id = EXCLUDED.media_asset_id, texts = EXCLUDED.texts,
			logo = EXCLUDED.logo, generated_at = now()`, input.VariantID, input.Slot, assetID, string(texts), input.Logo)
	if err != nil {
		return "", err
	}
	if err := tx.Commit(ctx); err != nil {
		return "", err
	}
	return previousID, nil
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
