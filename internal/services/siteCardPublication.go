package services

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/dronm/ds/v4"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

// Publication exposes the card's sole stored content.
type SiteCardPublishInput struct {
	CardID int
}

type PublicSiteCardListInput struct {
	GlassKind string
	Limit     int
	Offset    int
}

// Increment when generation semantics change without a database source edit.
const siteCardSourceContextVersion = "site-card-generation-v1"

func (s *VehicleGroupPhotoService) siteCardSourceContext() string {
	sum := sha256.Sum256([]byte(siteCardSourceContextVersion + "\n" + s.Assets.Config.PublicURLPrefix))
	return hex.EncodeToString(sum[:])
}

func (s *VehicleGroupPhotoService) publicSiteCardReady() error {
	if s.DB == nil || s.Assets == nil {
		return webapp.Internal("site card service is not initialized", nil)
	}
	return nil
}

// All source hashes, metadata and publication state share one repeatable-read
// snapshot. Dirty checks write derived metadata only, never stored card content.
func (s *VehicleGroupPhotoService) withSiteCardTransaction(ctx context.Context, action func(ds.Tx) error) error {
	pool, connectionID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return err
	}
	defer s.DB.Release(pool, connectionID)
	for attempt := 0; attempt < 3; attempt++ {
		tx, err := pool.Conn().Begin(ctx)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, "SET TRANSACTION ISOLATION LEVEL REPEATABLE READ")
		if err == nil {
			err = action(tx)
		}
		if err == nil {
			err = tx.Commit(ctx)
		}
		if err == nil {
			return nil
		}
		_ = tx.Rollback(ctx)
		if !retryableSiteCardSave(err) || attempt == 2 {
			return err
		}
	}
	return fmt.Errorf("site card transaction could not be completed")
}

func loadSavedSiteCardMetadata(ctx context.Context, tx ds.Tx, filter string, value any, lock bool) (*models.SavedSiteCard, error) {
	query := `SELECT ` + savedSiteCardColumns + `
		FROM public.site_cards AS card
		JOIN public.vehicle_group_photo_variants AS variant ON variant.id = card.photo_variant_id
		WHERE ` + filter
	if lock {
		query += ` FOR UPDATE OF card`
	}
	card := &models.SavedSiteCard{}
	if err := scanSavedSiteCard(tx.QueryRow(ctx, query, value), card); err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("saved site card not found", nil)
		}
		return nil, fmt.Errorf("read saved site card metadata: %w", err)
	}
	return card, nil
}

func (s *VehicleGroupPhotoService) checkSiteCardScope(ctx context.Context, tx ds.Tx, input VehicleGroupPhotoScopeInput, force bool) error {
	var revision int64
	// Never lock this counter: source edit triggers may hold source row locks.
	if err := tx.QueryRow(ctx, `SELECT revision FROM public.site_card_source_revision WHERE singleton`).Scan(&revision); err != nil {
		return fmt.Errorf("read site card source revision: %w", err)
	}
	year, sourceContext := time.Now().UTC().Year(), s.siteCardSourceContext()
	if !force {
		var clean bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM public.site_card_source_checks
			WHERE vehicle_group_id = $1 AND glass_kind = $2 AND source_revision = $3
				AND checked_year = $4 AND source_context = $5)`, input.GroupID, input.GlassKind, revision, year, sourceContext).Scan(&clean); err != nil {
			return fmt.Errorf("read site card source watermark: %w", err)
		}
		if clean {
			return nil
		}
	}
	var active bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM public.vehicle_groups WHERE id = $1 AND is_active)`, input.GroupID).Scan(&active); err != nil {
		return err
	}
	preview := &models.SiteCardPreview{VehicleGroupID: input.GroupID, GlassKind: input.GlassKind, GeneratedAt: time.Now().UTC()}
	if active {
		var err error
		preview, err = s.loadSiteCardPreview(ctx, tx, input)
		if err != nil {
			return err
		}
	}
	return s.applySiteCardSourcePreview(ctx, tx, preview, revision, year, sourceContext)
}

// Save already has a fresh preview; reuse it rather than generating it twice.
func (s *VehicleGroupPhotoService) stampSavedSiteCardScope(ctx context.Context, tx ds.Tx, preview *models.SiteCardPreview) error {
	var revision int64
	if err := tx.QueryRow(ctx, `SELECT revision FROM public.site_card_source_revision WHERE singleton`).Scan(&revision); err != nil {
		return err
	}
	return s.applySiteCardSourcePreview(ctx, tx, preview, revision, preview.GeneratedAt.Year(), s.siteCardSourceContext())
}

func (s *VehicleGroupPhotoService) applySiteCardSourcePreview(ctx context.Context, tx ds.Tx, preview *models.SiteCardPreview, sourceRevision int64, checkedYear int, sourceContext string) error {
	hashes := make(map[int]string, len(preview.Cards))
	eligible := make(map[int]bool, len(preview.Cards))
	var ownerActive, siteActive bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM public.vehicle_groups WHERE id = $1 AND is_active),
		EXISTS(SELECT 1 FROM public.marketplaces WHERE code = 'site' AND is_active)`, preview.VehicleGroupID).Scan(&ownerActive, &siteActive); err != nil {
		return err
	}
	if ownerActive {
		for _, card := range preview.Cards {
			snapshot := *preview
			snapshot.Cards = []models.SiteCard{card}
			hash, err := siteCardSnapshotHash(snapshot)
			if err != nil {
				return err
			}
			hashes[card.Vehicle.ID] = hash
			eligible[card.Vehicle.ID] = siteCardHasEligibleOffer(card)
		}
	}
	type checkedCard struct {
		id          int
		variantID   int
		contentHash string
	}
	rows, err := tx.Query(ctx, `SELECT card.id, card.photo_variant_id, card.content_hash
		FROM public.site_cards AS card
		WHERE card.vehicle_group_id = $1 AND card.glass_kind = $2 ORDER BY card.id FOR UPDATE OF card`, preview.VehicleGroupID, preview.GlassKind)
	if err != nil {
		return fmt.Errorf("read site card source hashes: %w", err)
	}
	cards := make([]checkedCard, 0)
	for rows.Next() {
		var card checkedCard
		if err := rows.Scan(&card.id, &card.variantID, &card.contentHash); err != nil {
			rows.Close()
			return err
		}
		cards = append(cards, card)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()
	for _, card := range cards {
		hash, exists := hashes[card.variantID]
		status := "current"
		if !exists {
			status = "removed"
		} else if hash != card.contentHash {
			status = "outdated"
		}
		withdraw := !exists || !eligible[card.variantID] || !siteActive
		if _, err := tx.Exec(ctx, `UPDATE public.site_cards SET
			source_status = $2, source_checked_at = now(),
			unpublished_at = CASE WHEN $3 AND is_published THEN now() ELSE unpublished_at END,
			is_published = CASE WHEN $3 THEN false ELSE is_published END
			WHERE id = $1 AND (source_status IS DISTINCT FROM $2
				OR source_checked_at IS NULL OR ($3 AND is_published))`, card.id, status, withdraw); err != nil {
			return fmt.Errorf("update site card source status: %w", err)
		}
	}
	_, err = tx.Exec(ctx, `INSERT INTO public.site_card_source_checks(vehicle_group_id, glass_kind, source_revision, checked_year, source_context)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (vehicle_group_id, glass_kind) DO UPDATE SET source_revision = EXCLUDED.source_revision,
			checked_year = EXCLUDED.checked_year, source_context = EXCLUDED.source_context, checked_at = now()
		WHERE (site_card_source_checks.source_revision, site_card_source_checks.checked_year, site_card_source_checks.source_context)
			IS DISTINCT FROM (EXCLUDED.source_revision, EXCLUDED.checked_year, EXCLUDED.source_context)`,
		preview.VehicleGroupID, preview.GlassKind, sourceRevision, checkedYear, sourceContext)
	if err != nil {
		return fmt.Errorf("save site card source watermark: %w", err)
	}
	return nil
}

func (s *VehicleGroupPhotoService) reconcileSiteCardScopes(ctx context.Context, tx ds.Tx, groupID int, kind string, publishedOnly bool) error {
	rows, err := tx.Query(ctx, `SELECT DISTINCT vehicle_group_id, glass_kind FROM public.site_cards
		WHERE ($1::integer = 0 OR vehicle_group_id = $1) AND ($2::text = '' OR glass_kind = $2)
			AND (NOT $3::boolean OR is_published) ORDER BY vehicle_group_id, glass_kind`, groupID, kind, publishedOnly)
	if err != nil {
		return err
	}
	scopes := make([]VehicleGroupPhotoScopeInput, 0)
	for rows.Next() {
		var scope VehicleGroupPhotoScopeInput
		if err := rows.Scan(&scope.GroupID, &scope.GlassKind); err != nil {
			rows.Close()
			return err
		}
		scopes = append(scopes, scope)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()
	for _, scope := range scopes {
		if err := s.checkSiteCardScope(ctx, tx, scope, false); err != nil {
			return err
		}
	}
	return nil
}

func listSavedSiteCardMetadata(ctx context.Context, tx ds.Tx, input SiteCardListInput, limit int) (*models.SavedSiteCardList, error) {
	result := &models.SavedSiteCardList{Rows: []models.SavedSiteCard{}}
	const filter = ` WHERE ($1::integer = 0 OR card.vehicle_group_id = $1) AND ($2::text = '' OR card.glass_kind = $2)`
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM public.site_cards AS card`+filter, input.VehicleGroupID, input.GlassKind).Scan(&result.Total); err != nil {
		return nil, err
	}
	query := `SELECT ` + savedSiteCardColumns + ` FROM public.site_cards AS card
		JOIN public.vehicle_group_photo_variants AS variant ON variant.id = card.photo_variant_id` + filter + ` ORDER BY card.id`
	args := []any{input.VehicleGroupID, input.GlassKind}
	if limit > 0 {
		query += ` LIMIT $3 OFFSET $4`
		args = append(args, limit, input.Offset)
	}
	rows, err := tx.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var card models.SavedSiteCard
		if err := scanSavedSiteCard(rows, &card); err != nil {
			return nil, err
		}
		result.Rows = append(result.Rows, card)
	}
	return result, rows.Err()
}

func (s *VehicleGroupPhotoService) CheckSiteCards(ctx context.Context, input VehicleGroupPhotoScopeInput) (*models.SavedSiteCardList, error) {
	if err := s.ready(); err != nil {
		return nil, err
	}
	if input.GroupID <= 0 {
		return nil, webapp.BadRequest("vehicle group id must be positive", nil)
	}
	if err := ValidatePhotoGlassKind(input.GlassKind); err != nil {
		return nil, err
	}
	var result *models.SavedSiteCardList
	err := s.withSiteCardTransaction(ctx, func(tx ds.Tx) error {
		if _, err := resolvePhotoGlassKind(ctx, tx, input.GroupID, input.GlassKind); err != nil {
			return err
		}
		if err := s.checkSiteCardScope(ctx, tx, input, true); err != nil {
			return err
		}
		var err error
		result, err = listSavedSiteCardMetadata(ctx, tx, SiteCardListInput{VehicleGroupID: input.GroupID, GlassKind: input.GlassKind}, 0)
		return err
	})
	return result, err
}

func siteCardHasEligibleOffer(card models.SiteCard) bool {
	for _, offer := range card.Offers {
		if offer.IsActive && (offer.OfferIsActive == nil || *offer.OfferIsActive) {
			return true
		}
	}
	return false
}

func siteCardPublicationBlockers(card models.SiteCard) []string {
	blockers := make([]string, 0)
	titleReady, mainReady := false, false
	if !siteCardHasEligibleOffer(card) {
		blockers = append(blockers, "At least one active distributed product or offer is required.")
	}
	for _, section := range card.Sections {
		if section.Code == "glass_title" && section.Status == "ready" && strings.TrimSpace(section.Text) != "" && strings.TrimSpace(card.Title) != "" {
			titleReady = true
		}
		if section.Status == "render_error" {
			blockers = append(blockers, "A text section has a rendering error: "+section.Code)
		}
		for _, image := range section.Images {
			if image.NeedsReview {
				blockers = append(blockers, "A processed image needs review: "+section.Code)
			}
			if section.Code == "main" && section.Status == "ready" && image.SourceScope == "vehicle" && image.Slot == "main" && !image.NeedsReview && strings.TrimSpace(image.ImageURL) != "" && image.GeneratedAt != nil {
				mainReady = true
			}
		}
	}
	for _, offer := range card.Offers {
		for _, generated := range offer.Texts {
			if generated.Status == "render_error" {
				blockers = append(blockers, "An offer text template has a rendering error: "+generated.TemplateCode)
			}
		}
	}
	if !titleReady {
		blockers = append(blockers, "A ready generated glass title is required.")
	}
	if !mainReady {
		blockers = append(blockers, "A processed main image with a public URL is required.")
	}
	return blockers
}

func (s *VehicleGroupPhotoService) PublishSiteCard(ctx context.Context, input SiteCardPublishInput) (*models.SavedSiteCard, error) {
	if err := s.ready(); err != nil {
		return nil, err
	}
	if input.CardID <= 0 {
		return nil, webapp.BadRequest("site card id must be positive", nil)
	}
	var result *models.SavedSiteCard
	var rejected error
	err := s.withSiteCardTransaction(ctx, func(tx ds.Tx) error {
		rejected = nil
		card, err := loadSavedSiteCardMetadata(ctx, tx, "card.id = $1", input.CardID, false)
		if err != nil {
			return err
		}
		if err := s.checkSiteCardScope(ctx, tx, VehicleGroupPhotoScopeInput{GroupID: card.VehicleGroupID, GlassKind: card.GlassKind}, false); err != nil {
			return err
		}
		card, err = loadSavedSiteCardMetadata(ctx, tx, "card.id = $1", input.CardID, true)
		if err != nil {
			return err
		}
		if !card.IsActive || card.SourceStatus != "current" {
			rejected = webapp.Conflict("refresh and save the current active card before publishing", map[string]any{"source_status": card.SourceStatus})
			return nil
		}
		var siteActive bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM public.marketplaces WHERE code = 'site' AND is_active)`).Scan(&siteActive); err != nil {
			return err
		}
		if !siteActive {
			rejected = webapp.Conflict("the site marketplace must be active before publishing", nil)
			return nil
		}
		snapshot, err := readSiteCardContent(ctx, tx, card.ID)
		if err != nil {
			return err
		}
		if len(snapshot.Cards) != 1 {
			return webapp.Internal("saved site card content must contain exactly one card", nil)
		}
		if blockers := siteCardPublicationBlockers(snapshot.Cards[0]); len(blockers) > 0 {
			rejected = webapp.Conflict("the saved card is not ready to publish", map[string]any{"blockers": blockers})
			return nil
		}
		if !card.IsPublished {
			if _, err := tx.Exec(ctx, `UPDATE public.site_cards SET is_published = true,
				published_at = now() WHERE id = $1`, card.ID); err != nil {
				return err
			}
		}
		result, err = loadSavedSiteCardMetadata(ctx, tx, "card.id = $1", input.CardID, false)
		return err
	})
	if err != nil {
		return nil, err
	}
	return result, rejected
}

func (s *VehicleGroupPhotoService) UnpublishSiteCard(ctx context.Context, id int) (*models.SavedSiteCard, error) {
	if err := s.ready(); err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, webapp.BadRequest("site card id must be positive", nil)
	}
	var result *models.SavedSiteCard
	err := s.withSiteCardTransaction(ctx, func(tx ds.Tx) error {
		if _, err := loadSavedSiteCardMetadata(ctx, tx, "card.id = $1", id, true); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE public.site_cards SET is_published = false, unpublished_at = now(), updated_at = now() WHERE id = $1 AND is_published`, id); err != nil {
			return err
		}
		var err error
		result, err = loadSavedSiteCardMetadata(ctx, tx, "card.id = $1", id, false)
		return err
	})
	return result, err
}

func readSiteCardContent(ctx context.Context, tx ds.Tx, cardID int) (*models.SiteCardPreview, error) {
	var data []byte
	if err := tx.QueryRow(ctx, `SELECT content FROM public.site_cards WHERE id = $1`, cardID).Scan(&data); err != nil {
		return nil, err
	}
	snapshot := &models.SiteCardPreview{}
	if err := json.Unmarshal(data, snapshot); err != nil {
		return nil, fmt.Errorf("decode saved site card snapshot: %w", err)
	}
	return snapshot, nil
}

func publicSiteCardVehicle(source models.VehicleGroupPhotoVehicle) models.PublicSiteCardVehicle {
	restylings := append([]int{}, source.RestylingNums...)
	return models.PublicSiteCardVehicle{Name: source.Name, CarName: source.CarName, RussianName: source.RussianName,
		YearFrom: source.YearFrom, YearTo: source.YearTo, RegionCode: source.RegionCode,
		RestylingNums: restylings, BodyTypeName: source.BodyTypeName}
}

func projectPublicSiteCard(saved models.SavedSiteCard, snapshot models.SiteCardPreview) (*models.PublicSiteCard, error) {
	if len(snapshot.Cards) != 1 || !saved.IsPublished || saved.PublishedAt == nil {
		return nil, webapp.Internal("published site card snapshot is invalid", nil)
	}
	card := snapshot.Cards[0]
	result := &models.PublicSiteCard{ContractVersion: 1, ID: saved.ID, Slug: saved.Slug,
		Title: card.Title, GlassKind: card.GlassKind, GlassCaption: card.GlassCaption,
		UpdatedAt: saved.UpdatedAt, PublishedAt: *saved.PublishedAt,
		Vehicle: publicSiteCardVehicle(card.Vehicle), Offers: []models.PublicSiteCardOffer{}, Sections: []models.PublicSiteCardSection{}}
	keys := make(map[int]string)
	for _, offer := range card.Offers {
		if !offer.IsActive || (offer.OfferIsActive != nil && !*offer.OfferIsActive) {
			continue
		}
		key := fmt.Sprintf("offer-%d", len(result.Offers)+1)
		keys[offer.BindingID] = key
		item := models.PublicSiteCardOffer{Key: key, Article: offer.Article, BrandName: offer.BrandName,
			BrandCode: offer.BrandCode, CoverageStatus: offer.CoverageStatus, Coverage: []models.PublicSiteCardCoverage{}}
		for _, coverage := range offer.Coverage {
			item.Coverage = append(item.Coverage, models.PublicSiteCardCoverage{RegionCode: coverage.RegionCode, RestylingNum: coverage.RestylingNum,
				YearFrom: coverage.YearFrom, YearTo: coverage.YearTo, BodyTypeName: coverage.BodyTypeName})
		}
		result.Offers = append(result.Offers, item)
	}
	for _, section := range card.Sections {
		// Incomplete optional sections remain visible in administration only.
		if section.Status != "ready" {
			continue
		}
		item := models.PublicSiteCardSection{Code: section.Code, Order: section.Order, Label: section.Label,
			Type: section.Type, PageNumber: section.PageNumber, LayoutRow: section.LayoutRow,
			LayoutColumn: section.LayoutColumn, LayoutColumns: section.LayoutColumns,
			Text: section.Text, Images: []models.PublicSiteCardImage{}, TextVariants: []models.PublicSiteCardText{}}
		for _, image := range section.Images {
			if image.NeedsReview || strings.TrimSpace(image.ImageURL) == "" {
				continue
			}
			key := ""
			if image.BindingID != nil {
				key = keys[*image.BindingID]
				if key == "" {
					continue
				}
			}
			item.Images = append(item.Images, models.PublicSiteCardImage{ImageURL: image.ImageURL, OfferKey: key})
		}
		for _, text := range section.TextVariants {
			if key := keys[text.BindingID]; key != "" && strings.TrimSpace(text.Text) != "" {
				item.TextVariants = append(item.TextVariants, models.PublicSiteCardText{OfferKey: key, Text: text.Text})
			}
		}
		if strings.TrimSpace(item.Text) == "" && len(item.Images) == 0 && len(item.TextVariants) == 0 {
			continue
		}
		result.Sections = append(result.Sections, item)
	}
	return result, nil
}

const publicSiteCardVisibility = `card.is_published AND variant.is_active AND owner.is_active
	AND EXISTS(SELECT 1 FROM public.marketplaces WHERE code = 'site' AND is_active)`

func (s *VehicleGroupPhotoService) PublicSiteCards(ctx context.Context, input PublicSiteCardListInput) (*models.PublicSiteCardList, error) {
	if err := s.publicSiteCardReady(); err != nil {
		return nil, err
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
	var result *models.PublicSiteCardList
	err = s.withSiteCardTransaction(ctx, func(tx ds.Tx) error {
		// Reconcile every candidate scope before totals and pagination. A removed
		// first row must not hide a still-published card on the next page.
		if err := s.reconcileSiteCardScopes(ctx, tx, 0, input.GlassKind, true); err != nil {
			return err
		}
		result = &models.PublicSiteCardList{ContractVersion: 1, Rows: []models.PublicSiteCardSummary{}, Limit: limit, Offset: input.Offset}
		const joins = ` FROM public.site_cards AS card
			JOIN public.vehicle_group_photo_variants AS variant ON variant.id = card.photo_variant_id
			JOIN public.vehicle_groups AS owner ON owner.id = card.vehicle_group_id `
		const filter = ` WHERE ` + publicSiteCardVisibility + ` AND ($1::text = '' OR card.glass_kind = $1)`
		if err := tx.QueryRow(ctx, `SELECT count(*)`+joins+filter, input.GlassKind).Scan(&result.Total); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT card.id, card.slug, card.is_published, card.published_at, card.updated_at, card.content`+joins+filter+`
			ORDER BY card.id LIMIT $2 OFFSET $3`, input.GlassKind, limit, input.Offset)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var saved models.SavedSiteCard
			var data []byte
			if err := rows.Scan(&saved.ID, &saved.Slug, &saved.IsPublished, &saved.PublishedAt, &saved.UpdatedAt, &data); err != nil {
				return err
			}
			var snapshot models.SiteCardPreview
			if err := json.Unmarshal(data, &snapshot); err != nil {
				return err
			}
			card, err := projectPublicSiteCard(saved, snapshot)
			if err != nil {
				return err
			}
			mainURL := ""
			for _, section := range card.Sections {
				if section.Code == "main" && len(section.Images) > 0 {
					mainURL = section.Images[0].ImageURL
					break
				}
			}
			result.Rows = append(result.Rows, models.PublicSiteCardSummary{ID: card.ID, Slug: card.Slug, Title: card.Title,
				GlassKind: card.GlassKind, GlassCaption: card.GlassCaption, UpdatedAt: card.UpdatedAt,
				PublishedAt: card.PublishedAt, Vehicle: card.Vehicle, MainImageURL: mainURL})
		}
		return rows.Err()
	})
	return result, err
}

func (s *VehicleGroupPhotoService) PublicSiteCard(ctx context.Context, slug string) (*models.PublicSiteCard, error) {
	if err := s.publicSiteCardReady(); err != nil {
		return nil, err
	}
	if len(slug) > 240 || !siteCardSlugPattern.MatchString(slug) {
		return nil, webapp.NotFound("published site card not found", nil)
	}
	var result *models.PublicSiteCard
	err := s.withSiteCardTransaction(ctx, func(tx ds.Tx) error {
		var scope VehicleGroupPhotoScopeInput
		if err := tx.QueryRow(ctx, `SELECT vehicle_group_id, glass_kind FROM public.site_cards WHERE slug = $1`, slug).Scan(&scope.GroupID, &scope.GlassKind); err != nil {
			if errors.Is(err, ds.ErrNoRows) {
				return webapp.NotFound("published site card not found", nil)
			}
			return err
		}
		if err := s.checkSiteCardScope(ctx, tx, scope, false); err != nil {
			return err
		}
		var saved models.SavedSiteCard
		var data []byte
		err := tx.QueryRow(ctx, `SELECT card.id, card.slug, card.is_published, card.published_at, card.updated_at, card.content
			FROM public.site_cards AS card
			JOIN public.vehicle_group_photo_variants AS variant ON variant.id = card.photo_variant_id
			JOIN public.vehicle_groups AS owner ON owner.id = card.vehicle_group_id
			WHERE card.slug = $1 AND `+publicSiteCardVisibility, slug).Scan(&saved.ID, &saved.Slug, &saved.IsPublished, &saved.PublishedAt, &saved.UpdatedAt, &data)
		if errors.Is(err, ds.ErrNoRows) {
			// Commit automatic withdrawal and the comparison watermark even when
			// this slug no longer has a public representation.
			result = nil
			return nil
		}
		if err != nil {
			return err
		}
		var snapshot models.SiteCardPreview
		if err := json.Unmarshal(data, &snapshot); err != nil {
			return err
		}
		result, err = projectPublicSiteCard(saved, snapshot)
		return err
	})
	if err != nil {
		return nil, err
	}
	if result == nil {
		return nil, webapp.NotFound("published site card not found", nil)
	}
	return result, nil
}
