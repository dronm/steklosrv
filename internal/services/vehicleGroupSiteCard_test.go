package services

import (
	"encoding/json"
	"testing"

	"github.com/dronm/steklomarket/internal/cardgen"
	"github.com/dronm/steklomarket/internal/models"
)

func TestSiteCardSectionsPreserveWorkbookSourcesAndPendingRules(t *testing.T) {
	photos := &siteCardPhotoSnapshot{
		Header:  &models.SiteCardImage{MediaAssetID: "header", SourceScope: "bank", Slot: "site_header"},
		Vehicle: map[int]map[string]models.SiteCardImage{41: {"main": {MediaAssetID: "processed-main", NeedsReview: true, ReviewReasons: []string{"changed years"}}}},
		Common: map[string]models.SiteCardImage{
			"equipment_7":         {MediaAssetID: "processed-equipment-7"},
			"equipment_collage_1": {MediaAssetID: "collage-not-in-layout"},
		},
		Group: map[string]models.SiteCardImage{}, Certificates: map[int]models.SiteCardImage{},
	}
	offers := []models.SiteCardOffer{{BindingID: 5, ProductID: 7, Texts: []models.SiteCardOfferText{{CardTemplateID: 10, Blocks: []models.SiteCardTextBlock{
		{Code: "base_description", OutputField: "description", Text: "Combined text cannot fill both cells"},
		{Code: "technical_characteristics", OutputField: "description", Text: "Combined technical text"},
		{Code: "title", OutputField: "title", Text: "Existing offer title is not the site title"},
		{Code: "site_base_intro", OutputField: "description", Text: "Explicit intro rule"},
		{Code: "options", OutputField: "description", Text: "This product's options"},
	}}}}}
	sections := buildSiteCardSections(41, offers, photos)
	if len(sections) != 43 {
		t.Fatalf("sections = %d, want 42 workbook cells plus saved equipment 7", len(sections))
	}
	byCode := make(map[string]models.SiteCardSection)
	for _, section := range sections {
		byCode[section.Code] = section
		if section.Images == nil || section.TextVariants == nil || section.Messages == nil {
			t.Fatalf("section arrays must encode as []: %#v", section)
		}
		for _, image := range section.Images {
			if image.MediaAssetID == "collage-not-in-layout" {
				t.Fatal("collage substituted into a workbook equipment cell")
			}
		}
	}
	if header := byCode["site_header"]; header.Status != "ready" || header.Images[0].MediaAssetID != "header" || header.WorksheetCell != "D3" {
		t.Fatalf("header = %#v", header)
	}
	if main := byCode["main"]; main.Status != "needs_review" || main.Images[0].MediaAssetID != "processed-main" {
		t.Fatalf("main = %#v", main)
	}
	if title := byCode["glass_title"]; title.Status != "missing_source" || title.Source != "vehicle_variant" || len(title.TextVariants) != 0 {
		t.Fatalf("site title must require variant metadata: %#v", title)
	}
	if intro := byCode["base_intro"]; intro.Status != "ready" || intro.TextVariants[0].Text != "Explicit intro rule" {
		t.Fatalf("explicit intro = %#v", intro)
	}
	for _, code := range []string{"base_clarification", "technical_general", "technical_equipment", "technical_certification"} {
		if section := byCode[code]; section.Status != "pending_rules" || len(section.TextVariants) != 0 {
			t.Fatalf("combined block reused for %s: %#v", code, section)
		}
	}
	for _, code := range []string{"purchase_action", "map", "legal_footer"} {
		if section := byCode[code]; section.Status != "pending_configuration" || len(section.Images)+len(section.TextVariants) != 0 {
			t.Fatalf("configuration was invented for %s: %#v", code, section)
		}
	}
	if contacts := byCode["contacts_schedule"]; contacts.Status != "missing_source" || contacts.Source != "work_schedules" || contacts.Text != "" || len(contacts.TextVariants) != 0 {
		t.Fatalf("empty shared contact catalogue = %#v", contacts)
	}
	if len(byCode["options"].TextVariants) != 1 || byCode["options"].TextVariants[0].BindingID != 5 {
		t.Fatal("product text lost its binding provenance")
	}
}

func TestSiteCardCertificatesUseEligibleBindingsAndGroupFallback(t *testing.T) {
	photos := &siteCardPhotoSnapshot{
		Vehicle: map[int]map[string]models.SiteCardImage{}, Common: map[string]models.SiteCardImage{},
		Group:        map[string]models.SiteCardImage{"certificate": {MediaAssetID: "saved-fallback"}},
		Certificates: map[int]models.SiteCardImage{5: {MediaAssetID: "eligible-certificate"}, 99: {MediaAssetID: "unrelated-certificate"}},
	}
	sections := buildSiteCardSections(41, []models.SiteCardOffer{{BindingID: 5}, {BindingID: 6}}, photos)
	for _, section := range sections {
		if section.Code != "certificates" {
			continue
		}
		if len(section.Images) != 2 || section.Images[0].MediaAssetID != "eligible-certificate" || section.Images[1].MediaAssetID != "saved-fallback" {
			t.Fatalf("certificate images = %#v", section.Images)
		}
		return
	}
	t.Fatal("certificate section missing")
}

func TestSiteCardTextBlocksRetainSeparateProductVariantsAndErrors(t *testing.T) {
	template := productOfferTemplateRevision{templateID: 10, revision: 4, snapshot: cardgen.TemplateSnapshot{
		Template: cardgen.SnapshotTemplate{Code: "site-windshield", IsActive: true},
		Blocks: []cardgen.SnapshotBlock{{ID: 11, Code: "site_base_intro", OutputField: "description", IsActive: true,
			Lines: []cardgen.SnapshotLine{{ID: 12, Code: "intro", IsActive: true, TextTemplate: "configured copy"}}}},
	}}
	offers := []models.SiteCardOffer{
		{BindingID: 1, ProductID: 7, Texts: renderSiteCardOfferTexts(cardgen.Input{}, []productOfferTemplateRevision{template})},
		{BindingID: 2, ProductID: 8, Texts: renderSiteCardOfferTexts(cardgen.Input{}, []productOfferTemplateRevision{template})},
	}
	texts := siteCardSectionTexts([]string{"site_base_intro"}, offers)
	if len(texts) != 2 || texts[0].BindingID != 1 || texts[1].BindingID != 2 || texts[0].CardTemplateRevision != 4 {
		t.Fatalf("text variants = %#v", texts)
	}
	template.snapshot.Blocks[0].OutputField = "unsupported"
	failed := renderSiteCardOfferTexts(cardgen.Input{}, []productOfferTemplateRevision{template})
	if len(failed) != 1 || failed[0].Status != "render_error" || len(failed[0].Blocks) != 0 {
		t.Fatalf("render failure lost: %#v", failed)
	}
	if _, err := json.Marshal(failed); err != nil {
		t.Fatal(err)
	}
}

func TestSiteCardVehicleCoverageRetainsExactBodyAndSubgroupIntervals(t *testing.T) {
	yearTo := 2024
	sources := []photoVariantSource{
		{BodyID: 400, SourceVariantID: 208, SourceVehicleGroupID: 42, RegionCode: "WD", RestylingNum: 0, YearFrom: 2020, YearTo: &yearTo, BodyTypeID: 1, BodyTypeName: "sedan"},
		{SourceVariantID: 209, SourceVehicleGroupID: 42, RegionCode: "RU", RestylingNum: 1, YearFrom: 2025},
	}
	calculated := calculatePhotoVariants(sources, "windshield")
	if len(calculated) != 1 {
		t.Fatalf("merged variants = %#v", calculated)
	}
	coverage := siteCardVehicleCoverage(calculated[0].Vehicle, calculated, sources)
	if len(coverage) != 2 || coverage[0].BodyID == nil || *coverage[0].BodyID != 400 || coverage[0].YearFrom != 2020 || coverage[1].BodyID != nil || coverage[1].YearFrom != 2025 {
		t.Fatalf("coverage = %#v", coverage)
	}
	applicability := buildSiteCardVehicleApplicability([]*vehicleGroupBodyAnalogueSource{{
		ID: 208, VehicleGroupID: 42, BrandName: "Toyota", ModelName: "Camry", GenerationCode: "XV70",
		YearFrom: coverage[0].YearFrom, YearTo: coverage[0].YearTo, RegionCode: coverage[0].RegionCode,
		Bodies: []vehicleGroupBodyAnalogueBody{{ID: 400, YearFrom: coverage[0].YearFrom, YearTo: coverage[0].YearTo}},
	}})
	if len(applicability.Details) != 1 || applicability.Details[0] == calculated[0].Vehicle.Name {
		t.Fatalf("product acquired the entire merged page range: %#v", applicability.Details)
	}
}
