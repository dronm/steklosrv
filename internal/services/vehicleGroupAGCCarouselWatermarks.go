package services

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/dronm/ds/v4"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/steklomarket/pkg/watermark"
	"github.com/dronm/webapp"
)

type agcCarouselWatermarkProcessor interface {
	Process(context.Context, watermark.Source) (*watermark.Result, error)
}

// Service instances are request-scoped. This shared claim stops duplicate paid
// calls for one item on this server; database revision checks remain authoritative
// when other instances, imports or version changes run concurrently.
var activeAGCWatermarkRequests sync.Map

func claimAGCWatermarkRequest(input models.VehicleGroupAGCCarouselImageRequest) bool {
	_, loaded := activeAGCWatermarkRequests.LoadOrStore(input, struct{}{})
	return !loaded
}

type agcCarouselImageState struct {
	ItemID           int64
	CarouselID       int64
	AssetID          string
	OriginalAssetID  string
	CleanedAssetID   string
	OriginalChecksum string
	OriginalPath     string
	OriginalName     string
	Article          string
	Revision         int64
}

func loadAGCCarouselImageState(ctx context.Context, q ds.Querier, input models.VehicleGroupAGCCarouselImageRequest) (agcCarouselImageState, error) {
	var state agcCarouselImageState
	err := q.QueryRow(ctx, `
		SELECT item.id, item.carousel_id, item.media_asset_id, item.original_media_asset_id,
			COALESCE(item.watermark_removed_media_asset_id, ''), original.checksum_sha256,
			original.stored_path, original.original_name, carousel.article, item.watermark_revision
		FROM public.vehicle_group_agc_carousel_items AS item
		JOIN public.vehicle_group_agc_carousels AS carousel ON carousel.id = item.carousel_id
		JOIN public.media_assets AS original ON original.id = item.original_media_asset_id
		WHERE item.id = $1 AND carousel.vehicle_group_id = $2
	`, input.ItemID, input.VehicleGroupID).Scan(&state.ItemID, &state.CarouselID, &state.AssetID,
		&state.OriginalAssetID, &state.CleanedAssetID, &state.OriginalChecksum,
		&state.OriginalPath, &state.OriginalName, &state.Article, &state.Revision)
	if errors.Is(err, ds.ErrNoRows) {
		return state, webapp.NotFound("AGC carousel photo not found in vehicle group", nil)
	}
	if err != nil {
		return state, fmt.Errorf("load AGC carousel image version: %w", err)
	}
	return state, nil
}

func sameAGCCarouselImageVersion(left, right agcCarouselImageState) bool {
	return left.ItemID == right.ItemID && left.CarouselID == right.CarouselID &&
		left.AssetID == right.AssetID && left.OriginalAssetID == right.OriginalAssetID &&
		left.CleanedAssetID == right.CleanedAssetID && left.OriginalChecksum == right.OriginalChecksum &&
		left.Revision == right.Revision
}

func validateAGCCarouselImageRequest(input models.VehicleGroupAGCCarouselImageRequest) error {
	if input.VehicleGroupID <= 0 || input.ItemID <= 0 {
		return webapp.BadRequest("vehicle group id and AGC carousel item id are required", nil)
	}
	return nil
}

func (s *VehicleGroupAGCCarouselService) RemoveWatermarks(ctx context.Context, input models.VehicleGroupAGCCarouselImageRequest) (*models.VehicleGroupAGCCarousel, error) {
	if err := s.ready(); err != nil {
		return nil, err
	}
	if err := validateAGCCarouselImageRequest(input); err != nil {
		return nil, err
	}
	if !s.Assets.Config.RemoveWatermarks.Enabled {
		return nil, webapp.BadRequest("image watermark removal is disabled", nil)
	}
	if !claimAGCWatermarkRequest(input) {
		return nil, webapp.Conflict("watermark removal is already running for this photo", nil)
	}
	defer activeAGCWatermarkRequests.Delete(input)

	pool, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, err
	}
	state, err := loadAGCCarouselImageState(ctx, pool.Conn(), input)
	s.DB.Release(pool, connID)
	if err != nil {
		return nil, err
	}
	inputPath, err := safeVehiclePhotoFile(s.Assets.Config.RootDir, state.OriginalPath)
	if err != nil {
		return nil, err
	}
	processor := s.Watermarks
	if processor == nil {
		processor, err = newWatermarkProcessor(s.Assets.Config)
		if err != nil {
			return nil, err
		}
	}
	output, err := os.CreateTemp(filepath.Dir(inputPath), ".agc-watermarks-*")
	if err != nil {
		return nil, fmt.Errorf("create AGC watermark output: %w", err)
	}
	outputPath := output.Name()
	_ = output.Close()
	defer os.Remove(outputPath)
	// No database connection or lock is held while the external processor runs.
	result, err := processor.Process(ctx, watermark.Source{
		InputPath: inputPath, OutputPath: outputPath, OriginalName: state.OriginalName,
		ID: state.OriginalAssetID, QueryID: s.Assets.QueryID,
	})
	if err != nil {
		return nil, err
	}
	file, err := os.Open(outputPath)
	if err != nil {
		return nil, fmt.Errorf("open cleaned AGC photo: %w", err)
	}
	defer file.Close()
	mode := strings.TrimSpace(s.Assets.Config.RemoveWatermarks.Mode)
	if mode == "" {
		mode = "api"
	}
	asset, err := s.Assets.UploadFile(ctx, MediaAssetUploadFileInput{
		Name: fmt.Sprintf("AGC %s cleaned photo", state.Article), IsActive: true,
		FileName:    "watermark-removed" + mediaAssetExtension(result.ContentType),
		ContentType: result.ContentType, SizeBytes: result.SizeBytes, Reader: file,
		Metadata: map[string]any{
			"origin": "vehicle_group_agc_watermark_removal", "vehicle_group_id": input.VehicleGroupID,
			"carousel_item_id": input.ItemID, "original_media_asset_id": state.OriginalAssetID,
			"watermarks_removed": true, "watermark_removal_mode": mode,
			"watermark_removal_prompt": s.Assets.Config.RemoveWatermarks.Prompt,
			"watermark_removal_model":  s.Assets.Config.RemoveWatermarks.API.Model,
			"watermark_removed_at":     time.Now().UTC().Format(time.RFC3339),
		},
	})
	if err != nil {
		return nil, err
	}
	previousID, err := s.setAGCCarouselImageVersion(ctx, input, "result", &state, asset.ID)
	cleanupCtx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err != nil {
		s.tryDeleteAsset(cleanupCtx, asset.ID)
		return nil, err
	}
	if previousID != "" {
		s.tryDeleteAsset(cleanupCtx, previousID)
	}
	return s.Detail(ctx, input.VehicleGroupID)
}

func (s *VehicleGroupAGCCarouselService) RestoreOriginal(ctx context.Context, input models.VehicleGroupAGCCarouselImageRequest) (*models.VehicleGroupAGCCarousel, error) {
	return s.selectAGCCarouselImageVersion(ctx, input, "original")
}

func (s *VehicleGroupAGCCarouselService) UseCleaned(ctx context.Context, input models.VehicleGroupAGCCarouselImageRequest) (*models.VehicleGroupAGCCarousel, error) {
	return s.selectAGCCarouselImageVersion(ctx, input, "cleaned")
}

func (s *VehicleGroupAGCCarouselService) selectAGCCarouselImageVersion(ctx context.Context, input models.VehicleGroupAGCCarouselImageRequest, version string) (*models.VehicleGroupAGCCarousel, error) {
	if err := s.ready(); err != nil {
		return nil, err
	}
	if err := validateAGCCarouselImageRequest(input); err != nil {
		return nil, err
	}
	if _, err := s.setAGCCarouselImageVersion(ctx, input, version, nil, ""); err != nil {
		return nil, err
	}
	return s.Detail(ctx, input.VehicleGroupID)
}

func (s *VehicleGroupAGCCarouselService) setAGCCarouselImageVersion(ctx context.Context, input models.VehicleGroupAGCCarouselImageRequest, version string, expected *agcCarouselImageState, assetID string) (string, error) {
	pool, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return "", err
	}
	defer s.DB.Release(pool, connID)
	tx, err := pool.Conn().Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)
	var groupID int
	err = tx.QueryRow(ctx, `SELECT id FROM public.vehicle_groups WHERE id = $1 FOR UPDATE`, input.VehicleGroupID).Scan(&groupID)
	if errors.Is(err, ds.ErrNoRows) {
		return "", webapp.NotFound("vehicle group not found", nil)
	}
	if err != nil {
		return "", err
	}
	current, err := loadAGCCarouselImageState(ctx, tx, input)
	if err != nil {
		return "", err
	}
	if expected != nil && !sameAGCCarouselImageVersion(current, *expected) {
		return "", webapp.Conflict("AGC photo changed during processing; reload and try again", nil)
	}
	cleanedID, previousID := current.CleanedAssetID, ""
	switch version {
	case "original":
		assetID = current.OriginalAssetID
	case "cleaned":
		if cleanedID == "" {
			return "", webapp.BadRequest("this AGC photo has no saved cleaned result", nil)
		}
		assetID = cleanedID
	case "result":
		if expected == nil || assetID == "" {
			return "", webapp.Internal("AGC watermark result is not initialized", nil)
		}
		previousID, cleanedID = cleanedID, assetID
	default:
		return "", webapp.Internal("unknown AGC photo version", nil)
	}
	if _, err := tx.Exec(ctx, `
		UPDATE public.vehicle_group_agc_carousel_items
		SET media_asset_id = $2, watermark_removed_media_asset_id = NULLIF($3, ''),
			watermark_revision = watermark_revision + 1
		WHERE id = $1
	`, current.ItemID, assetID, cleanedID); err != nil {
		return "", fmt.Errorf("select AGC carousel image version: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return "", fmt.Errorf("commit AGC carousel image version: %w", err)
	}
	return previousID, nil
}
