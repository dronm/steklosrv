package services

import (
	"reflect"
	"strings"
	"testing"
)

func photoVariantTestYear(value int) *int {
	return &value
}

func photoVariantTestSource(bodyID, sourceGroupID, sourceVariantID int, region string, restyling, bodyType, from, to int) photoVariantSource {
	return photoVariantSource{
		BodyID: bodyID, SourceVehicleGroupID: sourceGroupID, SourceVariantID: sourceVariantID,
		BrandName: "Toyota", ModelName: "Camry", GenerationCode: "XV70", RegionCode: region,
		RestylingNum: restyling, BodyTypeID: bodyType, BodyTypeName: "4D седан",
		YearFrom: from, YearTo: photoVariantTestYear(to),
	}
}

func photoVariantTestBodylessSource(sourceGroupID, sourceVariantID int, region string, restyling, from, to int) photoVariantSource {
	source := photoVariantTestSource(0, sourceGroupID, sourceVariantID, region, restyling, 0, from, to)
	source.BodyTypeName = ""
	return source
}

func TestCalculatePhotoVariantsWorldOverridesRegionsWithinVehicleIdentity(t *testing.T) {
	sources := []photoVariantSource{
		photoVariantTestSource(1, 10, 101, "WD", 0, 1, 2017, 2020),
		photoVariantTestSource(2, 10, 102, "RU", 0, 1, 2018, 2021),
		photoVariantTestSource(3, 10, 103, "CN", 0, 1, 2017, 2020),
		photoVariantTestSource(4, 10, 104, "WD", 1, 1, 2020, 2024),
		photoVariantTestSource(5, 10, 105, "RU", 1, 1, 2021, 2025),
		photoVariantTestSource(6, 20, 201, "JP", 0, 1, 2017, 2020),
		photoVariantTestSource(7, 20, 202, "JP", 1, 1, 2020, 2024),
	}
	sources[5].BrandName, sources[5].ModelName = "Daihatsu", "Altis"
	sources[6].BrandName, sources[6].ModelName = "Daihatsu", "Altis"
	variants := calculatePhotoVariants(sources, "windshield")
	if len(variants) != 2 {
		t.Fatalf("expected Toyota WD and Daihatsu JP, got %#v", variants)
	}
	for _, variant := range variants {
		vehicle := variant.Vehicle
		if !reflect.DeepEqual(vehicle.RestylingNums, []int{0, 1}) {
			t.Errorf("expected combined R0+R1: %#v", vehicle)
		}
		if vehicle.BodyTypeID != nil || vehicle.BodyTypeName != "" {
			t.Errorf("windshield must not retain a body-type split: %#v", vehicle)
		}
		switch vehicle.SourceVehicleGroupID {
		case 10:
			if vehicle.RegionCode != "WD" || vehicle.YearFrom != 2017 || vehicle.YearTo == nil || *vehicle.YearTo != 2025 {
				t.Errorf("world variant must absorb regional years: %#v", vehicle)
			}
			if !reflect.DeepEqual(variant.SourceBodyIDs, []int{1, 2, 3, 4, 5}) {
				t.Errorf("suppressed regions must remain in provenance: %#v", variant.SourceBodyIDs)
			}
		case 20:
			if vehicle.RegionCode != "JP" || vehicle.CarName != "Daihatsu Altis XV70" {
				t.Errorf("world must not suppress a different vehicle identity: %#v", vehicle)
			}
		default:
			t.Errorf("unexpected vehicle identity: %#v", vehicle)
		}
	}
}

func TestCalculatePhotoVariantsBodySplitsDependOnGlassKind(t *testing.T) {
	sources := []photoVariantSource{
		photoVariantTestSource(1, 10, 101, "WD", 0, 1, 2010, 2014),
		photoVariantTestSource(2, 10, 102, "RU", 1, 1, 2014, 2018),
		photoVariantTestSource(3, 10, 103, "JP", 0, 2, 2011, 2015),
		photoVariantTestSource(4, 10, 104, "RU", 1, 2, 2015, 2019),
	}
	sources[2].BodyTypeName, sources[3].BodyTypeName = "5D универсал", "5D универсал"
	for _, kind := range []string{"rear_glass", "side_glass"} {
		variants := calculatePhotoVariants(sources, kind)
		if len(variants) != 3 {
			t.Fatalf("%s expected WD sedan + JP wagon + RU wagon, got %#v", kind, variants)
		}
		for _, variant := range variants {
			vehicle := variant.Vehicle
			if vehicle.BodyTypeID == nil {
				t.Fatalf("%s lost body type: %#v", kind, vehicle)
			}
			if *vehicle.BodyTypeID == 2 && vehicle.RegionCode == "WD" {
				t.Errorf("world sedan must not override wagon markets: %#v", vehicle)
			}
		}
	}
	windshields := calculatePhotoVariants(sources, "windshield")
	if len(windshields) != 1 || windshields[0].Vehicle.RegionCode != "WD" {
		t.Fatalf("windshield must combine body types and worldwide coverage: %#v", windshields)
	}
}

func TestCalculatePhotoVariantsPreservesSparseRestylingsAndOpenYears(t *testing.T) {
	sources := []photoVariantSource{
		photoVariantTestSource(3, 10, 102, "ru", 2, 1, 2021, 2024),
		photoVariantTestSource(1, 10, 101, " RUSSIA ", 0, 1, 2017, 2020),
		photoVariantTestSource(2, 10, 102, "RU", 2, 1, 2021, 2025),
	}
	sources[2].YearTo = nil
	// A repeated body from another traversal path must not duplicate membership.
	sources = append(sources, sources[0])
	variants := calculatePhotoVariants(sources, "windshield")
	if len(variants) != 1 {
		t.Fatalf("expected canonical RU variant: %#v", variants)
	}
	variant := variants[0]
	vehicle := variant.Vehicle
	if vehicle.YearFrom != 2017 || vehicle.YearTo != nil {
		t.Errorf("expected body years 2017 to present: %#v", vehicle)
	}
	if !reflect.DeepEqual(vehicle.RestylingNums, []int{0, 2}) || !strings.Contains(vehicle.Name, "R0+R2") || strings.Contains(vehicle.Name, "R1") {
		t.Errorf("sparse restyling set must not invent R1: %#v", vehicle)
	}
	if !reflect.DeepEqual(variant.SourceBodyIDs, []int{1, 2, 3}) || !reflect.DeepEqual(variant.SourceVariantIDs, []int{101, 102}) {
		t.Errorf("expected sorted unique source membership: %#v", variant)
	}
}

func TestCalculatePhotoVariantsLogicalKeySurvivesApplicabilityEdits(t *testing.T) {
	initial := []photoVariantSource{photoVariantTestSource(1, 10, 101, "RU", 0, 1, 2017, 2020)}
	before := calculatePhotoVariants(initial, "windshield")[0]
	changed := append([]photoVariantSource(nil), initial...)
	changed[0].YearFrom = 2016
	changed = append(changed, photoVariantTestSource(2, 10, 102, "RU", 1, 2, 2020, 2024))
	after := calculatePhotoVariants(changed, "windshield")[0]
	if before.LogicalKey != after.LogicalKey {
		t.Fatalf("years/restyling/body type cannot replace windshield identity: %q -> %q", before.LogicalKey, after.LogicalKey)
	}
	if before.Vehicle.Signature == after.Vehicle.Signature {
		t.Error("changed rendered applicability must change the review signature")
	}
	duplicate := append([]photoVariantSource(nil), initial...)
	redundant := initial[0]
	redundant.BodyID, redundant.SourceVariantID = 9, 109
	duplicate = append(duplicate, redundant)
	if got := calculatePhotoVariants(duplicate, "windshield")[0]; got.Vehicle.Signature != before.Vehicle.Signature {
		t.Error("redundant body provenance must not invalidate identical photo text")
	}
}

func TestCalculatePhotoVariantsNoWorldKeepsRegionsEvenWithMatchingNames(t *testing.T) {
	sources := []photoVariantSource{
		photoVariantTestSource(1, 10, 101, "RU", 0, 1, 2017, 2020),
		photoVariantTestSource(2, 10, 102, "CN", 0, 1, 2017, 2020),
		photoVariantTestSource(3, 20, 201, "RU", 0, 1, 2017, 2020),
	}
	if variants := calculatePhotoVariants(sources, "windshield"); len(variants) != 3 {
		t.Fatalf("no WD: region and source-group identities must remain separate despite equal labels: %#v", variants)
	}
	if variants := calculatePhotoVariants(nil, "windshield"); len(variants) != 0 {
		t.Fatalf("no live sources must produce no active photo variants: %#v", variants)
	}
}

func TestCalculatePhotoVariantsBodylessSubgroupKeepsItsOwnYearsAndIdentity(t *testing.T) {
	source := photoVariantTestBodylessSource(10, 101, "JP", 0, 2006, 2013)
	for _, kind := range []string{"windshield", "rear_glass", "side_glass"} {
		variants := calculatePhotoVariants([]photoVariantSource{source}, kind)
		if len(variants) != 1 {
			t.Fatalf("%s selected subgroup without covered bodies must remain visible: %#v", kind, variants)
		}
		variant := variants[0]
		vehicle := variant.Vehicle
		if vehicle.CarName != "Toyota Camry XV70" || vehicle.RegionCode != "JP" || vehicle.SourceVariantID != 101 {
			t.Errorf("%s subgroup identity was lost: %#v", kind, vehicle)
		}
		if vehicle.YearFrom != 2006 || vehicle.YearTo == nil || *vehicle.YearTo != 2013 || !strings.Contains(vehicle.Name, "2006-2013") {
			t.Errorf("%s bodyless subgroup must use its own fallback years: %#v", kind, vehicle)
		}
		if vehicle.BodyTypeID != nil || vehicle.BodyTypeName != "" || len(variant.SourceBodyIDs) != 0 {
			t.Errorf("%s bodyless source must not invent a body or type: %#v", kind, variant)
		}
		if !reflect.DeepEqual(variant.SourceVariantIDs, []int{101}) {
			t.Errorf("%s must preserve selected subgroup provenance: %#v", kind, variant.SourceVariantIDs)
		}
	}
}

func TestCalculatePhotoVariantsDeduplicatesBodylessSourcesBySubgroup(t *testing.T) {
	sources := []photoVariantSource{
		photoVariantTestBodylessSource(10, 101, "WD", 0, 2006, 2009),
		photoVariantTestBodylessSource(10, 102, "RU", 1, 2009, 2013),
		photoVariantTestBodylessSource(10, 103, "CN", 2, 2013, 2015),
	}
	sources = append(sources, sources[1])
	variants := calculatePhotoVariants(sources, "windshield")
	if len(variants) != 1 {
		t.Fatalf("worldwide selected subgroups must form one vehicle: %#v", variants)
	}
	variant := variants[0]
	if !reflect.DeepEqual(variant.Vehicle.RestylingNums, []int{0, 1, 2}) || !reflect.DeepEqual(variant.SourceVariantIDs, []int{101, 102, 103}) {
		t.Errorf("different bodyless subgroups must not all deduplicate as body ID zero: %#v", variant)
	}
	if variant.Vehicle.YearFrom != 2006 || variant.Vehicle.YearTo == nil || *variant.Vehicle.YearTo != 2015 {
		t.Errorf("fallback subgroup ranges must aggregate normally: %#v", variant.Vehicle)
	}
	if len(variant.SourceBodyIDs) != 0 {
		t.Errorf("body ID zero must not become provenance: %#v", variant.SourceBodyIDs)
	}
}

func TestCalculatePhotoVariantsBodylessFallbackAggregatesWithCoveredBodyYears(t *testing.T) {
	bodyless := photoVariantTestBodylessSource(10, 101, "WD", 0, 2006, 2009)
	body := photoVariantTestSource(1, 10, 102, "RU", 1, 1, 2009, 2013)
	for _, sources := range [][]photoVariantSource{{bodyless, body}, {body, bodyless}} {
		variants := calculatePhotoVariants(sources, "windshield")
		if len(variants) != 1 {
			t.Fatalf("windshield must combine bodyless and body-backed restylings: %#v", variants)
		}
		variant := variants[0]
		if variant.Vehicle.YearFrom != 2006 || variant.Vehicle.YearTo == nil || *variant.Vehicle.YearTo != 2013 {
			t.Errorf("subgroup fallback and actual body interval must combine: %#v", variant.Vehicle)
		}
		if !reflect.DeepEqual(variant.SourceBodyIDs, []int{1}) || !reflect.DeepEqual(variant.SourceVariantIDs, []int{101, 102}) {
			t.Errorf("expected mixed source provenance: %#v", variant)
		}
	}
	bodyless.YearTo = nil
	if vehicle := calculatePhotoVariants([]photoVariantSource{body, bodyless}, "windshield")[0].Vehicle; vehicle.YearTo != nil {
		t.Errorf("an open fallback subgroup interval must remain open: %#v", vehicle)
	}
}

func TestCalculatePhotoVariantsCoveredBodySuppressesSameSubgroupFallback(t *testing.T) {
	bodyless := photoVariantTestBodylessSource(10, 101, "WD", 0, 1990, 2050)
	body := photoVariantTestSource(1, 10, 101, "WD", 0, 1, 2006, 2013)
	for _, kind := range []string{"windshield", "rear_glass"} {
		for _, sources := range [][]photoVariantSource{{bodyless, body}, {body, bodyless}} {
			variants := calculatePhotoVariants(sources, kind)
			if len(variants) != 1 {
				t.Fatalf("%s covered body must suppress its subgroup's unknown-body fallback: %#v", kind, variants)
			}
			vehicle := variants[0].Vehicle
			if vehicle.YearFrom != 2006 || vehicle.YearTo == nil || *vehicle.YearTo != 2013 {
				t.Errorf("%s actual covered body years must replace subgroup fallback: %#v", kind, vehicle)
			}
			if !reflect.DeepEqual(variants[0].SourceBodyIDs, []int{1}) || !reflect.DeepEqual(variants[0].SourceVariantIDs, []int{101}) {
				t.Errorf("%s actual source membership was not retained: %#v", kind, variants[0])
			}
		}
	}
}

func TestCalculatePhotoVariantsNonWindshieldKeepsUnknownBodyBucketSeparate(t *testing.T) {
	sources := []photoVariantSource{
		photoVariantTestBodylessSource(10, 101, "WD", 0, 2006, 2009),
		photoVariantTestSource(1, 10, 102, "JP", 1, 1, 2009, 2013),
	}
	variants := calculatePhotoVariants(sources, "rear_glass")
	if len(variants) != 2 {
		t.Fatalf("unknown body applicability must stay separate from a known rear-glass body: %#v", variants)
	}
	for _, variant := range variants {
		if variant.Vehicle.BodyTypeID == nil && variant.Vehicle.RegionCode != "WD" {
			t.Errorf("unknown body bucket should keep worldwide source identity: %#v", variant)
		}
		if variant.Vehicle.BodyTypeID != nil && variant.Vehicle.RegionCode != "JP" {
			t.Errorf("unknown worldwide body must not override known body markets: %#v", variant)
		}
	}
}

func TestCalculatePhotoVariantsPartialWorldCoverageAbsorbsOtherRestylings(t *testing.T) {
	sources := []photoVariantSource{
		photoVariantTestSource(1, 10, 101, "WD", 0, 1, 2017, 2020),
		photoVariantTestSource(2, 10, 102, "RU", 1, 1, 2020, 2024),
		photoVariantTestSource(3, 10, 103, "CN", 2, 2, 2024, 2025),
	}
	variants := calculatePhotoVariants(sources, "windshield")
	if len(variants) != 1 || variants[0].Vehicle.RegionCode != "WD" || !reflect.DeepEqual(variants[0].Vehicle.RestylingNums, []int{0, 1, 2}) {
		t.Fatalf("worldwide coverage must absorb all regional restylings in the same vehicle bucket: %#v", variants)
	}
	if variants[0].Vehicle.YearTo == nil || *variants[0].Vehicle.YearTo != 2025 {
		t.Fatalf("worldwide years must include regional-only restylings: %#v", variants[0])
	}
}
