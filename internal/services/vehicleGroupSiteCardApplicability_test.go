package services

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/dronm/ds/v4"
	"github.com/dronm/steklomarket/internal/models"
)

func TestSiteCardApplicabilityMergesOnlyCoveredRestylingsAndRegions(t *testing.T) {
	t.Parallel()
	sources := []*vehicleGroupBodyAnalogueSource{
		siteCardApplicabilityTestSource(10, 42, "Toyota", "Camry", "WD", 0, 2018, intPtr(2020)),
		siteCardApplicabilityTestSource(11, 42, "Toyota", "Camry", "RU", 1, 2021, intPtr(2023)),
		siteCardApplicabilityTestSource(12, 43, "Daihatsu", "Altis", "JP", 0, 2019, intPtr(2021)),
		siteCardApplicabilityTestSource(13, 43, "Daihatsu", "Altis", "JP", 1, 2022, intPtr(2024)),
	}
	got := buildSiteCardVehicleApplicability(sources)
	want := []string{
		"Toyota Camry (XV70) VIII (2018-2023 г.)",
		"Daihatsu Altis (XV70) VIII (2019-2024 г.) Japan Market",
	}
	if !reflect.DeepEqual(got.Compact, want) {
		t.Fatalf("compact applicability = %#v, want %#v", got.Compact, want)
	}
	if !reflect.DeepEqual(got.BrandNames, []string{"Toyota", "Daihatsu"}) || !reflect.DeepEqual(got.VariantIDs, []int{10, 11, 12, 13}) {
		t.Fatalf("canonical makes/subgroups lost: %#v", got)
	}
	// A partially covered product receives only its own target years, even when
	// another offer extends the page's worldwide interval to 2023.
	partial := buildSiteCardVehicleApplicability(sources[:1])
	if !reflect.DeepEqual(partial.Compact, []string{"Toyota Camry (XV70) VIII (2018-2020 г.)"}) {
		t.Fatalf("partial product acquired another offer's years: %#v", partial.Compact)
	}
}

func TestSiteCardApplicabilityKeepsDistinctMarketsWithoutWorldwide(t *testing.T) {
	t.Parallel()
	ru := siteCardApplicabilityTestSource(10, 42, "Toyota", "Camry", "RU", 0, 2018, intPtr(2020))
	ru.RegionName = "Россия"
	jp := siteCardApplicabilityTestSource(11, 42, "Toyota", "Camry", "JP", 1, 2022, nil)
	got := buildSiteCardVehicleApplicability([]*vehicleGroupBodyAnalogueSource{ru, jp})
	want := []string{
		"Toyota Camry (XV70) VIII (2018-2020 г.) Россия",
		"Toyota Camry (XV70) VIII рестайлинг (2022-н.в. г.) Japan Market",
	}
	if !reflect.DeepEqual(got.Compact, want) {
		t.Fatalf("distinct markets = %#v, want %#v", got.Compact, want)
	}
	if !strings.Contains(got.Details[0], "для рынка России") || !strings.Contains(got.Details[1], "для рынка Японии") {
		t.Fatalf("detailed applicability lost market restriction: %#v", got.Details)
	}
}

func TestSiteCardApplicabilityFormatsExactBodiesWithoutClaimingFallbackBodies(t *testing.T) {
	t.Parallel()
	source := siteCardApplicabilityTestSource(10, 42, "Toyota", "Camry", "WD", 0, 2017, intPtr(2024))
	source.BrandNameRus, source.ModelNameRus = "Тойота", "Камри"
	source.Bodies = []vehicleGroupBodyAnalogueBody{{
		ID: 52, SeriesCodes: []string{"XV70"}, IndexCodes: []string{"ASV70", "AXVH70"},
		YearFrom: 2020, YearTo: intPtr(2021), BodyTypeName: "4D Sed",
		BodyTypeDescription: "(четырёхдверный седан) 4D Sed / Sedan",
	}}
	got := buildSiteCardVehicleApplicability([]*vehicleGroupBodyAnalogueSource{source})
	want := "Toyota Camry / Тойота Камри 8 поколение (2020, 2021 годы выпуска) в кузове XV70 (ASV70, AXVH70) 4D Sed / Sedan (четырёхдверный седан)"
	if !reflect.DeepEqual(got.Details, []string{want}) {
		t.Fatalf("exact body detail = %#v, want [%q]", got.Details, want)
	}
	source.Bodies = nil
	got = buildSiteCardVehicleApplicability([]*vehicleGroupBodyAnalogueSource{source})
	if len(got.Details) != 1 || strings.Contains(got.Details[0], "в кузове") || strings.Contains(got.Details[0], "ASV70") || !strings.Contains(got.Details[0], "2024") {
		t.Fatalf("bodyless subgroup fabricated body metadata or lost own years: %#v", got.Details)
	}
}

func TestLoadSiteCardApplicabilityUsesExactTargetsAndBodyYears(t *testing.T) {
	t.Parallel()
	coverage := []models.SiteCardCoverageTarget{siteCardCoverageTestTarget(52, 10, "WD", 0, 2020, intPtr(2021), 1)}
	row := photoVehicleProjectionRows()[0]
	row.YearFrom, row.YearTo = 2020, intPtr(2021)
	row.BodyID = intPtr(52)
	row.BodySeriesCodes, row.BodyIndexCodes = "XV70", "ASV70\x1fAXVH70"
	row.BodyTypeDescription = photoVehicleString("(четырёхдверный седан) 4D Sed / Sedan")
	queryer := &siteCardApplicabilityTestQueryer{groupID: 42, coverage: coverage, rows: []vehicleGroupBodyAnalogueDBRow{row}}
	got, err := loadSiteCardVehicleApplicability(context.Background(), queryer, 42, coverage)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Compact) != 1 || !strings.Contains(got.Compact[0], "2020-2021") || len(got.Details) != 1 || !strings.Contains(got.Details[0], "ASV70, AXVH70") {
		t.Fatalf("exact applicability = %#v", got)
	}
	if !queryer.closed {
		t.Fatal("exact metadata rows were not released")
	}
	queryer.queried = false
	if _, err := loadSiteCardVehicleApplicability(context.Background(), queryer, 42, nil); err != nil || queryer.queried {
		t.Fatalf("empty coverage performed metadata expansion: %v", err)
	}
}

func TestSiteCardApplicabilityMergedYearsRemainOpenEnded(t *testing.T) {
	t.Parallel()
	first := siteCardApplicabilityTestSource(10, 42, "Toyota", "Camry", "WD", 0, 2018, intPtr(2020))
	second := siteCardApplicabilityTestSource(11, 42, "Toyota", "Camry", "WD", 1, 2021, nil)
	got := buildSiteCardVehicleApplicability([]*vehicleGroupBodyAnalogueSource{nil, first, second})
	if !reflect.DeepEqual(got.Compact, []string{"Toyota Camry (XV70) VIII (2018-н.в. г.)"}) {
		t.Fatalf("open-ended interval = %#v", got.Compact)
	}
	if first.YearTo == nil || *first.YearTo != 2020 || first.RestylingNum != 0 {
		t.Fatal("formatting mutated source coverage")
	}
}

func TestSiteCardCompactApplicabilityUsesCoveredSeriesBeforeParentGeneration(t *testing.T) {
	t.Parallel()
	source := siteCardApplicabilityTestSource(10, 42, "Toyota", "Camry", "WD", 0, 2018, intPtr(2020))
	source.GenerationCode = "XV70/XV71/XV72"
	source.Bodies = []vehicleGroupBodyAnalogueBody{
		{ID: 52, SeriesCodes: []string{"XV70"}},
		{ID: 53, SeriesCodes: []string{"XV70"}},
	}
	got := formatSiteCardCompactApplicability([]*vehicleGroupBodyAnalogueSource{source})
	want := []string{"Toyota Camry (XV70) VIII (2018-2020 г.)"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("covered series expanded by parent generation: got %#v, want %#v", got, want)
	}
	for _, bodyless := range []bool{false, true} {
		if bodyless {
			source.Bodies = nil
		} else {
			source.Bodies = []vehicleGroupBodyAnalogueBody{{ID: 52, SeriesCodes: []string{" "}}}
		}
		got = formatSiteCardCompactApplicability([]*vehicleGroupBodyAnalogueSource{source})
		if len(got) != 1 || !strings.Contains(got[0], "XV70/XV71/XV72") {
			t.Fatalf("parent generation fallback missing for bodyless=%t: %#v", bodyless, got)
		}
	}
}

func TestSiteCardDetailedApplicabilityPrefersEachExactBodySeries(t *testing.T) {
	t.Parallel()
	source := siteCardApplicabilityTestSource(10, 42, "Toyota", "Camry", "WD", 0, 2018, intPtr(2020))
	source.GenerationCode = "XV71"
	source.Bodies = []vehicleGroupBodyAnalogueBody{
		{ID: 52, SeriesCodes: []string{"XV70"}, IndexCodes: []string{"ASV70"}, YearFrom: 2018, YearTo: intPtr(2019)},
		{ID: 53, SeriesCodes: []string{"XV72"}, IndexCodes: []string{"AXVH72"}, YearFrom: 2020, YearTo: intPtr(2020)},
	}
	got := buildSiteCardVehicleApplicability([]*vehicleGroupBodyAnalogueSource{source})
	if len(got.Details) != 2 || !strings.Contains(got.Details[0], "в кузове XV70 (ASV70)") || !strings.Contains(got.Details[1], "в кузове XV72 (AXVH72)") {
		t.Fatalf("detailed body labels expanded by parent or sibling series: %#v", got.Details)
	}
	if strings.Contains(strings.Join(got.Details, "\n"), "XV71") {
		t.Fatalf("uncovered parent series leaked into details: %#v", got.Details)
	}
	if source.GenerationCode != "XV71" || !reflect.DeepEqual(source.Bodies[0].SeriesCodes, []string{"XV70"}) || !reflect.DeepEqual(source.Bodies[1].SeriesCodes, []string{"XV72"}) {
		t.Fatal("site detail formatting mutated source generation or body series")
	}
}

func siteCardApplicabilityTestSource(id, groupID int, brand, model, region string, restyling, from int, to *int) *vehicleGroupBodyAnalogueSource {
	return &vehicleGroupBodyAnalogueSource{
		ID: id, VehicleGroupID: groupID, BrandName: brand, ModelName: model,
		GenerationNum: intPtr(8), GenerationNumRoman: "VIII", GenerationCode: "XV70",
		RegionCode: region, RestylingNum: restyling, YearFrom: from, YearTo: to,
	}
}

type siteCardApplicabilityTestQueryer struct {
	ds.Tx
	groupID  int
	coverage []models.SiteCardCoverageTarget
	rows     []vehicleGroupBodyAnalogueDBRow
	queried  bool
	closed   bool
}

func (queryer *siteCardApplicabilityTestQueryer) Query(_ context.Context, query string, args ...any) (ds.Rows, error) {
	queryer.queried = true
	if len(args) != 2 || args[0] != queryer.groupID {
		return nil, fmt.Errorf("unexpected exact applicability arguments: %#v", args)
	}
	var coverage []models.SiteCardCoverageTarget
	if err := json.Unmarshal(args[1].([]byte), &coverage); err != nil || !reflect.DeepEqual(coverage, queryer.coverage) {
		return nil, fmt.Errorf("exact target scope changed: %#v (%v)", coverage, err)
	}
	if !strings.Contains(query, "body.id = target.body_id") || !strings.Contains(query, "body.vehicle_group_variant_id = variant.id") || strings.Contains(query, "vehicle_group_variant_twins") {
		return nil, fmt.Errorf("query expanded applicability beyond exact targets")
	}
	return &siteCardApplicabilityTestRows{queryer: queryer, index: -1}, nil
}

type siteCardApplicabilityTestRows struct {
	queryer *siteCardApplicabilityTestQueryer
	index   int
}

func (rows *siteCardApplicabilityTestRows) Close() error {
	rows.queryer.closed = true
	return nil
}

func (rows *siteCardApplicabilityTestRows) Err() error { return nil }

func (rows *siteCardApplicabilityTestRows) Next() bool {
	rows.index++
	return rows.index < len(rows.queryer.rows)
}

func (rows *siteCardApplicabilityTestRows) Scan(dest ...any) error {
	row := rows.queryer.rows[rows.index]
	values := []any{row.SourceVariantID, row.SourceVehicleGroupID,
		row.BrandName, row.BrandNameRus, row.ModelName, row.ModelNameRus,
		row.GenerationNum, row.GenerationNumRoman, row.GenerationCode,
		row.YearFrom, row.YearTo, row.RegionCode, row.RegionName, row.RegionDescription,
		row.RestylingNum, row.BodyID, row.BodySeriesCodes, row.BodyIndexCodes,
		row.BodyName, row.BodyTypeID, row.BodyTypeName, row.BodyTypeTitle, row.BodyTypeDescription,
	}
	if len(dest) != len(values) {
		return fmt.Errorf("unexpected exact applicability field count: %d, want %d", len(dest), len(values))
	}
	for index, destination := range dest {
		reflect.ValueOf(destination).Elem().Set(reflect.ValueOf(values[index]))
	}
	return nil
}
