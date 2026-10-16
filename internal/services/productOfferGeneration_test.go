package services

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/dronm/ds/v4"
)

func TestDecodeProductOfferFeaturesHonoursFalseValue(t *testing.T) {
	t.Parallel()

	got, err := decodeProductOfferFeatures([]byte(`[
		{"glass_feature_code":"rain_sensor","value":true},
		{"glass_feature_code":"camera_heat","value":false},
		{"glass_feature_code":"adas_camera"},
		{"glass_feature_code":"","value":true}
	]`))
	if err != nil {
		t.Fatalf("decodeProductOfferFeatures(): %v", err)
	}
	want := map[string]bool{
		"rain_sensor": true,
		"adas_camera": true,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected features: got %#v, want %#v", got, want)
	}
}

func TestFormatProductOfferVehicleApplicabilityMergesYearsAndCodes(t *testing.T) {
	t.Parallel()

	sources := []*vehicleGroupBodyAnalogueSource{
		{
			ID:                 1,
			VehicleGroupID:     10,
			BrandName:          "Toyota",
			ModelName:          "Camry",
			GenerationNumRoman: "VIII",
			GenerationCode:     "XV70",
			YearFrom:           2020,
			YearTo:             intPtr(2024),
			RegionCode:         "WD",
			RestylingNum:       1,
			Bodies: []vehicleGroupBodyAnalogueBody{
				{SeriesCodes: []string{"XV70", "71"}},
			},
		},
		{
			ID:                 2,
			VehicleGroupID:     10,
			BrandName:          "Toyota",
			ModelName:          "Camry",
			GenerationNumRoman: "VIII",
			GenerationCode:     "XV70/75",
			YearFrom:           2021,
			YearTo:             intPtr(2023),
			RegionCode:         "China",
			RegionName:         "Китай",
			RestylingNum:       1,
		},
		{
			ID:                 3,
			VehicleGroupID:     20,
			BrandName:          "Daihatsu",
			ModelName:          "Altis",
			GenerationNumRoman: "V",
			GenerationCode:     "XV70/75",
			YearFrom:           2021,
			YearTo:             intPtr(2023),
			RegionCode:         "WD",
			RestylingNum:       1,
		},
	}

	got := formatProductOfferVehicleApplicability(sources)
	want := []string{
		"Toyota Camry (XV70/71/75) VIII рестайлинг (2020-2024 г.)",
		"Daihatsu Altis (XV70/75) V рестайлинг (2021-2023 г.)",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected applicability:\n got: %#v\nwant: %#v", got, want)
	}
}

func TestFormatProductOfferVehicleApplicabilityMergesWorldPerRegion(t *testing.T) {
	t.Parallel()

	source := func(id int, region string, yearFrom int, yearTo int) *vehicleGroupBodyAnalogueSource {
		return &vehicleGroupBodyAnalogueSource{
			ID:                 id,
			VehicleGroupID:     10,
			BrandName:          "Toyota",
			ModelName:          "Camry",
			GenerationNumRoman: "VIII",
			GenerationCode:     "XV70",
			YearFrom:           yearFrom,
			YearTo:             intPtr(yearTo),
			RegionCode:         region,
		}
	}

	got := formatProductOfferVehicleApplicability([]*vehicleGroupBodyAnalogueSource{
		source(1, "WD", 2017, 2018),
		source(2, "China", 2019, 2020),
		source(3, "Russia", 2018, 2021),
	})
	want := []string{
		"Toyota Camry (XV70) VIII (2017-2020 г.) China Market",
		"Toyota Camry (XV70) VIII (2017-2021 г.) Russia Market",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected regional applicability:\n got: %#v\nwant: %#v", got, want)
	}
}

func TestBuildProductOfferVehicleApplicabilityIncludesExpandedBodiesAndVariantIDs(t *testing.T) {
	t.Parallel()

	sources := []*vehicleGroupBodyAnalogueSource{
		{
			ID:             41,
			VehicleGroupID: 10,
			BrandName:      "Toyota",
			BrandNameRus:   "Тойота",
			ModelName:      "Camry",
			ModelNameRus:   "Камри",
			GenerationNum:  intPtr(8),
			GenerationCode: "XV70",
			YearFrom:       2017,
			YearTo:         intPtr(2021),
			RegionCode:     "WD",
			RestylingNum:   0,
			Bodies: []vehicleGroupBodyAnalogueBody{
				{
					ID:                  101,
					SeriesCodes:         []string{"XV70"},
					IndexCodes:          []string{"ASV70", "GSV70"},
					YearFrom:            2020,
					YearTo:              intPtr(2020),
					BodyTypeID:          intPtr(101),
					BodyTypeName:        "4D Sed",
					BodyTypeDescription: "(четырёхдверный седан) 4D Sed / Sedan",
				},
			},
		},
	}

	got := buildProductOfferVehicleApplicability(sources)
	if !reflect.DeepEqual(got.VariantIDs, []int{41}) {
		t.Fatalf("variant IDs = %#v, want [41]", got.VariantIDs)
	}
	wantDetails := []string{
		"Toyota Camry / Тойота Камри 8 поколение (2020 год выпуска) в кузове XV70 (ASV70, GSV70) 4D Sed / Sedan (четырёхдверный седан)",
	}
	if !reflect.DeepEqual(got.Details, wantDetails) {
		t.Fatalf("expanded applicability = %#v, want %#v", got.Details, wantDetails)
	}
	if len(got.Compact) != 1 || got.Compact[0] == "" {
		t.Fatalf("compact applicability = %#v, want one non-empty row", got.Compact)
	}
}

func TestLoadProductOfferVehicleApplicabilityProjectsCatalogueDescription(t *testing.T) {
	t.Parallel()

	rows := photoVehicleProjectionRows()[:1]
	rows[0].BodyTypeTitle = photoVehicleString("4D седан")
	rows[0].BodyTypeDescription = photoVehicleString("(четырёхдверный седан) 4D Sed (Sedan)")
	queryer := &productOfferApplicabilityTestTx{offerID: 19, rows: rows}
	got, err := loadProductOfferVehicleApplicability(context.Background(), queryer, 19)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Details) != 1 || !strings.HasSuffix(got.Details[0], "4D Sed (Sedan) (четырёхдверный седан)") {
		t.Fatalf("offer applicability must retain expanded description rather than the reference label: %#v", got.Details)
	}
	if !reflect.DeepEqual(got.VariantIDs, []int{10}) {
		t.Fatalf("offer applicability IDs = %#v, want [10]", got.VariantIDs)
	}
	if !queryer.closed {
		t.Fatal("offer applicability rows were not released")
	}

	rows[0].BodyTypeID = nil
	rows[0].BodyTypeName = nil
	rows[0].BodyTypeTitle = nil
	rows[0].BodyTypeDescription = nil
	got, err = loadProductOfferVehicleApplicability(context.Background(), &productOfferApplicabilityTestTx{offerID: 19, rows: rows}, 19)
	if err != nil {
		t.Fatal(err)
	}
	want := "Toyota Camry / Тойота Камри 8 поколение (2018, 2019, 2020 годы выпуска) в кузове (XV70)"
	if !reflect.DeepEqual(got.Details, []string{want}) {
		t.Fatalf("offer applicability without a body type = %#v, want [%q]", got.Details, want)
	}
}

type productOfferApplicabilityTestTx struct {
	ds.Tx
	offerID int
	rows    []vehicleGroupBodyAnalogueDBRow
	closed  bool
}

func (tx *productOfferApplicabilityTestTx) Query(_ context.Context, query string, args ...any) (ds.Rows, error) {
	if args[0] != tx.offerID {
		return nil, fmt.Errorf("unexpected product offer ID: %v", args[0])
	}
	if !strings.Contains(query, "ON body_type.id = body.vehicle_body_type_id") || strings.Contains(query, "body_type_code") || strings.Contains(query, "body_type_item") {
		return nil, fmt.Errorf("offer applicability must use the direct body type ID reference")
	}
	return &productOfferApplicabilityTestRows{tx: tx, index: -1}, nil
}

type productOfferApplicabilityTestRows struct {
	tx    *productOfferApplicabilityTestTx
	index int
}

func (rows *productOfferApplicabilityTestRows) Close() error {
	rows.tx.closed = true
	return nil
}

func (rows *productOfferApplicabilityTestRows) Err() error {
	return nil
}

func (rows *productOfferApplicabilityTestRows) Next() bool {
	rows.index++
	return rows.index < len(rows.tx.rows)
}

func (rows *productOfferApplicabilityTestRows) Scan(dest ...any) error {
	row := reflect.ValueOf(rows.tx.rows[rows.index])
	if row.NumField()-1 != len(dest) {
		return fmt.Errorf("unexpected offer applicability field count: %d, want %d", len(dest), row.NumField()-1)
	}
	for index, destination := range dest {
		reflect.ValueOf(destination).Elem().Set(row.Field(index + 1))
	}
	return nil
}
