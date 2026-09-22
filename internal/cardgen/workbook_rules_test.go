package cardgen

import "testing"

func TestWorkbookApplicabilityIntro(t *testing.T) {
	got, err := renderApplicabilityIntro(Input{
		EurocodeGlassTypeCode: "A",
		Brand: Brand{
			Name:        "AGC Automotive",
			CountryName: "Япония",
		},
		ProductClassCodes: []string{"ARG"},
	}, SnapshotLine{})
	if err != nil {
		t.Fatalf("renderApplicabilityIntro(): %v", err)
	}

	want := "Данное ветровое стекло оригинального производителя AGC Automotive (Япония) точно подходит для следующих моделей машин:"
	if got != want {
		t.Fatalf("renderApplicabilityIntro() = %q, want %q", got, want)
	}
}

func TestWorkbookApplicabilityVehicles(t *testing.T) {
	tests := []struct {
		name  string
		input Input
		want  string
	}{
		{
			name: "formats filters and deduplicates bodies",
			input: Input{VehicleApplicabilityDetails: []string{
				" Toyota Camry / Тойота Камри 8 поколение (2017, 2018, 2019, 2020, 2021 годы выпуска) в кузове XV70 ",
				"Lexus ES 7 поколение (2018, 2019, 2020 годы выпуска) в кузове XZ10;",
				"toyota camry / тойота камри 8 поколение (2017, 2018, 2019, 2020, 2021 годы выпуска) в кузове xv70;",
				"  ",
			}},
			want: "Toyota Camry / Тойота Камри 8 поколение (2017, 2018, 2019, 2020, 2021 годы выпуска) в кузове XV70;\n" +
				"Lexus ES 7 поколение (2018, 2019, 2020 годы выпуска) в кузове XZ10;",
		},
		{
			name:  "empty body list",
			input: Input{},
			want:  "",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := renderApplicabilityVehicles(test.input, SnapshotLine{})
			if err != nil {
				t.Fatalf("renderApplicabilityVehicles(): %v", err)
			}
			if got != test.want {
				t.Fatalf("renderApplicabilityVehicles() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestWorkbookApplicabilitySteering(t *testing.T) {
	tests := []struct {
		code string
		want string
	}{
		{code: "L", want: "данное автостекло устанавливается только на модели с левым расположением руля;"},
		{code: "LHD", want: "данное автостекло устанавливается только на модели с левым расположением руля;"},
		{code: "R", want: "данное автостекло устанавливается только на модели с правым расположением руля;"},
		{code: "RHD", want: "данное автостекло устанавливается только на модели с правым расположением руля;"},
		{code: "", want: ""},
	}

	for _, test := range tests {
		t.Run(test.code, func(t *testing.T) {
			got, err := renderApplicabilitySteering(Input{SteeringPositionCode: test.code}, SnapshotLine{})
			if err != nil {
				t.Fatalf("renderApplicabilitySteering(): %v", err)
			}
			if got != test.want {
				t.Fatalf("renderApplicabilitySteering() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestWorkbookApplicabilityAnnotations(t *testing.T) {
	got, err := renderApplicabilityAnnotations(Input{
		Features: map[string]bool{"adas_camera": true},
		ApplicabilityAnnotations: []ApplicabilityAnnotation{
			{
				ColumnCode:  "camera_count",
				Condition:   "для моделей после рестайлинга",
				Differences: "(камера стала меньше)",
				Features:    "— до рестайлинга камера была больше по размеру",
			},
			{ColumnCode: "camera_count", Condition: "Подходит только для автомобилей с камерой ADAS"},
			{ColumnCode: "camera_count", Condition: "подходит для двух поколений"},
			{ColumnCode: "camera_count", Condition: "   ", Differences: "ignored", Features: "ignored"},
			// Variant annotations can describe an absent option. ColumnCode is
			// provenance, not a positive product-property predicate.
			{ColumnCode: "wiper_heat", Condition: "для автомобилей без обогрева зоны дворников"},
		},
	}, SnapshotLine{})
	if err != nil {
		t.Fatalf("renderApplicabilityAnnotations(): %v", err)
	}

	want := "подходит только для моделей после рестайлинга (камера стала меньше) - до рестайлинга камера была больше по размеру\n" +
		"Подходит только для автомобилей с камерой ADAS\n" +
		"подходит только для двух поколений\n" +
		"подходит только для автомобилей без обогрева зоны дворников"
	if got != want {
		t.Fatalf("renderApplicabilityAnnotations() = %q, want %q", got, want)
	}

	empty, err := renderApplicabilityAnnotations(Input{
		ApplicabilityAnnotations: []ApplicabilityAnnotation{{ColumnCode: "camera_count", Condition: " "}},
	}, SnapshotLine{})
	if err != nil {
		t.Fatalf("renderApplicabilityAnnotations(empty): %v", err)
	}
	if empty != "" {
		t.Fatalf("renderApplicabilityAnnotations(empty) = %q, want empty string", empty)
	}
}

func TestWorkbookApplicabilityCalibration(t *testing.T) {
	tests := []struct {
		name  string
		input Input
		want  string
	}{
		{
			name: "catalogue code",
			input: Input{Parameters: map[string]Parameter{
				"camera_calibration": {Codes: []string{"static_dynamic"}},
			}},
			want: "Важно: после замены стекла для корректной работы всех система помощи водителю ADAS необходимы статическая и динамическая калибровки камеры!",
		},
		{
			name: "description fallback",
			input: Input{Parameters: map[string]Parameter{
				"camera_calibration": {Descriptions: []string{"индивидуальная калибровка обязательна"}},
			}},
			want: "Важно: индивидуальная калибровка обязательна!",
		},
		{
			name:  "empty calibration",
			input: Input{},
			want:  "",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := renderApplicabilityCalibration(test.input, SnapshotLine{})
			if err != nil {
				t.Fatalf("renderApplicabilityCalibration(): %v", err)
			}
			if got != test.want {
				t.Fatalf("renderApplicabilityCalibration() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestWorkbookOptionSunStrip(t *testing.T) {
	const want = "- солнцезащитная полоса (светофильтр, расположенный в верхней части ветрового стекла, снижающий интенсивность солнечного света, тем самым, обеспечивая защиту глаз, особенно в зимнее время, когда солнце длительное время находится на уровне глаз. На стёклах оригинальных производителей солнцезащитная полоса выполнена в виде цветного градиента, плавно переходящего в цвет стекла, высота всегда чётко сертифицирована по ГОСТу);"

	for _, input := range []Input{
		{SunStripColorName: "голубая"},
		{SunStripMarketplaceName: "солнцезащитная полоса, цвет - голубой"},
	} {
		got, err := renderOptionSunStrip(input, SnapshotLine{})
		if err != nil {
			t.Fatalf("renderOptionSunStrip(): %v", err)
		}
		if got != want {
			t.Fatalf("renderOptionSunStrip() = %q, want %q", got, want)
		}
	}

	empty, err := renderOptionSunStrip(Input{}, SnapshotLine{})
	if err != nil {
		t.Fatalf("renderOptionSunStrip(empty): %v", err)
	}
	if empty != "" {
		t.Fatalf("renderOptionSunStrip(empty) = %q, want empty string", empty)
	}
}

func TestWorkbookOptionADASCameraGrammar(t *testing.T) {
	const singular = "- камера ассистентов (автоматическое включение дальнего света фар на трассе, обнаружение дорожных знаков, удержание автомобиля в полосе и иных функций, обеспечивающих работу систем безопасности и помощи водителю);"
	const plural = "- камеры ассистентов (автоматическое включение дальнего света фар на трассе, обнаружение дорожных знаков, удержание автомобиля в полосе и иных функций, обеспечивающих работу систем безопасности и помощи водителю);"

	tests := []struct {
		name  string
		input Input
		want  string
	}{
		{
			name:  "single camera",
			input: Input{Features: map[string]bool{"adas_camera": true}, Parameters: map[string]Parameter{"camera_count": {Integer: intPointer(1)}}},
			want:  singular,
		},
		{
			name:  "multiple cameras",
			input: Input{Features: map[string]bool{"adas_camera": true}, Parameters: map[string]Parameter{"camera_count": {Integer: intPointer(2)}}},
			want:  plural,
		},
		{
			name:  "feature absent",
			input: Input{},
			want:  "",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := renderOptionADASCamera(test.input, SnapshotLine{})
			if err != nil {
				t.Fatalf("renderOptionADASCamera(): %v", err)
			}
			if got != test.want {
				t.Fatalf("renderOptionADASCamera() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestWorkbookTechnicalLookupPhrases(t *testing.T) {
	tests := []struct {
		name string
		got  string
		want string
	}{
		{name: "small sensor circle", got: sensorShapePhrase("small_circle"), want: "круглой формы, диаметр - 28 мм."},
		{name: "large sensor circle", got: sensorShapePhrase("large_circle"), want: "круглой формы, диаметр - 40 мм."},
		{name: "AFL system", got: cameraCalibrationPhrase("afl"), want: "системы AFL"},
		{name: "Digital Light system", got: cameraCalibrationPhrase("digital"), want: "системы LED / Digital Light"},
		{name: "unknown camera shape", got: cameraShapePhrase("unknown", 1), want: "трапеция под одну камеру"},
		{name: "unknown camera count", got: cameraShapePhrase("unknown", 0), want: "трапеция под камеру"},
		{name: "rain and camera mount", got: optionMountPhrase("rain_camera_equals_mirror"), want: "крепёж под датчики (дождя и света), камеру и зеркало"},
		{name: "explicit unknown mount", got: optionMountPhrase("unknown"), want: "без крепежа"},
		{name: "perimeter moulding", got: mouldingPhrase("perimeter"), want: "инкапсуляция (оригинальный П-образный молдинг  - литой сверху и с боков)"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if test.got != test.want {
				t.Fatalf("lookup = %q, want %q", test.got, test.want)
			}
		})
	}
}

func TestWorkbookTechnicalCompositeRenderers(t *testing.T) {
	heating, err := renderHeating(Input{
		Features: map[string]bool{
			"wiper_heat":     true,
			"full_heat_film": true,
		},
		Parameters: map[string]Parameter{
			"connector_type": {Codes: []string{"original"}},
		},
	}, SnapshotLine{})
	if err != nil {
		t.Fatalf("renderHeating(): %v", err)
	}
	const wantHeating = "полный обогрев всего стекла, тип обогрева - плёночный (токообогреваемое покрытие) и обогрев зоны покоя щёток стеклоочистителей (дворников) с оригинальными коннекторами (фишками разъемов);"
	if heating != wantHeating {
		t.Fatalf("renderHeating() = %q, want %q", heating, wantHeating)
	}

	encapsulation, err := renderEncapsulation(Input{
		Features: map[string]bool{"encapsulation": true},
		Parameters: map[string]Parameter{
			"moulding_type": {Codes: []string{"unknown"}},
		},
	}, SnapshotLine{})
	if err != nil {
		t.Fatalf("renderEncapsulation(): %v", err)
	}
	const wantEncapsulation = "инкапсуляция (оригинальные молдинги);"
	if encapsulation != wantEncapsulation {
		t.Fatalf("renderEncapsulation() = %q, want %q", encapsulation, wantEncapsulation)
	}

	emptyEncapsulation, err := renderEncapsulation(Input{
		Features: map[string]bool{"encapsulation": true},
	}, SnapshotLine{})
	if err != nil {
		t.Fatalf("renderEncapsulation(empty): %v", err)
	}
	if emptyEncapsulation != "" {
		t.Fatalf("renderEncapsulation(empty) = %q, want empty string", emptyEncapsulation)
	}

	humidity, err := renderHumiditySensor(Input{
		Features: map[string]bool{"humidity_sensor": true},
	}, SnapshotLine{})
	if err != nil {
		t.Fatalf("renderHumiditySensor(empty mount): %v", err)
	}
	if humidity != "" {
		t.Fatalf("renderHumiditySensor(empty mount) = %q, want empty string", humidity)
	}

	emptyMount, err := renderOptionMount(Input{
		Features: map[string]bool{"rain_sensor": true},
	}, SnapshotLine{})
	if err != nil {
		t.Fatalf("renderOptionMount(empty): %v", err)
	}
	if emptyMount != "" {
		t.Fatalf("renderOptionMount(empty) = %q, want empty string", emptyMount)
	}

	cameraHeatOnlyMount, err := renderOptionMount(Input{
		Features: map[string]bool{"camera_heat": true},
	}, SnapshotLine{})
	if err != nil {
		t.Fatalf("renderOptionMount(camera heat only): %v", err)
	}
	const wantCameraHeatOnlyMount = "- (с обогревом камеры);"
	if cameraHeatOnlyMount != wantCameraHeatOnlyMount {
		t.Fatalf("renderOptionMount(camera heat only) = %q, want %q", cameraHeatOnlyMount, wantCameraHeatOnlyMount)
	}

	unknownCameraCount, err := renderCameraWindow(Input{
		Features: map[string]bool{"adas_camera": true},
		Parameters: map[string]Parameter{
			"camera_shape": {Codes: []string{"unknown"}},
		},
	}, SnapshotLine{})
	if err != nil {
		t.Fatalf("renderCameraWindow(unknown count): %v", err)
	}
	const wantUnknownCameraCount = "- окно для камеры ассистентов (трапеция под камеру);"
	if unknownCameraCount != wantUnknownCameraCount {
		t.Fatalf("renderCameraWindow(unknown count) = %q, want %q", unknownCameraCount, wantUnknownCameraCount)
	}
}

func TestWorkbookAntennaOrderingAndBaseOptions(t *testing.T) {
	input := Input{Features: map[string]bool{
		"antenna":             true,
		"era_glonass_antenna": true,
		"gps_antenna":         true,
		"tv_antenna":          true,
	}}

	options := baseOptions(input)
	wantOptions := []string{"антенна", "Эра-Глонасс", "GPS-антенна", "ТВ-антенна"}
	if len(options) != len(wantOptions) {
		t.Fatalf("baseOptions() = %#v, want %#v", options, wantOptions)
	}
	for i := range wantOptions {
		if options[i] != wantOptions[i] {
			t.Fatalf("baseOptions() = %#v, want %#v", options, wantOptions)
		}
	}

	technical, err := renderAntennas(input, SnapshotLine{})
	if err != nil {
		t.Fatalf("renderAntennas(): %v", err)
	}
	const wantTechnical = "салонная антенна, усиливающая сигнал и расположенная в области, исключающей экранирование, место под датчики системы тревожного оповещения транспортного средства (Эра-Глонасс), салонная антенна, усиливающая сигнал сотовой связи и расположенная в области, исключающей экранирование, салонная антенна, усиливающая ТВ-сигнал и расположенная в области, исключающей экранирование;"
	if technical != wantTechnical {
		t.Fatalf("renderAntennas() = %q, want %q", technical, wantTechnical)
	}
}

func TestWorkbookConditionalBlankLine(t *testing.T) {
	block := SnapshotBlock{
		Code:        "base_description",
		IsActive:    true,
		OutputField: "description",
		Lines: []SnapshotLine{
			{Code: "before", SortOrder: 100, TextTemplate: "before", IsActive: true},
			{
				Code:         "after",
				SortOrder:    200,
				TextTemplate: "after",
				IsActive:     true,
				Params: map[string]any{
					"separator_before": "\n",
					"separator_before_condition": map[string]any{
						"field": "product.glass_property",
						"op":    "contains",
						"value": "acoustic",
					},
				},
			},
		},
	}

	engine := NewEngine()
	withAcoustic, err := engine.renderBlock(block, Input{Properties: map[string]bool{"acoustic": true}})
	if err != nil {
		t.Fatalf("renderBlock(with acoustic): %v", err)
	}
	if withAcoustic != "before\n\nafter" {
		t.Fatalf("renderBlock(with acoustic) = %q, want conditional blank line", withAcoustic)
	}

	withoutAcoustic, err := engine.renderBlock(block, Input{})
	if err != nil {
		t.Fatalf("renderBlock(without acoustic): %v", err)
	}
	if withoutAcoustic != "before\nafter" {
		t.Fatalf("renderBlock(without acoustic) = %q, want one line break", withoutAcoustic)
	}
}

func TestWorkbookSteeringConditionField(t *testing.T) {
	leftCondition := map[string]any{
		"field": "product.vehicle_steering_position_code",
		"op":    "eq",
		"value": "L",
	}
	rightCondition := map[string]any{
		"field": "product.vehicle_steering_position_code",
		"op":    "eq",
		"value": "R",
	}

	if !conditionMatches(leftCondition, Input{SteeringPositionCode: "L"}) {
		t.Fatal("left steering condition did not match L input")
	}
	if conditionMatches(leftCondition, Input{SteeringPositionCode: "R"}) {
		t.Fatal("left steering condition unexpectedly matched R input")
	}
	if !conditionMatches(rightCondition, Input{SteeringPositionCode: "R"}) {
		t.Fatal("right steering condition did not match R input")
	}
	if conditionMatches(rightCondition, Input{SteeringPositionCode: "L"}) {
		t.Fatal("right steering condition unexpectedly matched L input")
	}
}

func TestWorkbookCertificationMarkingIncludesBrandCountry(t *testing.T) {
	got, err := renderCertificationMarking(Input{
		EurocodeGlassTypeCode:  "A",
		GlassManufacturingName: "триплекс",
		ProductClassCodes:      []string{"OEM"},
		Brand: Brand{
			Name:        "Pilkington Glass",
			DisplayName: "Pilkington (Англия)",
			CountryName: "Великобритания",
		},
	}, SnapshotLine{})
	if err != nil {
		t.Fatalf("renderCertificationMarking(): %v", err)
	}

	want := "Стекло безопасное ветровое многослойное безосколочное гнутое для транспортных средств, содержит маркировку с названием, товарным знаком - Pilkington (Англия)."
	if got != want {
		t.Fatalf("renderCertificationMarking() = %q, want %q", got, want)
	}
}
