package services

import "testing"

func intPtr(value int) *int {
	return &value
}

func TestFormatVehicleGroupBodyAnalogueCompactWorkbookFormat(t *testing.T) {
	t.Parallel()

	toyota := &vehicleGroupBodyAnalogueSource{
		BrandName:           "Toyota",
		ModelName:           "Camry",
		GenerationNum:       intPtr(8),
		GenerationNumRoman:  "VIII",
		GenerationCode:      "XV70",
		YearFrom:            2017,
		YearTo:              intPtr(2021),
		RegionCode:          "WD",
		NonWorldRegionCount: 2,
		Bodies: []vehicleGroupBodyAnalogueBody{
			{SeriesCodes: []string{"XV70", "71"}},
		},
	}
	daihatsu := &vehicleGroupBodyAnalogueSource{
		BrandName:           "Daihatsu",
		ModelName:           "Altis",
		GenerationNum:       intPtr(5),
		GenerationNumRoman:  "V",
		GenerationCode:      "XV70",
		YearFrom:            2017,
		YearTo:              intPtr(2021),
		RegionCode:          "Japan",
		NonWorldRegionCount: 1,
		Bodies: []vehicleGroupBodyAnalogueBody{
			{SeriesCodes: []string{"XV70"}},
		},
	}

	got := formatVehicleGroupBodyAnalogueCompact(toyota) + " / " + formatVehicleGroupBodyAnalogueCompact(daihatsu)
	want := "Toyota Camry (XV70/71) VIII (2017-2021 г.) / Daihatsu Altis (XV70) V (2017-2021 г.)"
	if got != want {
		t.Fatalf("unexpected analogue compact text:\n got: %q\nwant: %q", got, want)
	}
}

func TestFormatVehicleGroupBodyAnalogueVehicleWorkbookFormat(t *testing.T) {
	t.Parallel()

	source := &vehicleGroupBodyAnalogueSource{
		BrandName:           "Toyota",
		BrandNameRus:        "Тойота",
		ModelName:           "Camry",
		ModelNameRus:        "Камри",
		GenerationNum:       intPtr(8),
		GenerationNumRoman:  "VIII",
		GenerationCode:      "XV70",
		RegionCode:          "Russia",
		RegionName:          "Россия",
		RegionDescription:   "для рынка России",
		NonWorldRegionCount: 2,
		RestylingNum:        0,
	}
	body := vehicleGroupBodyAnalogueBody{
		SeriesCodes:         []string{"XV70", "71"},
		IndexCodes:          []string{"ASV70", "GSV70", "ASV71"},
		YearFrom:            2018,
		YearTo:              intPtr(2021),
		BodyTypeID:          intPtr(101),
		BodyTypeName:        "4D Sed",
		BodyTypeDescription: "(четырёхдверный седан) 4D Sed / Sedan",
	}

	got := formatVehicleGroupBodyAnalogueVehicle(source, body)
	want := "Toyota Camry / Тойота Камри 8 поколение (2018, 2019, 2020, 2021 годы выпуска) для рынка России в кузове XV70 (ASV70, GSV70, ASV71) 4D Sed / Sedan (четырёхдверный седан)"
	if got != want {
		t.Fatalf("unexpected expanded analogue text:\n got: %q\nwant: %q", got, want)
	}
}

func TestFormatVehicleGroupBodyAnalogueRestylingAndNoIndexes(t *testing.T) {
	t.Parallel()

	source := &vehicleGroupBodyAnalogueSource{
		BrandName:           "Toyota",
		BrandNameRus:        "Тойота",
		ModelName:           "Camry",
		ModelNameRus:        "Камри",
		GenerationNum:       intPtr(8),
		GenerationNumRoman:  "VIII",
		GenerationCode:      "XV70/71",
		YearFrom:            2021,
		YearTo:              intPtr(2023),
		RegionCode:          "China",
		NonWorldRegionCount: 2,
		RestylingNum:        1,
		Bodies: []vehicleGroupBodyAnalogueBody{
			{SeriesCodes: []string{"XV70"}},
		},
	}
	compact := formatVehicleGroupBodyAnalogueCompact(source)
	compactWant := "Toyota Camry (XV70/71) VIII рестайлинг (2021-2023 г.) China Market"
	if compact != compactWant {
		t.Fatalf("unexpected compact restyling text: got %q, want %q", compact, compactWant)
	}

	body := vehicleGroupBodyAnalogueBody{
		SeriesCodes:         []string{"XV70"},
		YearFrom:            2021,
		YearTo:              intPtr(2023),
		Name:                "GR Sport",
		BodyTypeID:          intPtr(101),
		BodyTypeName:        "4D Sed",
		BodyTypeDescription: "(четырёхдверный седан) 4D Sed / Sedan",
	}
	got := formatVehicleGroupBodyAnalogueVehicle(source, body)
	want := "Toyota Camry / Тойота Камри 8 поколение рестайлинг (2021, 2022, 2023 годы выпуска) для рынка Китая в кузове GR Sport (XV70) 4D Sed / Sedan (четырёхдверный седан)"
	if got != want {
		t.Fatalf("unexpected expanded restyling text:\n got: %q\nwant: %q", got, want)
	}
}

func TestFormatCompactYearRangeUsesPresentDayMarker(t *testing.T) {
	t.Parallel()

	if got, want := formatCompactYearRange(2021, nil), "(2021-н.в. г.)"; got != want {
		t.Fatalf("unexpected open year range: got %q, want %q", got, want)
	}
}

func TestExpandedProductionYearsUsesSingularForOneYear(t *testing.T) {
	t.Parallel()

	if got, want := expandedProductionYears(2020, intPtr(2020)), "(2020 год выпуска)"; got != want {
		t.Fatalf("unexpected one-year text: got %q, want %q", got, want)
	}
}

func TestFormatVehicleGroupBodyAnalogueBodyTypeUsesCataloguePresentation(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name string
		body vehicleGroupBodyAnalogueBody
		want string
	}{
		{
			name: "expanded description with workbook synonyms",
			body: vehicleGroupBodyAnalogueBody{
				BodyTypeID: intPtr(101), BodyTypeName: "4D Sed", BodyTypeTitle: "4D седан",
				BodyTypeDescription: "(четырёхдверный седан) 4D Sed (Sedan)",
			},
			want: "4D Sed (Sedan) (четырёхдверный седан)",
		},
		{
			name: "free description does not inject lookup label",
			body: vehicleGroupBodyAnalogueBody{
				BodyTypeID: intPtr(101), BodyTypeName: "4D Sed", BodyTypeTitle: "4D седан",
				BodyTypeDescription: "  Четырёхдверный   седан  ",
			},
			want: "Четырёхдверный седан",
		},
		{
			name: "short name fallback",
			body: vehicleGroupBodyAnalogueBody{
				BodyTypeID: intPtr(101), BodyTypeName: " 4D   Sed ", BodyTypeTitle: "4D седан",
				BodyTypeDescription: "  ",
			},
			want: "4D Sed",
		},
		{
			name: "title fallback when label is unavailable",
			body: vehicleGroupBodyAnalogueBody{BodyTypeTitle: " 4D   седан "},
			want: "4D седан",
		},
		{
			name: "unselected nullable body type",
			body: vehicleGroupBodyAnalogueBody{},
			want: "",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			if got := formatVehicleGroupBodyAnalogueBodyType(test.body); got != test.want {
				t.Fatalf("body type text = %q, want %q", got, test.want)
			}
		})
	}
}
