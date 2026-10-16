package services

import (
	"reflect"
	"testing"

	"github.com/dronm/steklomarket/internal/models"
)

func TestSiteCardBindingCoverageKeepsExactDistribution(t *testing.T) {
	wd0 := siteCardCoverageTestTarget(100, 10, "WD", 0, 2017, siteCardCoverageTestInt(2020), 1)
	ru0 := siteCardCoverageTestTarget(110, 11, "RU", 0, 2018, siteCardCoverageTestInt(2021), 1)
	wd1 := siteCardCoverageTestTarget(130, 13, "WD", 1, 2021, siteCardCoverageTestInt(2024), 2)
	unrelated := siteCardCoverageTestTarget(999, 10, "WD", 0, 2017, siteCardCoverageTestInt(2020), 1)
	bindings := []siteCardBinding{
		{Offer: models.SiteCardOffer{BindingID: 3}, Targets: []models.SiteCardCoverageTarget{wd0, ru0, wd1}},
		{Offer: models.SiteCardOffer{BindingID: 1}, Targets: []models.SiteCardCoverageTarget{ru0}},
		{Offer: models.SiteCardOffer{BindingID: 4}, Targets: []models.SiteCardCoverageTarget{unrelated}},
		{Offer: models.SiteCardOffer{BindingID: 2}, Targets: []models.SiteCardCoverageTarget{wd0, wd1}},
	}
	got := matchSiteCardBindings("windshield", []models.SiteCardCoverageTarget{wd0, ru0, wd1}, bindings)
	if len(got) != 3 {
		t.Fatalf("matched offers = %#v, want three exact distributions", got)
	}
	for index, expected := range []struct {
		bindingID int
		status    string
		coverage  []models.SiteCardCoverageTarget
	}{
		{1, "partial", []models.SiteCardCoverageTarget{ru0}},
		{2, "partial", []models.SiteCardCoverageTarget{wd0, wd1}},
		{3, "full", []models.SiteCardCoverageTarget{wd0, ru0, wd1}},
	} {
		if got[index].BindingID != expected.bindingID || got[index].CoverageStatus != expected.status || !reflect.DeepEqual(got[index].Coverage, expected.coverage) {
			t.Fatalf("offer %d = %#v, want binding %d status %s coverage %#v", index, got[index], expected.bindingID, expected.status, expected.coverage)
		}
	}
}

func TestSiteCardBindingCoverageBodylessSubgroupsUseTheirOwnYears(t *testing.T) {
	ru0 := siteCardCoverageTestTarget(0, 208, "RU", 0, 2019, siteCardCoverageTestInt(2024), 0)
	ru1 := siteCardCoverageTestTarget(0, 209, "RU", 1, 2025, nil, 0)
	jp := siteCardCoverageTestTarget(0, 66, "JP", 0, 2019, siteCardCoverageTestInt(2024), 0)
	bindings := []siteCardBinding{
		{Offer: models.SiteCardOffer{BindingID: 1}, Targets: []models.SiteCardCoverageTarget{ru0}},
		{Offer: models.SiteCardOffer{BindingID: 2}, Targets: []models.SiteCardCoverageTarget{ru0, ru1}},
		{Offer: models.SiteCardOffer{BindingID: 3}, Targets: []models.SiteCardCoverageTarget{jp}},
	}
	got := matchSiteCardBindings("rear", []models.SiteCardCoverageTarget{ru0, ru1}, bindings)
	if len(got) != 2 || got[0].CoverageStatus != "partial" || got[1].CoverageStatus != "full" {
		t.Fatalf("bodyless matches = %#v, want partial R0 and full R0+R1", got)
	}
	if got[0].Coverage[0].BodyID != nil || got[0].Coverage[0].YearFrom != 2019 || *got[0].Coverage[0].YearTo != 2024 || got[1].Coverage[1].YearTo != nil {
		t.Fatalf("bodyless subgroup coverage lost its exact years: %#v", got)
	}
}

func TestSiteCardBindingCoverageUnmappedBodyDoesNotBecomeFull(t *testing.T) {
	body := siteCardCoverageTestTarget(400, 208, "RU", 2, 2020, siteCardCoverageTestInt(2025), 1)
	subgroup := siteCardCoverageTestTarget(0, 208, "RU", 2, 2019, siteCardCoverageTestInt(2024), 0)
	binding := siteCardBinding{
		Offer:   models.SiteCardOffer{BindingID: 515, ProductID: 2692},
		Targets: []models.SiteCardCoverageTarget{subgroup},
	}
	got := matchSiteCardBindings("windshield", []models.SiteCardCoverageTarget{body}, []siteCardBinding{binding})
	if len(got) != 1 || got[0].CoverageStatus != "partial" || !reflect.DeepEqual(got[0].Coverage, binding.Targets) {
		t.Fatalf("subgroup-only windshield match = %#v, want partial subgroup years", got)
	}
	if len(got[0].Diagnostics) != 1 || got[0].Diagnostics[0].Code != "subgroup_body_coverage_unspecified" {
		t.Fatalf("missing body-coverage explanation: %#v", got[0].Diagnostics)
	}
	for _, kind := range []string{"rear", "side", "roof"} {
		if got := matchSiteCardBindings(kind, []models.SiteCardCoverageTarget{body}, []siteCardBinding{binding}); len(got) != 0 {
			t.Fatalf("bodyless %s product acquired a typed body target: %#v", kind, got)
		}
	}

	binding.Targets = append(binding.Targets, body)
	got = matchSiteCardBindings("windshield", []models.SiteCardCoverageTarget{body}, []siteCardBinding{binding})
	if len(got) != 1 || got[0].CoverageStatus != "full" {
		t.Fatalf("explicit body target did not fully cover source: %#v", got)
	}
}

func TestSiteCardBindingCoverageDoesNotMatchDisjointSubgroupYears(t *testing.T) {
	body := siteCardCoverageTestTarget(400, 208, "RU", 2, 2025, nil, 1)
	subgroup := siteCardCoverageTestTarget(0, 208, "RU", 2, 2019, siteCardCoverageTestInt(2024), 0)
	got := matchSiteCardBindings("windshield", []models.SiteCardCoverageTarget{body}, []siteCardBinding{
		{Offer: models.SiteCardOffer{BindingID: 515}, Targets: []models.SiteCardCoverageTarget{subgroup}},
	})
	if len(got) != 0 {
		t.Fatalf("disjoint subgroup years matched a card: %#v", got)
	}
}

func TestSiteCardBindingCoverageMixedBodiesAndFallbacks(t *testing.T) {
	body := siteCardCoverageTestTarget(100, 10, "WD", 0, 2017, siteCardCoverageTestInt(2020), 1)
	subgroup := siteCardCoverageTestTarget(0, 13, "WD", 1, 2021, siteCardCoverageTestInt(2024), 0)
	bindings := []siteCardBinding{
		{Offer: models.SiteCardOffer{BindingID: 1}, Targets: []models.SiteCardCoverageTarget{body}},
		{Offer: models.SiteCardOffer{BindingID: 2}, Targets: []models.SiteCardCoverageTarget{subgroup}},
		{Offer: models.SiteCardOffer{BindingID: 3}, Targets: []models.SiteCardCoverageTarget{body, subgroup, body}},
	}
	got := matchSiteCardBindings("windshield", []models.SiteCardCoverageTarget{body, subgroup, body}, bindings)
	if len(got) != 3 || got[0].CoverageStatus != "partial" || got[1].CoverageStatus != "partial" || got[2].CoverageStatus != "full" || len(got[2].Coverage) != 2 {
		t.Fatalf("mixed source coverage = %#v, want two partial and one full deduplicated match", got)
	}
}

func TestSiteCardBindingCoverageRetainsOfferActivityAndMissingOffers(t *testing.T) {
	body := siteCardCoverageTestTarget(100, 10, "WD", 0, 2017, nil, 1)
	bindings := []siteCardBinding{
		{Offer: models.SiteCardOffer{BindingID: 1, ProductID: 2, IsActive: true}, Targets: []models.SiteCardCoverageTarget{body}},
		{Offer: models.SiteCardOffer{BindingID: 2, ProductOfferID: siteCardCoverageTestInt(9), ProductID: 3, IsActive: false, OfferIsActive: siteCardCoverageTestBool(false)}, Targets: []models.SiteCardCoverageTarget{body}},
	}
	got := matchSiteCardBindings("windshield", []models.SiteCardCoverageTarget{body}, bindings)
	if len(got) != 2 || got[0].ProductOfferID != nil || got[0].OfferIsActive != nil || !got[0].IsActive || got[1].IsActive || *got[1].OfferIsActive {
		t.Fatalf("draft contract lost missing or inactive offer metadata: %#v", got)
	}
	for _, offer := range got {
		if offer.Texts == nil || offer.Diagnostics == nil {
			t.Fatalf("offer collections must encode as arrays: %#v", offer)
		}
	}
	if got := matchSiteCardBindings("windshield", nil, bindings); got == nil || len(got) != 0 {
		t.Fatalf("zero source targets = %#v, want empty offer array", got)
	}
}

func siteCardCoverageTestTarget(bodyID, subgroupID int, region string, restyling, from int, to *int, bodyTypeID int) models.SiteCardCoverageTarget {
	target := models.SiteCardCoverageTarget{SubgroupID: subgroupID, RegionCode: region, RestylingNum: restyling, YearFrom: from, YearTo: to}
	if bodyID != 0 {
		target.BodyID = siteCardCoverageTestInt(bodyID)
	}
	if bodyTypeID != 0 {
		target.BodyTypeID = siteCardCoverageTestInt(bodyTypeID)
	}
	return target
}

func siteCardCoverageTestInt(value int) *int { return &value }

func siteCardCoverageTestBool(value bool) *bool { return &value }
