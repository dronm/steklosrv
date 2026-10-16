package services

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/dronm/ds/v4"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
	"github.com/gosimple/slug"
	"github.com/jackc/pgx/v5/pgconn"
)

const siteCardSlugBaseLimit = 220

var siteCardSlugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

type SiteCardListInput struct {
	VehicleGroupID int
	GlassKind      string
	Limit          int
	Offset         int
}

type siteCardAssetSnapshot struct {
	ID          string
	StoredPath  string
	PreviewPath *string
	Checksum    string
}

// SaveSiteCards replaces the sole stored content of each active Photos variant.
// The whole selected group/glass scope succeeds or rolls back together.
func (s *VehicleGroupPhotoService) SaveSiteCards(ctx context.Context, input VehicleGroupPhotoScopeInput) (*models.SaveSiteCardsResult, error) {
	if err := s.ready(); err != nil {
		return nil, err
	}
	if input.GroupID <= 0 {
		return nil, webapp.BadRequest("vehicle group id must be positive", nil)
	}
	if err := ValidatePhotoGlassKind(input.GlassKind); err != nil {
		return nil, err
	}
	pool, connectionID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, err
	}
	defer s.DB.Release(pool, connectionID)
	for attempt := 0; attempt < 3; attempt++ {
		tx, err := pool.Conn().Begin(ctx)
		if err != nil {
			return nil, err
		}
		_, err = tx.Exec(ctx, "SET TRANSACTION ISOLATION LEVEL REPEATABLE READ")
		var result *models.SaveSiteCardsResult
		if err == nil {
			result, err = s.saveSiteCards(ctx, tx, input)
		}
		if err == nil {
			err = tx.Commit(ctx)
		}
		if err == nil {
			return result, nil
		}
		_ = tx.Rollback(ctx)
		if !retryableSiteCardSave(err) || attempt == 2 {
			return nil, err
		}
	}
	return nil, fmt.Errorf("site cards could not be saved")
}

func retryableSiteCardSave(err error) bool {
	var postgresError *pgconn.PgError
	if !errors.As(err, &postgresError) {
		return false
	}
	// Two first saves may establish their repeatable-read snapshots before the
	// source lock is released. A concurrently inserted permanent identity is then
	// invisible until retry, even though its unique index already rejects reuse.
	return postgresError.Code == "40001" || postgresError.Code == "40P01" ||
		(postgresError.Code == "23505" && postgresError.ConstraintName == "site_cards_photo_variant_id_key")
}

func (s *VehicleGroupPhotoService) saveSiteCards(ctx context.Context, tx ds.Tx, input VehicleGroupPhotoScopeInput) (*models.SaveSiteCardsResult, error) {
	preview, err := s.loadSiteCardPreview(ctx, tx, input)
	if err != nil {
		return nil, err
	}
	// Validate every title before reserving identities or writing card content.
	for _, card := range preview.Cards {
		if _, err := siteCardSlugBase(card.Title); err != nil {
			return nil, webapp.Conflict("all active Photos variants need a generated title before cards can be saved", map[string]any{"photo_variant_id": card.Vehicle.ID})
		}
	}
	assets, err := lockSiteCardAssets(ctx, tx, preview.Cards)
	if err != nil {
		return nil, err
	}
	result := &models.SaveSiteCardsResult{Cards: make([]models.SavedSiteCard, 0, len(preview.Cards))}
	for _, card := range preview.Cards {
		content := *preview
		content.Cards = []models.SiteCard{card}
		hash, err := siteCardSnapshotHash(content)
		if err != nil {
			return nil, err
		}
		data, err := json.Marshal(content)
		if err != nil {
			return nil, fmt.Errorf("marshal saved site card: %w", err)
		}
		stored, created, err := ensureSavedSiteCard(ctx, tx, card, content, hash, data)
		if err != nil {
			return nil, err
		}
		if !created && stored.ContentHash == hash {
			result.UnchangedCount++
			result.Cards = append(result.Cards, stored)
			continue
		}
		// A published card has no separate draft. Validate before replacing any
		// live content; an error rolls back the entire selected scope.
		if stored.IsPublished {
			if blockers := siteCardPublicationBlockers(card); len(blockers) > 0 {
				return nil, webapp.Conflict("a published card cannot be updated with content that is not ready to publish", map[string]any{
					"site_card_id": stored.ID, "blockers": blockers,
				})
			}
		}
		if !created {
			if err := tx.QueryRow(ctx, `
				UPDATE public.site_cards SET title = $2, contract_version = $3,
					generated_at = $4, content_hash = $5, content = $6::jsonb
				WHERE id = $1 RETURNING title, contract_version, generated_at, content_hash, updated_at
			`, stored.ID, card.Title, content.ContractVersion, content.GeneratedAt, hash, data).Scan(
				&stored.Title, &stored.ContractVersion, &stored.GeneratedAt, &stored.ContentHash, &stored.UpdatedAt); err != nil {
				return nil, fmt.Errorf("replace saved site card content: %w", err)
			}
			if _, err := tx.Exec(ctx, `DELETE FROM public.site_card_assets WHERE site_card_id = $1`, stored.ID); err != nil {
				return nil, fmt.Errorf("release previous saved site card images: %w", err)
			}
		}
		for _, assetID := range siteCardAssetIDs([]models.SiteCard{card}) {
			asset := assets[assetID]
			if _, err := tx.Exec(ctx, `
				INSERT INTO public.site_card_assets(site_card_id, media_asset_id, stored_path, preview_path, checksum_sha256)
				VALUES ($1, $2, $3, $4, $5)
			`, stored.ID, asset.ID, asset.StoredPath, asset.PreviewPath, asset.Checksum); err != nil {
				return nil, fmt.Errorf("protect saved site card image: %w", err)
			}
		}
		if created {
			result.CreatedCount++
		} else {
			result.UpdatedCount++
		}
		result.Cards = append(result.Cards, stored)
	}
	if err := s.stampSavedSiteCardScope(ctx, tx, preview); err != nil {
		return nil, err
	}
	metadata, err := listSavedSiteCardMetadata(ctx, tx, SiteCardListInput{VehicleGroupID: preview.VehicleGroupID, GlassKind: preview.GlassKind}, 0)
	if err != nil {
		return nil, err
	}
	byID := make(map[int]models.SavedSiteCard, len(metadata.Rows))
	for _, card := range metadata.Rows {
		byID[card.ID] = card
	}
	for index := range result.Cards {
		result.Cards[index] = byID[result.Cards[index].ID]
	}
	return result, nil
}

func siteCardSlugBase(title string) (string, error) {
	value := slug.MakeLang(strings.TrimSpace(title), "ru")
	if len(value) > siteCardSlugBaseLimit {
		value = strings.TrimRight(value[:siteCardSlugBaseLimit], "-")
	}
	if value == "" || !siteCardSlugPattern.MatchString(value) {
		return "", webapp.Conflict("generated card title cannot form a slug", nil)
	}
	return value, nil
}

func siteCardSlugCandidate(base string, cardID, attempt int) string {
	if attempt == 0 {
		return base
	}
	value := base + "-" + strconv.Itoa(cardID)
	if attempt > 1 {
		value += "-" + strconv.Itoa(attempt)
	}
	return value
}

func siteCardSnapshotHash(snapshot models.SiteCardPreview) (string, error) {
	// Generation time changes on every preview. Real photo generation times and
	// every other source field remain part of the stored content comparison.
	snapshot.GeneratedAt = time.Time{}
	data, err := json.Marshal(snapshot)
	if err != nil {
		return "", fmt.Errorf("hash saved site card snapshot: %w", err)
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

func siteCardAssetIDs(cards []models.SiteCard) []string {
	unique := make(map[string]struct{})
	for _, card := range cards {
		for _, section := range card.Sections {
			for _, image := range section.Images {
				unique[image.MediaAssetID] = struct{}{}
			}
		}
	}
	result := make([]string, 0, len(unique))
	for id := range unique {
		result = append(result, id)
	}
	sort.Strings(result)
	return result
}

func lockSiteCardAssets(ctx context.Context, tx ds.Tx, cards []models.SiteCard) (map[string]siteCardAssetSnapshot, error) {
	ids := siteCardAssetIDs(cards)
	result := make(map[string]siteCardAssetSnapshot, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	// SHARE conflicts with ReplaceFile's UPDATE lock and is stronger than the
	// FK KEY SHARE lock, which alone would permit changes to the stored bytes.
	rows, err := tx.Query(ctx, `
		SELECT id, stored_path, preview_path, checksum_sha256 FROM public.media_assets
		WHERE id = ANY($1::text[]) ORDER BY id FOR SHARE
	`, ids)
	if err != nil {
		return nil, fmt.Errorf("lock saved site card images: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var asset siteCardAssetSnapshot
		if err := rows.Scan(&asset.ID, &asset.StoredPath, &asset.PreviewPath, &asset.Checksum); err != nil {
			return nil, fmt.Errorf("read saved site card image: %w", err)
		}
		result[asset.ID] = asset
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(result) != len(ids) {
		return nil, webapp.Conflict("a generated card image is no longer available; refresh and save again", nil)
	}
	return result, nil
}

const savedSiteCardColumns = `card.id, card.slug, card.title, card.vehicle_group_id, card.glass_kind,
	card.photo_variant_id, variant.is_active, card.contract_version, card.generated_at, card.content_hash,
	card.created_at, card.updated_at, card.is_published, card.published_at, card.unpublished_at,
	card.source_status, card.source_checked_at`

type siteCardRowScanner interface {
	Scan(dest ...any) error
}

func scanSavedSiteCard(row siteCardRowScanner, card *models.SavedSiteCard) error {
	return row.Scan(&card.ID, &card.Slug, &card.Title, &card.VehicleGroupID, &card.GlassKind,
		&card.PhotoVariantID, &card.IsActive, &card.ContractVersion, &card.GeneratedAt, &card.ContentHash,
		&card.CreatedAt, &card.UpdatedAt, &card.IsPublished, &card.PublishedAt, &card.UnpublishedAt,
		&card.SourceStatus, &card.SourceCheckedAt)
}

func ensureSavedSiteCard(ctx context.Context, tx ds.Tx, source models.SiteCard, content models.SiteCardPreview, hash string, data []byte) (models.SavedSiteCard, bool, error) {
	var card models.SavedSiteCard
	err := scanSavedSiteCard(tx.QueryRow(ctx, `SELECT `+savedSiteCardColumns+`
		FROM public.site_cards AS card
		JOIN public.vehicle_group_photo_variants AS variant ON variant.id = card.photo_variant_id
		WHERE card.photo_variant_id = $1 FOR UPDATE OF card
	`, source.Vehicle.ID), &card)
	if err == nil {
		return card, false, nil
	}
	if !errors.Is(err, ds.ErrNoRows) {
		return card, false, fmt.Errorf("find permanent site card: %w", err)
	}
	base, err := siteCardSlugBase(source.Title)
	if err != nil {
		return card, false, err
	}
	var id int
	if err := tx.QueryRow(ctx, `SELECT nextval(pg_get_serial_sequence('public.site_cards', 'id'))`).Scan(&id); err != nil {
		return card, false, fmt.Errorf("reserve permanent site card id: %w", err)
	}
	for attempt := 0; attempt < 100; attempt++ {
		candidate := siteCardSlugCandidate(base, id, attempt)
		err := tx.QueryRow(ctx, `
			INSERT INTO public.site_cards(id, vehicle_group_id, glass_kind, photo_variant_id, slug, title,
				contract_version, generated_at, content_hash, content)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10::jsonb) ON CONFLICT (slug) DO NOTHING
			RETURNING created_at, updated_at
		`, id, source.VehicleGroupID, source.GlassKind, source.Vehicle.ID, candidate, source.Title, content.ContractVersion, content.GeneratedAt, hash, data).Scan(&card.CreatedAt, &card.UpdatedAt)
		if errors.Is(err, ds.ErrNoRows) {
			continue
		}
		if err != nil {
			return card, false, fmt.Errorf("create permanent site card: %w", err)
		}
		card.ID, card.Slug, card.Title = id, candidate, source.Title
		card.VehicleGroupID, card.GlassKind, card.PhotoVariantID = source.VehicleGroupID, source.GlassKind, source.Vehicle.ID
		card.IsActive = true
		card.ContractVersion, card.GeneratedAt, card.ContentHash = content.ContractVersion, content.GeneratedAt, hash
		return card, true, nil
	}
	return card, false, webapp.Conflict("could not reserve a unique generated card slug", nil)
}

func normalizeSiteCardPage(limit, offset int) (int, error) {
	if limit == 0 {
		limit = 50
	}
	if limit < 1 || limit > 100 || offset < 0 {
		return 0, webapp.BadRequest("limit must be between 1 and 100 and offset must not be negative", nil)
	}
	return limit, nil
}

func (s *VehicleGroupPhotoService) SavedSiteCards(ctx context.Context, input SiteCardListInput) (*models.SavedSiteCardList, error) {
	if err := s.ready(); err != nil {
		return nil, err
	}
	if input.VehicleGroupID < 0 {
		return nil, webapp.BadRequest("vehicle_group_id must be positive when supplied", nil)
	}
	if input.GlassKind != "" {
		if err := ValidatePhotoGlassKind(input.GlassKind); err != nil {
			return nil, err
		}
	}
	limit, err := normalizeSiteCardPage(input.Limit, input.Offset)
	if err != nil {
		return nil, err
	}
	var result *models.SavedSiteCardList
	err = s.withSiteCardTransaction(ctx, func(tx ds.Tx) error {
		if err := s.reconcileSiteCardScopes(ctx, tx, input.VehicleGroupID, input.GlassKind, false); err != nil {
			return err
		}
		var err error
		result, err = listSavedSiteCardMetadata(ctx, tx, input, limit)
		return err
	})
	return result, err
}

func (s *VehicleGroupPhotoService) SavedSiteCard(ctx context.Context, id int) (*models.SavedSiteCardDetail, error) {
	if err := s.ready(); err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, webapp.BadRequest("site card id must be positive", nil)
	}
	return s.savedSiteCardDetail(ctx, "card.id = $1", id)
}

func (s *VehicleGroupPhotoService) SavedSiteCardBySlug(ctx context.Context, value string) (*models.SavedSiteCardDetail, error) {
	if err := s.ready(); err != nil {
		return nil, err
	}
	if len(value) > 240 || !siteCardSlugPattern.MatchString(value) {
		return nil, webapp.BadRequest("site card slug must contain lowercase Latin letters, digits and single hyphens", nil)
	}
	return s.savedSiteCardDetail(ctx, "card.slug = $1", value)
}

func (s *VehicleGroupPhotoService) savedSiteCardDetail(ctx context.Context, filter string, value any) (*models.SavedSiteCardDetail, error) {
	var result *models.SavedSiteCardDetail
	err := s.withSiteCardTransaction(ctx, func(tx ds.Tx) error {
		card, err := loadSavedSiteCardMetadata(ctx, tx, filter, value, false)
		if err != nil {
			return err
		}
		if err := s.checkSiteCardScope(ctx, tx, VehicleGroupPhotoScopeInput{GroupID: card.VehicleGroupID, GlassKind: card.GlassKind}, false); err != nil {
			return err
		}
		card, err = loadSavedSiteCardMetadata(ctx, tx, filter, value, false)
		if err != nil {
			return err
		}
		content, err := readSiteCardContent(ctx, tx, card.ID)
		if err != nil {
			return err
		}
		result = &models.SavedSiteCardDetail{Card: *card, Content: *content}
		return nil
	})
	return result, err
}
