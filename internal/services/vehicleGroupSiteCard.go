package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/dronm/ds/v4"
	"github.com/dronm/steklomarket/internal/cardgen"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/jackc/pgx/v5/pgconn"
)

type siteCardPhotoSnapshot struct {
	Titles       map[int]*siteCardTitleContent
	Contacts     *siteCardContactContent
	Header       *models.SiteCardImage
	Vehicle      map[int]map[string]models.SiteCardImage
	Common       map[string]models.SiteCardImage
	Group        map[string]models.SiteCardImage
	Certificates map[int]models.SiteCardImage
}

// SiteCards exposes a fresh preview, not a publication record. All source reads
// share one transaction snapshot; only the established Photos cache may change.
func (s *VehicleGroupPhotoService) SiteCards(ctx context.Context, input VehicleGroupPhotoScopeInput) (*models.SiteCardPreview, error) {
	if err := s.ready(); err != nil {
		return nil, err
	}
	pool, id, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, err
	}
	defer s.DB.Release(pool, id)
	for attempt := 0; attempt < 3; attempt++ {
		tx, err := pool.Conn().Begin(ctx)
		if err != nil {
			return nil, err
		}
		_, err = tx.Exec(ctx, "SET TRANSACTION ISOLATION LEVEL REPEATABLE READ")
		var result *models.SiteCardPreview
		if err == nil {
			result, err = s.loadSiteCardPreview(ctx, tx, input)
		}
		if err == nil {
			err = tx.Commit(ctx)
		}
		if err == nil {
			return result, nil
		}
		tx.Rollback(ctx)
		var postgresError *pgconn.PgError
		if !errors.As(err, &postgresError) || postgresError.Code != "40001" || attempt == 2 {
			return nil, err
		}
	}
	return nil, fmt.Errorf("site card snapshot could not be read")
}

func (s *VehicleGroupPhotoService) loadSiteCardPreview(ctx context.Context, tx ds.Tx, input VehicleGroupPhotoScopeInput) (*models.SiteCardPreview, error) {
	if err := lockPhotoVariantSources(ctx, tx); err != nil {
		return nil, err
	}
	kind, err := resolvePhotoGlassKind(ctx, tx, input.GroupID, input.GlassKind)
	if err != nil {
		return nil, err
	}
	vehicles, err := ensurePhotoVariants(ctx, tx, input.GroupID, kind)
	if err != nil {
		return nil, err
	}
	result := &models.SiteCardPreview{
		ContractVersion: 1, MarketplaceCode: "site", VehicleGroupID: input.GroupID,
		GlassKind: kind, GeneratedAt: time.Now().UTC(), Cards: make([]models.SiteCard, 0, len(vehicles)),
		Diagnostics: make([]models.SiteCardDiagnostic, 0),
	}
	var caption string
	var kindID int
	if err := tx.QueryRow(ctx, `SELECT id, photo_caption FROM public.product_kinds WHERE code = $1`, kind).Scan(&kindID, &caption); err != nil {
		return nil, err
	}
	var siteExists, siteActive bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM public.marketplaces WHERE code = 'site'), EXISTS(SELECT 1 FROM public.marketplaces WHERE code = 'site' AND is_active)`).Scan(&siteExists, &siteActive); err != nil {
		return nil, err
	}
	if !siteExists || !siteActive {
		result.Diagnostics = append(result.Diagnostics, models.SiteCardDiagnostic{Code: "site_marketplace_unavailable", Message: "Маркетплейс site отсутствует или выключен. Текстовые правила не применяются."})
	}
	if len(vehicles) == 0 {
		return result, nil
	}
	sources, err := loadPhotoVariantSources(ctx, tx, input.GroupID, kind)
	if err != nil {
		return nil, err
	}
	calculated := calculatePhotoVariants(sources, kind)
	bindings, err := loadSiteCardBindingTargets(ctx, tx, input.GroupID, kind)
	if err != nil {
		return nil, err
	}
	optionContext, err := loadPhotoOptionContext(ctx, tx, input.GroupID, kind)
	if err != nil {
		return nil, err
	}
	photos, err := s.loadSiteCardPhotos(ctx, tx, input.GroupID, kind, caption, vehicles, optionContext)
	if err != nil {
		return nil, err
	}
	photos.Contacts, err = loadSiteCardContacts(ctx, tx)
	if err != nil {
		return nil, err
	}
	result.Diagnostics = append(result.Diagnostics, photos.Contacts.Diagnostics...)
	photos.Titles, err = loadSiteCardTitles(ctx, tx, caption, vehicles, sources, result.GeneratedAt.Year())
	if err != nil {
		return nil, err
	}
	var templates []productOfferTemplateRevision
	if siteActive {
		templates, err = loadSiteCardTemplates(ctx, tx, kindID)
		if err != nil {
			return nil, err
		}
	}
	if len(templates) == 0 {
		result.Diagnostics = append(result.Diagnostics, models.SiteCardDiagnostic{Code: "site_templates_missing", Message: "Нет активных шаблонов карточек site для выбранного типа стекла. Текстовые разделы ожидают правил."})
	}
	inputs := make(map[int]cardgen.Input)
	for _, vehicle := range vehicles {
		coverage := siteCardVehicleCoverage(vehicle, calculated, sources)
		offers := matchSiteCardBindings(kind, coverage, bindings)
		for index := range offers {
			offer := &offers[index]
			if offer.ProductOfferID == nil {
				offer.Diagnostics = append(offer.Diagnostics, models.SiteCardDiagnostic{Code: "product_offer_missing", Message: "Для распределённого товара ещё не создано предложение. Вариант автомобиля сохранён в предварительном просмотре."})
			}
			if !offer.IsActive || (offer.OfferIsActive != nil && !*offer.OfferIsActive) {
				offer.Diagnostics = append(offer.Diagnostics, models.SiteCardDiagnostic{Code: "product_offer_inactive", Message: "Товар или предложение выключено. Здесь показана текущая привязка для проверки."})
			}
			if offer.ProductOfferID == nil || len(templates) == 0 {
				continue
			}
			normalized, exists := inputs[*offer.ProductOfferID]
			if !exists {
				normalized, err = loadProductOfferGenerationBaseInput(ctx, tx, *offer.ProductOfferID)
				if err != nil {
					return nil, err
				}
				inputs[*offer.ProductOfferID] = normalized
			}
			// Replace all applicability fields with this offer's exact distributed
			// targets. A merged page range is never assigned to every product.
			applicability, err := loadSiteCardVehicleApplicability(ctx, tx, input.GroupID, offer.Coverage)
			if err != nil {
				return nil, err
			}
			normalized.VehicleApplicability = applicability.Compact
			normalized.VehicleApplicabilityDetails = applicability.Details
			normalized.VehicleBrandNames = applicability.BrandNames
			normalized.ApplicabilityAnnotations, err = loadProductOfferApplicabilityAnnotations(ctx, tx, applicability.VariantIDs)
			if err != nil {
				return nil, err
			}
			offer.Texts = renderSiteCardOfferTexts(normalized, templates)
			for _, generated := range offer.Texts {
				if generated.Status == "render_error" {
					offer.Diagnostics = append(offer.Diagnostics, models.SiteCardDiagnostic{Code: "site_text_render_error", Message: fmt.Sprintf("Ошибка шаблона %s: %s", generated.TemplateCode, generated.Message)})
				}
			}
		}
		card := models.SiteCard{
			Key: fmt.Sprintf("site:%d:%s:%d", input.GroupID, kind, vehicle.ID), VehicleGroupID: input.GroupID,
			GlassKind: kind, GlassCaption: caption, Vehicle: vehicle, Coverage: coverage, Offers: offers,
			Diagnostics: make([]models.SiteCardDiagnostic, 0),
		}
		card.Sections = buildSiteCardSections(vehicle.ID, offers, photos)
		if title := photos.Titles[vehicle.ID]; title != nil {
			card.Title = title.Text
			card.Diagnostics = append(card.Diagnostics, title.Diagnostics...)
		}
		if len(offers) == 0 {
			card.Diagnostics = append(card.Diagnostics, models.SiteCardDiagnostic{Code: "matching_offers_missing", Message: "Для этого варианта не найдены подтверждённые привязки товаров."})
		}
		result.Cards = append(result.Cards, card)
	}
	return result, nil
}

func siteCardVehicleCoverage(vehicle models.VehicleGroupPhotoVehicle, calculated []calculatedPhotoVariant, sources []photoVariantSource) []models.SiteCardCoverageTarget {
	result := make([]models.SiteCardCoverageTarget, 0)
	for _, current := range calculated {
		if current.Vehicle.Signature != vehicle.Signature {
			continue
		}
		bodyIDs, variantIDs := make(map[int]bool), make(map[int]bool)
		for _, id := range current.SourceBodyIDs {
			bodyIDs[id] = true
		}
		for _, id := range current.SourceVariantIDs {
			variantIDs[id] = true
		}
		seen := make(map[string]bool)
		for _, source := range sources {
			if (source.BodyID > 0 && !bodyIDs[source.BodyID]) || (source.BodyID == 0 && !variantIDs[source.SourceVariantID]) {
				continue
			}
			key := fmt.Sprintf("%d/%d", source.BodyID, source.SourceVariantID)
			if seen[key] {
				continue
			}
			seen[key] = true
			target := models.SiteCardCoverageTarget{
				SubgroupID: source.SourceVariantID, RegionCode: canonicalPhotoVariantRegion(source.RegionCode),
				RestylingNum: source.RestylingNum, YearFrom: source.YearFrom, YearTo: source.YearTo, BodyTypeName: source.BodyTypeName,
			}
			if source.BodyID > 0 {
				id := source.BodyID
				target.BodyID = &id
			}
			if source.BodyTypeID > 0 {
				id := source.BodyTypeID
				target.BodyTypeID = &id
			}
			result = append(result, target)
		}
		break
	}
	return result
}

func loadSiteCardTemplates(ctx context.Context, tx ds.Tx, kindID int) ([]productOfferTemplateRevision, error) {
	rows, err := tx.Query(ctx, `
		SELECT template.id, template.revision, template.marketplace_code, revision.snapshot
		FROM public.card_templates AS template
		JOIN public.card_template_revisions AS revision ON revision.card_template_id = template.id AND revision.revision = template.revision
		JOIN public.marketplaces AS marketplace ON marketplace.code = template.marketplace_code AND marketplace.is_active
		WHERE template.is_active AND template.marketplace_code = 'site'
			AND (template.product_kind_id IS NULL OR template.product_kind_id = $1)
		ORDER BY template.id
	`, kindID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]productOfferTemplateRevision, 0)
	for rows.Next() {
		var template productOfferTemplateRevision
		var raw []byte
		if err := rows.Scan(&template.templateID, &template.revision, &template.marketplaceCode, &raw); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(raw, &template.snapshot); err != nil {
			return nil, err
		}
		result = append(result, template)
	}
	return result, rows.Err()
}

func renderSiteCardOfferTexts(input cardgen.Input, templates []productOfferTemplateRevision) []models.SiteCardOfferText {
	result := make([]models.SiteCardOfferText, 0, len(templates))
	engine := cardgen.NewEngine()
	for _, template := range templates {
		item := models.SiteCardOfferText{CardTemplateID: template.templateID, CardTemplateRevision: template.revision,
			TemplateCode: template.snapshot.Template.Code, Status: "ready", Blocks: make([]models.SiteCardTextBlock, 0)}
		blocks, err := engine.RenderBlocks(template.snapshot, input)
		if err != nil {
			item.Status, item.Message = "render_error", err.Error()
		} else {
			for _, block := range blocks {
				item.Blocks = append(item.Blocks, models.SiteCardTextBlock{ID: block.ID, Code: block.Code, OutputField: block.OutputField,
					SortOrder: block.SortOrder, SeparatorBefore: block.SeparatorBefore, Text: block.Text})
			}
		}
		result = append(result, item)
	}
	return result
}

func (s *VehicleGroupPhotoService) loadSiteCardPhotos(ctx context.Context, tx ds.Tx, groupID int, kind, caption string, vehicles []models.VehicleGroupPhotoVehicle, optionContext *models.VehicleGroupPhotoOptionContext) (*siteCardPhotoSnapshot, error) {
	result := &siteCardPhotoSnapshot{Vehicle: make(map[int]map[string]models.SiteCardImage), Common: make(map[string]models.SiteCardImage),
		Group: make(map[string]models.SiteCardImage), Certificates: make(map[int]models.SiteCardImage)}
	var headerID, headerPath string
	err := tx.QueryRow(ctx, `SELECT entry.media_asset_id, asset.stored_path FROM public.media_bank_entries AS entry JOIN public.media_assets AS asset ON asset.id = entry.media_asset_id WHERE entry.code = 'site_header' AND entry.is_active`).Scan(&headerID, &headerPath)
	if err == nil {
		result.Header = &models.SiteCardImage{MediaAssetID: headerID, ImageURL: s.Assets.publicURL(headerPath), SourceScope: "bank", Slot: "site_header", ReviewReasons: []string{}}
	} else if !errors.Is(err, ds.ErrNoRows) {
		return nil, err
	}
	// Each branch reads the persisted left-side result. AGC carousel items,
	// templates, temporary uploads and archived variants are never selected.
	rows, err := tx.Query(ctx, `
		SELECT saved.scope, saved.vehicle_id, saved.binding_id, saved.slot, saved.media_asset_id,
			asset.stored_path, saved.generated_at, saved.settings
		FROM (
			SELECT 'vehicle'::text AS scope, photo.photo_variant_id AS vehicle_id, 0 AS binding_id,
				photo.slot, photo.media_asset_id, photo.generated_at, photo.settings
			FROM public.vehicle_group_vehicle_photos AS photo
			JOIN public.vehicle_group_photo_variants AS variant ON variant.id = photo.photo_variant_id AND variant.vehicle_group_id = photo.vehicle_group_id
			WHERE photo.vehicle_group_id = $1 AND variant.glass_kind = $2 AND variant.is_active
			UNION ALL
			SELECT 'common', 0, 0, photo.slot, photo.media_asset_id, photo.generated_at, photo.settings
			FROM public.vehicle_group_common_photos AS photo WHERE photo.vehicle_group_id = $1 AND photo.glass_kind = $2
			UNION ALL
			SELECT 'group', 0, 0, photo.slot, photo.media_asset_id, photo.generated_at, '{}'::jsonb
			FROM public.vehicle_group_photo_slots AS photo WHERE photo.vehicle_group_id = $1
			UNION ALL
			SELECT 'certificate', 0, photo.binding_id, 'certificate', photo.media_asset_id, photo.generated_at, '{}'::jsonb
			FROM public.vehicle_group_certificate_photos AS photo
			JOIN public.product_vehicle_groups AS binding ON binding.id = photo.binding_id
			JOIN public.products AS product ON product.id = binding.product_id
			JOIN public.product_kinds AS kind ON kind.id = product.product_kind_id
			WHERE binding.vehicle_group_id = $1 AND kind.code = $2
		) AS saved
		JOIN public.media_assets AS asset ON asset.id = saved.media_asset_id
		ORDER BY saved.scope, saved.vehicle_id, saved.binding_id, saved.slot
	`, groupID, kind)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var image models.SiteCardImage
		var vehicleID, bindingID int
		var path string
		var settings []byte
		if err := rows.Scan(&image.SourceScope, &vehicleID, &bindingID, &image.Slot, &image.MediaAssetID, &path, &image.GeneratedAt, &settings); err != nil {
			return nil, err
		}
		if image.SourceScope == "common" && image.Slot == "options_external" && !outsidePhotoApplicable(optionContext) {
			continue
		}
		image.ImageURL, image.ReviewReasons = s.Assets.publicURL(path), []string{}
		if image.SourceScope == "vehicle" || image.SourceScope == "common" {
			_, image.ReviewReasons = photoOptionReview(image.Slot, settings, optionContext)
		}
		switch image.SourceScope {
		case "vehicle":
			vehicle, err := findPhotoVariant(vehicles, vehicleID)
			if err != nil {
				return nil, err
			}
			image.ReviewReasons = append(image.ReviewReasons, photoVehicleReview(image.Slot, settings, vehicle.Signature, caption)...)
			image.NeedsReview = len(image.ReviewReasons) > 0
			if result.Vehicle[vehicleID] == nil {
				result.Vehicle[vehicleID] = make(map[string]models.SiteCardImage)
			}
			result.Vehicle[vehicleID][image.Slot] = image
		case "common":
			image.NeedsReview = len(image.ReviewReasons) > 0
			result.Common[image.Slot] = image
		case "group":
			result.Group[image.Slot] = image
		case "certificate":
			image.BindingID = &bindingID
			result.Certificates[bindingID] = image
		}
	}
	return result, rows.Err()
}

func buildSiteCardSections(vehicleID int, offers []models.SiteCardOffer, photos *siteCardPhotoSnapshot) []models.SiteCardSection {
	result := make([]models.SiteCardSection, 0, len(siteCardSections)+4)
	for _, definition := range siteCardSections {
		section := models.SiteCardSection{
			Code: definition.Code, Order: len(result) + 1, Label: definition.Label, Type: definition.Type,
			Source: definition.Scope + ":" + definition.Slot, Status: "pending_rules", PageNumber: definition.Page,
			LayoutRow: definition.Row, LayoutColumn: definition.Column, LayoutColumns: definition.Columns, WorksheetCell: definition.Cell,
			Images: []models.SiteCardImage{}, TextVariants: []models.SiteCardSectionText{}, Messages: []string{},
		}
		if definition.Code == "contacts_schedule" {
			section.Source = "work_schedules"
			contacts := photos.Contacts
			if contacts == nil {
				contacts = buildSiteCardContactContent(nil)
			}
			section.Text, section.Status = contacts.Text, contacts.Status
			section.Messages = append(section.Messages, contacts.Messages...)
		} else if definition.Type == "title" {
			section.Source = "vehicle_variant"
			section.Status = "missing_source"
			if title := photos.Titles[vehicleID]; title != nil {
				section.Text, section.Status = title.Text, title.Status
				section.Messages = append(section.Messages, title.Messages...)
			} else {
				section.Messages = append(section.Messages, "Не найдены данные для заголовка варианта автомобиля.")
			}
		} else if definition.Scope == "site_configuration" && definition.Type != "text" && definition.Type != "legal" {
			section.Status = "pending_configuration"
			section.Messages = append(section.Messages, "Источник и правила этого раздела ещё не настроены.")
		} else if definition.Type == "image" {
			section.Status = "missing_source"
			var image models.SiteCardImage
			var exists bool
			switch definition.Scope {
			case "bank":
				if photos.Header != nil {
					image, exists = *photos.Header, true
				}
			case "vehicle":
				image, exists = photos.Vehicle[vehicleID][definition.Slot]
			case "common":
				image, exists = photos.Common[definition.Slot]
			case "group":
				image, exists = photos.Group[definition.Slot]
			case "certificate":
				seen := make(map[string]bool)
				needsFallback := len(offers) == 0
				for _, offer := range offers {
					if current, found := photos.Certificates[offer.BindingID]; found {
						key := fmt.Sprintf("%d/%s", offer.BindingID, current.MediaAssetID)
						if !seen[key] {
							seen[key] = true
							section.Images = append(section.Images, current)
						}
					} else {
						needsFallback = true
					}
				}
				if needsFallback {
					image, exists = photos.Group["certificate"]
				}
			}
			if exists {
				section.Images = append(section.Images, image)
			}
			if len(section.Images) > 0 {
				section.Status = "ready"
				for _, current := range section.Images {
					if current.NeedsReview {
						section.Status = "needs_review"
					}
				}
			}
		} else {
			section.Source = "card_template_blocks:" + strings.Join(definition.BlockCodes, "|")
			section.TextVariants = siteCardSectionTexts(definition.BlockCodes, offers)
			if len(section.TextVariants) > 0 {
				section.Status = "ready"
			} else {
				if definition.Scope == "site_configuration" {
					section.Status = "pending_configuration"
				}
				failed, succeeded := false, false
				for _, offer := range offers {
					for _, generated := range offer.Texts {
						if generated.Status == "render_error" {
							failed = true
							section.Messages = append(section.Messages, fmt.Sprintf("Ошибка шаблона %s для товара %s: %s", generated.TemplateCode, offer.Article, generated.Message))
						} else {
							succeeded = true
						}
					}
				}
				if failed && !succeeded {
					section.Status = "render_error"
				} else {
					section.Messages = append(section.Messages, "Не заданы подходящие правила раздела в активном шаблоне site.")
				}
			}
		}
		result = append(result, section)
		if definition.Code == "equipment_6" {
			for number := 7; number <= 10; number++ {
				slot := fmt.Sprintf("equipment_%d", number)
				if image, exists := photos.Common[slot]; exists {
					status := "ready"
					if image.NeedsReview {
						status = "needs_review"
					}
					result = append(result, models.SiteCardSection{Code: slot, Order: len(result) + 1, Label: fmt.Sprintf("ФОТО ОСНАЩЕНИЯ № %d", number), Type: "image", Source: "common:" + slot, Status: status, PageNumber: 4, LayoutRow: 206 + (number-7)/3, LayoutColumn: 1 + (number-7)%3, LayoutColumns: 3, WorksheetCell: "", Images: []models.SiteCardImage{image}, TextVariants: []models.SiteCardSectionText{}, Messages: []string{}})
				}
			}
		}
	}
	return result
}

func siteCardSectionTexts(codes []string, offers []models.SiteCardOffer) []models.SiteCardSectionText {
	result := make([]models.SiteCardSectionText, 0)
	for _, offer := range offers {
		for _, template := range offer.Texts {
			// Explicit site_* blocks take precedence within each template; do
			// not duplicate legacy combined blocks into unrelated layout cells.
			for _, code := range codes {
				found := false
				for _, block := range template.Blocks {
					if block.Code != code || block.OutputField != "description" || strings.TrimSpace(block.Text) == "" {
						continue
					}
					result = append(result, models.SiteCardSectionText{BindingID: offer.BindingID, ProductOfferID: offer.ProductOfferID, ProductID: offer.ProductID,
						CardTemplateID: template.CardTemplateID, CardTemplateRevision: template.CardTemplateRevision, BlockCode: block.Code, Text: block.Text})
					found = true
				}
				if found {
					break
				}
			}
		}
	}
	return result
}
