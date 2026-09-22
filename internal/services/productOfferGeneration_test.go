package services

import (
	"reflect"
	"testing"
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
					ID:           101,
					SeriesCodes:  []string{"XV70"},
					IndexCodes:   []string{"ASV70", "GSV70"},
					YearFrom:     2020,
					YearTo:       intPtr(2020),
					BodyTypeCode: "4D Sed",
					BodyTypeName: "(четырёхдверный седан) 4D Sed / Sedan",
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
