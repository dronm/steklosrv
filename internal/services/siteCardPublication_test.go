package services

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/dronm/steklomarket/internal/config"
	"github.com/dronm/steklomarket/internal/models"
)

func publishableSiteCardFixture() models.SiteCard {
	stamp := time.Date(2026, time.October, 15, 2, 0, 0, 0, time.UTC)
	return models.SiteCard{Title: "Лобовое стекло Тойота Камри (2017-24) XV70",
		Offers: []models.SiteCardOffer{{BindingID: 11, IsActive: true}},
		Sections: []models.SiteCardSection{
			{Code: "glass_title", Status: "ready", Text: "Лобовое стекло Тойота Камри (2017-24) XV70"},
			{Code: "main", Status: "ready", Images: []models.SiteCardImage{{SourceScope: "vehicle", Slot: "main", GeneratedAt: &stamp, ImageURL: "/media/main.jpg"}}},
			{Code: "delivery", Status: "pending_rules"},
			{Code: "contacts_schedule", Status: "needs_review", Text: "Incomplete optional contacts"},
		}}
}

func TestSiteCardPublicationRequiresReviewedTitleProcessedMainAndActiveProduct(t *testing.T) {
	if blockers := siteCardPublicationBlockers(publishableSiteCardFixture()); len(blockers) != 0 {
		t.Fatalf("optional incomplete sections blocked publication: %v", blockers)
	}
	for _, test := range []struct {
		name   string
		change func(*models.SiteCard)
	}{
		{"no title", func(card *models.SiteCard) { card.Title = "" }},
		{"title needs review", func(card *models.SiteCard) { card.Sections[0].Status = "needs_review" }},
		{"title placeholder", func(card *models.SiteCard) { card.Sections[0].Text = "  " }},
		{"missing main", func(card *models.SiteCard) { card.Sections[1].Images = nil }},
		{"main has no URL", func(card *models.SiteCard) { card.Sections[1].Images[0].ImageURL = "" }},
		{"unprocessed main", func(card *models.SiteCard) { card.Sections[1].Images[0].GeneratedAt = nil }},
		{"raw main", func(card *models.SiteCard) { card.Sections[1].Images[0].SourceScope = "agc" }},
		{"reviewed main changed", func(card *models.SiteCard) { card.Sections[1].Images[0].NeedsReview = true }},
		{"secondary image needs review", func(card *models.SiteCard) { card.Sections[2].Images = []models.SiteCardImage{{NeedsReview: true}} }},
		{"no products", func(card *models.SiteCard) { card.Offers = nil }},
		{"inactive product", func(card *models.SiteCard) { card.Offers[0].IsActive = false }},
		{"inactive offer", func(card *models.SiteCard) { inactive := false; card.Offers[0].OfferIsActive = &inactive }},
		{"section render error", func(card *models.SiteCard) { card.Sections[2].Status = "render_error" }},
		{"offer render error", func(card *models.SiteCard) {
			card.Offers[0].Texts = []models.SiteCardOfferText{{TemplateCode: "bad", Status: "render_error"}}
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			card := publishableSiteCardFixture()
			test.change(&card)
			if blockers := siteCardPublicationBlockers(card); len(blockers) == 0 {
				t.Fatal("invalid card was accepted for publication")
			}
		})
	}
	// A live distribution does not need a previously generated marketplace offer.
	card := publishableSiteCardFixture()
	if card.Offers[0].ProductOfferID != nil || !siteCardHasEligibleOffer(card) {
		t.Fatal("active distribution incorrectly requires a product offer ID")
	}
}

func TestPublicSiteCardProjectionUsesSoleContentAndStripsEditingDetails(t *testing.T) {
	stamp := time.Date(2026, time.October, 15, 2, 0, 0, 0, time.UTC)
	yearTo := 2024
	active, inactive, bodyID := true, false, 52
	bindingA, bindingB := 11, 22
	card := publishableSiteCardFixture()
	card.GlassKind, card.GlassCaption = "windshield", "лобовое стекло"
	card.Vehicle = models.VehicleGroupPhotoVehicle{ID: 42, SourceVariantID: 66, SourceVehicleGroupID: 43,
		Name: "Toyota Camry XV70", CarName: "Toyota Camry XV70", RussianName: "(Тойота Камри)",
		RegionCode: "WD", RestylingNums: []int{0, 1}, YearFrom: 2017, YearTo: &yearTo,
		Signature: "private-signature", BodyTypeID: &bodyID}
	card.Offers = []models.SiteCardOffer{
		{BindingID: bindingA, ProductID: 2692, ProductOfferID: &bodyID, Article: "123", BrandCode: "AGC", BrandName: "AGC", IsActive: true, OfferIsActive: &active,
			CoverageStatus: "partial", Coverage: []models.SiteCardCoverageTarget{{BodyID: &bodyID, SubgroupID: 66, RegionCode: "RU", RestylingNum: 1, YearFrom: 2021, YearTo: &yearTo, BodyTypeID: &bodyID, BodyTypeName: "седан"}},
			Texts: []models.SiteCardOfferText{{CardTemplateID: 7, TemplateCode: "private", Blocks: []models.SiteCardTextBlock{{Code: "not-a-public-section", Text: "unused internal block"}}}}},
		{BindingID: bindingB, ProductID: 2693, Article: "inactive", IsActive: true, OfferIsActive: &inactive},
		{BindingID: 33, ProductID: 2694, Article: "disabled product", IsActive: false},
	}
	card.Sections = append(card.Sections,
		models.SiteCardSection{Code: "base_intro", Status: "ready", Type: "text", PageNumber: 1, LayoutRow: 44, LayoutColumn: 1, LayoutColumns: 2,
			WorksheetCell: "D44", Source: "private-block-source", Messages: []string{"private diagnostic"},
			TextVariants: []models.SiteCardSectionText{
				{BindingID: bindingA, ProductID: 2692, CardTemplateID: 7, Text: "Product-specific partial applicability"},
				{BindingID: bindingB, ProductID: 2693, Text: "Disabled offer text"},
				{BindingID: 33, ProductID: 2694, Text: "Disabled product text"}}},
		models.SiteCardSection{Code: "certificates", Status: "ready", Type: "image", Images: []models.SiteCardImage{
			{MediaAssetID: "secret-active-asset", ImageURL: "/media/active.jpg", BindingID: &bindingA},
			{MediaAssetID: "secret-inactive-asset", ImageURL: "/media/inactive.jpg", BindingID: &bindingB},
			{ImageURL: "/media/common.jpg"}}},
		models.SiteCardSection{Code: "empty", Status: "ready"})
	card.Diagnostics = []models.SiteCardDiagnostic{{Code: "private", Message: "private diagnostic"}}
	snapshot := models.SiteCardPreview{ContractVersion: 1, VehicleGroupID: 42, Cards: []models.SiteCard{card}, Diagnostics: card.Diagnostics}
	before, _ := json.Marshal(snapshot)
	result, err := projectPublicSiteCard(models.SavedSiteCard{ID: 9, Slug: "permanent-slug", Title: card.Title, IsPublished: true, PublishedAt: &stamp, UpdatedAt: stamp.Add(time.Hour)}, snapshot)
	if err != nil {
		t.Fatal(err)
	}
	if result.Title != card.Title || !result.UpdatedAt.Equal(stamp.Add(time.Hour)) || result.Slug != "permanent-slug" || result.ID != 9 {
		t.Fatalf("projection did not retain published identity/content: %#v", result)
	}
	if len(result.Offers) != 1 || result.Offers[0].Key != "offer-1" || result.Offers[0].Coverage[0].YearFrom != 2021 {
		t.Fatalf("inactive offer filtering or exact applicability lost: %#v", result.Offers)
	}
	sections := make(map[string]models.PublicSiteCardSection)
	for _, section := range result.Sections {
		sections[section.Code] = section
	}
	if _, exists := sections["delivery"]; exists {
		t.Fatal("unfinished placeholder section became public")
	}
	if _, exists := sections["contacts_schedule"]; exists {
		t.Fatal("unreviewed optional text became public")
	}
	if _, exists := sections["empty"]; exists {
		t.Fatal("empty section became public")
	}
	intro := sections["base_intro"]
	if len(intro.TextVariants) != 1 || intro.TextVariants[0].OfferKey != "offer-1" || intro.Text != "" || intro.LayoutColumns != 2 {
		t.Fatalf("per-offer copy was promoted to common text or association/layout lost: %#v", intro)
	}
	certificates := sections["certificates"]
	if len(certificates.Images) != 2 || certificates.Images[0].OfferKey != "offer-1" || certificates.Images[1].OfferKey != "" {
		t.Fatalf("certificate association/filtering: %#v", certificates.Images)
	}
	data, _ := json.Marshal(result)
	var public any
	if err := json.Unmarshal(data, &public); err != nil {
		t.Fatal(err)
	}
	forbidden := map[string]bool{}
	for _, key := range []string{"vehicle_group_id", "photo_variant_id", "binding_id", "product_id", "product_offer_id", "media_asset_id", "body_id", "body_type_id", "subgroup_id", "source_variant_id", "source_vehicle_group_id", "signature", "card_template_id", "card_template_revision", "template_code", "diagnostics", "messages", "needs_review", "review_reasons", "worksheet_cell", "source", "source_scope", "settings", "revision", "current_revision", "published_revision", "published_is_outdated"} {
		forbidden[key] = true
	}
	var check func(any)
	check = func(value any) {
		switch item := value.(type) {
		case map[string]any:
			for key, child := range item {
				if forbidden[key] {
					t.Errorf("private field leaked: %s", key)
				}
				check(child)
			}
		case []any:
			for _, child := range item {
				check(child)
			}
		}
	}
	check(public)
	for _, privateText := range []string{"secret-active-asset", "secret-inactive-asset", "private-signature", "private diagnostic", "unused internal block", "Disabled offer text", "Disabled product text", "/media/inactive.jpg"} {
		if strings.Contains(string(data), privateText) {
			t.Errorf("private content leaked: %s", privateText)
		}
	}
	after, _ := json.Marshal(snapshot)
	if string(before) != string(after) {
		t.Fatal("projection modified the stored content")
	}
	if !reflect.DeepEqual(result.Vehicle.RestylingNums, []int{0, 1}) || result.Vehicle.YearTo == nil || *result.Vehicle.YearTo != 2024 {
		t.Fatalf("vehicle display fields lost: %#v", result.Vehicle)
	}
}

func TestPublicSiteCardProjectionRejectsBrokenPublicationEnvelope(t *testing.T) {
	stamp := time.Now().UTC()
	validSaved := models.SavedSiteCard{PublishedAt: &stamp, IsPublished: true}
	for _, test := range []struct {
		saved models.SavedSiteCard
		cards []models.SiteCard
	}{
		{validSaved, nil},
		{validSaved, []models.SiteCard{{}, {}}},
		{models.SavedSiteCard{PublishedAt: &stamp}, []models.SiteCard{{}}},
		{models.SavedSiteCard{IsPublished: true}, []models.SiteCard{{}}},
	} {
		if _, err := projectPublicSiteCard(test.saved, models.SiteCardPreview{Cards: test.cards}); err == nil {
			t.Fatal("broken publication envelope accepted")
		}
	}
}

func TestSiteCardSourceContextIncludesEffectiveImageURLConfiguration(t *testing.T) {
	s := &VehicleGroupPhotoService{Assets: &MediaAssetService{Config: config.ProductImagesConfig{PublicURLPrefix: "/media/a"}}}
	first := s.siteCardSourceContext()
	if len(first) != 64 || first != s.siteCardSourceContext() {
		t.Fatal("source configuration context is not stable")
	}
	s.Assets.Config.PublicURLPrefix = "/media/b"
	if first == s.siteCardSourceContext() {
		t.Fatal("image URL configuration changes did not invalidate the source comparison")
	}
}
