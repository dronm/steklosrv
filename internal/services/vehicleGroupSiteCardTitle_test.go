package services

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/dronm/steklomarket/internal/models"
)

func TestSiteCardTitleMatchesUserExamples(t *testing.T) {
	intValue := func(value int) *int { return &value }
	tests := []struct {
		name       string
		caption    string
		brand      string
		model      string
		generation string
		number     *int
		from       int
		to         int
		restylings []int
		region     string
		body       string
		kind       string
		want       string
	}{
		{name: "Camry merged restylings", caption: "лобовое стекло", brand: "Тойота", model: "Камри", generation: "XV70", from: 2017, to: 2024, restylings: []int{0, 1}, region: "WD", want: "Лобовое стекло Тойота Камри (2017-24) XV70"},
		{name: "Camry restyling", caption: "лобовое стекло", brand: "Тойота", model: "Камри", generation: "XV70", from: 2021, to: 2024, restylings: []int{1}, region: "WD", want: "Лобовое стекло Тойота Камри (2021-24) XV70 рест."},
		{name: "Camry Russia", caption: "лобовое стекло", brand: "Тойота", model: "Камри", generation: "XV70", from: 2021, to: 2024, restylings: []int{0}, region: "RU", want: "Лобовое стекло Тойота Камри (2021-24) XV70 для России"},
		{name: "Camry restyling Russia", caption: "лобовое стекло", brand: "Тойота", model: "Камри", generation: "XV70", from: 2021, to: 2024, restylings: []int{1}, region: "RU", want: "Лобовое стекло Тойота Камри (2021-24) XV70 рест. для России"},
		{name: "Focus number", caption: "лобовое стекло", brand: "Форд", model: "Фокус", number: intValue(3), from: 2011, to: 2019, restylings: []int{0, 1}, region: "WD", want: "Лобовое стекло Форд Фокус 3 (2011-19)"},
		{name: "Focus restyling", caption: "лобовое стекло", brand: "Форд", model: "Фокус", number: intValue(3), from: 2015, to: 2019, restylings: []int{1}, region: "WD", want: "Лобовое стекло Форд Фокус 3 (2015-19) рест."},
		{name: "Focus body", caption: "лобовое стекло", brand: "Форд", model: "Фокус", number: intValue(3), from: 2015, to: 2019, restylings: []int{1}, region: "WD", body: "3D хэтчбек", want: "Лобовое стекло Форд Фокус 3 (2015-19) рест., 3D хэтчбек"},
		{name: "Li Auto", caption: "лобовое стекло", brand: "Лисян", model: "Л9", generation: "X01", from: 2022, to: 2026, restylings: []int{0}, region: "WD", want: "Лобовое стекло Лисян Л9 (2022-26) X01"},
		{name: "BMW rear body", caption: "заднее стекло", brand: "БМВ", model: "Х7", generation: "G07", from: 2018, to: 2026, restylings: []int{0}, region: "WD", body: "5D SUV", kind: "rear", want: "Заднее стекло БМВ Х7 (2018-26) G07, 5D SUV"},
		{name: "Audi restyling", caption: "лобовое стекло", brand: "Ауди", model: "Q8", generation: "4M", from: 2023, to: 2026, restylings: []int{1}, region: "WD", want: "Лобовое стекло Ауди Q8 (2023-26) 4M рест."},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			kind := test.kind
			if kind == "" {
				kind = "windshield"
			}
			vehicle := models.VehicleGroupPhotoVehicle{ID: 10, SourceVehicleGroupID: 42, SourceVariantID: 100,
				GlassKind: kind, RegionCode: test.region, RestylingNums: test.restylings, YearFrom: test.from, YearTo: intValue(test.to)}
			naming := siteCardTitleVehicleMetadata{BrandName: "Unused Latin brand", BrandNameRus: test.brand,
				ModelName: "Unused Latin model", ModelNameRus: test.model, BrandDefaultName: "rus", ModelDefaultName: "rus",
				GenerationDescrType: "code", GenerationCode: test.generation, ActiveRestylings: []int{1}}
			if test.number != nil {
				naming.GenerationDescrType, naming.GenerationNumDescrType, naming.GenerationNum = "num", "arab", test.number
			}
			metadata := siteCardTitleMetadata{Vehicles: map[int]siteCardTitleVehicleMetadata{42: naming}, BodyTitles: map[int]string{1: test.body, 2: "другой кузов"}}
			var sources []photoVariantSource
			if test.body != "" {
				vehicle.BodyTypeID = intValue(1)
				sources = []photoVariantSource{
					{BodyID: 1, SourceVehicleGroupID: 42, SourceVariantID: 100, RegionCode: test.region, BodyTypeID: 1, BodyTypeName: "wrong fallback"},
					{BodyID: 2, SourceVehicleGroupID: 42, SourceVariantID: 101, RegionCode: "JP", BodyTypeID: 2},
				}
				if kind == "windshield" {
					// Separate catalogue types can share one concise title. The
					// windshield variant merges them and shows that title once.
					metadata.BodyTitles[2] = test.body
				}
			}
			got := buildSiteCardTitle(test.caption, vehicle, sources, metadata, 2026)
			if got.Status != "ready" || got.Text != test.want || len(got.Diagnostics) != 0 {
				t.Fatalf("title = %#v, want %q", got, test.want)
			}
		})
	}
}

func TestSiteCardTitleHonorsMixedLanguageAndRomanSelections(t *testing.T) {
	metadata := siteCardTitleTestMetadata()
	naming := metadata.Vehicles[42]
	naming.BrandDefaultName, naming.ModelDefaultName = "lat", "rus"
	number := 3
	naming.GenerationDescrType, naming.GenerationNumDescrType, naming.GenerationNum = "num", "rome", &number
	metadata.Vehicles[42] = naming
	got := buildSiteCardTitle("  лобовое\nстекло  ", siteCardTitleTestVehicle(), nil, metadata, 2026)
	if got.Text != "Лобовое стекло Toyota Камри III (2017-24)" || got.Status != "ready" {
		t.Fatalf("mixed language Roman title = %#v", got)
	}
}

func TestSiteCardTitleFormatsOpenSameYearAndCrossCenturyRanges(t *testing.T) {
	for _, test := range []struct {
		name string
		from int
		to   *int
		want string
	}{
		{name: "open", from: 2022, want: "(2022-26)"},
		{name: "same", from: 2024, to: siteCardCoverageTestInt(2024), want: "(2024-24)"},
		{name: "cross century", from: 1998, to: siteCardCoverageTestInt(2004), want: "(1998-04)"},
	} {
		t.Run(test.name, func(t *testing.T) {
			vehicle := siteCardTitleTestVehicle()
			vehicle.YearFrom, vehicle.YearTo = test.from, test.to
			got := buildSiteCardTitle("лобовое стекло", vehicle, nil, siteCardTitleTestMetadata(), 2026)
			if got.Status != "ready" || !strings.Contains(got.Text, test.want) {
				t.Fatalf("years = %#v, want %s", got, test.want)
			}
		})
	}
	vehicle := siteCardTitleTestVehicle()
	vehicle.YearFrom, vehicle.YearTo = 2027, nil
	got := buildSiteCardTitle("лобовое стекло", vehicle, nil, siteCardTitleTestMetadata(), 2026)
	if got.Status != "missing_source" || got.Text != "" || len(got.Diagnostics) != 1 || got.Diagnostics[0].Code != "site_title_years_invalid" {
		t.Fatalf("future open range was fabricated: %#v", got)
	}
}

func TestSiteCardTitleRestylingLabelsUseActiveGenerationAndMergedCoverage(t *testing.T) {
	for _, test := range []struct {
		covered []int
		active  []int
		want    string
	}{
		{[]int{0}, []int{1}, ""},
		{[]int{0, 1, 2}, []int{1, 2}, ""},
		{[]int{1}, []int{1, 1, 1}, "рест."},
		{[]int{2}, []int{2}, "рест."},
		{[]int{1}, []int{1, 2}, "рест. 1"},
		{[]int{2}, []int{1, 2}, "рест. 2"},
		{[]int{2, 1, 2}, []int{1, 2}, "рест. 1+2"},
	} {
		if got := siteCardTitleRestyling(test.covered, test.active); got != test.want {
			t.Fatalf("restyling(%v, %v) = %q, want %q", test.covered, test.active, got, test.want)
		}
	}
}

func TestSiteCardTitleBodySuffixUsesOnlyDistributedTypesAndExactTitle(t *testing.T) {
	vehicle, metadata := siteCardTitleTestVehicle(), siteCardTitleTestMetadata()
	sources := []photoVariantSource{
		{BodyID: 52, SourceVehicleGroupID: 42, BodyTypeID: 1, RegionCode: "WD", BodyTypeName: "Incorrect fallback"},
		{BodyID: 54, SourceVehicleGroupID: 43, BodyTypeID: 2, RegionCode: "WD"},
		{SourceVehicleGroupID: 42, BodyTypeID: 2, RegionCode: "WD"},
	}
	metadata.BodyTitles = map[int]string{1: "4D седан", 2: "5D хэтчбек"}
	if got := buildSiteCardTitle("лобовое стекло", vehicle, sources, metadata, 2026); strings.Contains(got.Text, ",") || got.Status != "ready" {
		t.Fatalf("unrelated vehicle/bodyless source added a suffix: %#v", got)
	}
	sources = append(sources, photoVariantSource{BodyID: 55, SourceVehicleGroupID: 42, BodyTypeID: 2, RegionCode: "RU"})
	got := buildSiteCardTitle("лобовое стекло", vehicle, sources, metadata, 2026)
	if got.Text != "Лобовое стекло Тойота Камри (2017-24) XV70, 4D седан / 5D хэтчбек" || got.Status != "ready" {
		t.Fatalf("merged windshield bodies = %#v", got)
	}
	vehicle.GlassKind, vehicle.BodyTypeID = "rear", siteCardCoverageTestInt(2)
	got = buildSiteCardTitle("заднее стекло", vehicle, sources, metadata, 2026)
	if got.Text != "Заднее стекло Тойота Камри (2017-24) XV70, 5D хэтчбек" || got.Status != "ready" {
		t.Fatalf("separate rear body = %#v", got)
	}
	delete(metadata.BodyTitles, 2)
	got = buildSiteCardTitle("заднее стекло", vehicle, sources, metadata, 2026)
	if got.Status != "needs_review" || strings.Contains(got.Text, ",") || len(got.Diagnostics) == 0 {
		t.Fatalf("missing exact body title was replaced: %#v", got)
	}
}

func TestSiteCardTitleRegionUsesShortRussianCaptionAndReportsUnknown(t *testing.T) {
	regions := map[string]siteCardTitleRegionMetadata{
		"KR": {Description: "(для рынка Кореи)"},
		"AU": {Name: "для Австралии"},
		"ZZ": {Description: "???"},
	}
	for _, test := range []struct{ code, want string }{
		{"WD", ""}, {"GLOBAL", ""}, {"", ""}, {"RUSSIA", "для России"},
		{"CN", "для Китая"}, {"JP", "для Японии"}, {"EU", "для Европы"}, {"NA", "для Северной Америки"},
		{"KR", "для Кореи"}, {"AU", "для Австралии"},
	} {
		got, known := siteCardTitleRegion(test.code, regions)
		if got != test.want || !known {
			t.Fatalf("region(%q) = %q/%v, want %q", test.code, got, known, test.want)
		}
	}
	vehicle := siteCardTitleTestVehicle()
	vehicle.RegionCode = "ZZ"
	metadata := siteCardTitleTestMetadata()
	metadata.Regions = regions
	got := buildSiteCardTitle("лобовое стекло", vehicle, nil, metadata, 2026)
	if got.Status != "needs_review" || strings.Contains(got.Text, "ZZ") || strings.Contains(got.Text, "???") || len(got.Diagnostics) != 1 {
		t.Fatalf("unknown region was invented: %#v", got)
	}
}

func TestSiteCardTitleMissingSelectedMetadataDoesNotFallback(t *testing.T) {
	for _, mutate := range []func(*siteCardTitleVehicleMetadata){
		func(naming *siteCardTitleVehicleMetadata) { naming.BrandNameRus = "" },
		func(naming *siteCardTitleVehicleMetadata) { naming.ModelNameRus = "???" },
		func(naming *siteCardTitleVehicleMetadata) { naming.GenerationCode = "" },
		func(naming *siteCardTitleVehicleMetadata) { naming.ModelDefaultName = "" },
	} {
		metadata := siteCardTitleTestMetadata()
		naming := metadata.Vehicles[42]
		mutate(&naming)
		metadata.Vehicles[42] = naming
		got := buildSiteCardTitle("лобовое стекло", siteCardTitleTestVehicle(), nil, metadata, 2026)
		if got.Status != "missing_source" || got.Text != "" || len(got.Diagnostics) == 0 {
			t.Fatalf("missing selected naming metadata was fabricated: %#v", got)
		}
	}
}

func TestSiteCardTitleSectionUsesCommonTextWithoutOfferIDs(t *testing.T) {
	title := buildSiteCardTitle("лобовое стекло", siteCardTitleTestVehicle(), nil, siteCardTitleTestMetadata(), 2026)
	photos := &siteCardPhotoSnapshot{Titles: map[int]*siteCardTitleContent{10: title}}
	sections := buildSiteCardSections(10, []models.SiteCardOffer{{BindingID: 99}}, photos)
	for _, section := range sections {
		if section.Code != "glass_title" {
			continue
		}
		if section.Source != "vehicle_variant" || section.Status != "ready" || section.Text != title.Text || len(section.TextVariants) != 0 {
			t.Fatalf("title section = %#v", section)
		}
		encoded, err := json.Marshal(models.SiteCard{Title: title.Text})
		if err != nil || !strings.Contains(string(encoded), `"title":"Лобовое стекло`) {
			t.Fatalf("title contract = %s, %v", encoded, err)
		}
		return
	}
	t.Fatal("title section missing")
}

func siteCardTitleTestVehicle() models.VehicleGroupPhotoVehicle {
	return models.VehicleGroupPhotoVehicle{ID: 10, SourceVehicleGroupID: 42, SourceVariantID: 100,
		GlassKind: "windshield", RegionCode: "WD", RestylingNums: []int{0, 1}, YearFrom: 2017, YearTo: siteCardCoverageTestInt(2024)}
}

func siteCardTitleTestMetadata() siteCardTitleMetadata {
	return siteCardTitleMetadata{Vehicles: map[int]siteCardTitleVehicleMetadata{42: {
		BrandName: "Toyota", BrandNameRus: "Тойота", ModelName: "Camry", ModelNameRus: "Камри",
		BrandDefaultName: "rus", ModelDefaultName: "rus", GenerationDescrType: "code", GenerationCode: "XV70", ActiveRestylings: []int{1},
	}}}
}
