package services

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/dronm/steklomarket/internal/models"
)

func photoOptionTestDefinitions() []photoOptionDefinition {
	return []photoOptionDefinition{
		{Code: "camera_heat", Label: "Обогрев камеры", SortOrder: 20},
		{Code: "rain_sensor", Label: "Датчик дождя", SortOrder: 10},
		{Code: "hud", Label: "Проекция", SortOrder: 40},
		{Code: "acoustic", Label: "Акустический пакет", SortOrder: 30},
		{Code: "full_heat_wire", Label: "Нитевый обогрев", SortOrder: 50},
	}
}

func photoOptionTestProducts() []photoOptionProduct {
	return []photoOptionProduct{
		{ID: 7, BrandID: 3, BrandCode: "AGC", BrandName: "AGC", ColorCode: "CL", ColorName: "Бесцветное",
			Features: map[string]bool{"rain_sensor": true, "camera_heat": true, "wiper_heat": false, "acoustic": false}, Properties: []string{"acoustic"}},
		{ID: 8, BrandID: 3, BrandCode: "AGC", BrandName: "AGC", ColorCode: "CL", ColorName: "Бесцветное",
			Features: map[string]bool{"rain_sensor": true, "full_heat_wire": true}, Properties: []string{"hud"}},
	}
}

func TestPhotoOptionBrandProfileRequiresKnownColorOrAthermalProperty(t *testing.T) {
	optionContext := buildPhotoOptionContext(4, []photoOptionProduct{
		{ID: 1, BrandID: 3, ColorCode: "", Properties: []string{"acoustic"}},
		{ID: 2, BrandID: 3, ColorCode: "", Properties: []string{"athermal", "hud"}},
		{ID: 3, BrandID: 3, ColorCode: "custom_color", ColorName: "Custom color", Properties: []string{"acoustic"}},
	}, photoOptionTestDefinitions())
	if optionContext.ProductCount != 3 || len(optionContext.BrandProfiles) != 1 {
		t.Fatalf("unknown color must keep product/options but cannot invent a clear-glass brand profile: %+v", optionContext)
	}
	profile := optionContext.BrandProfiles[0]
	if profile.Selection.PhotoColor != models.PhotoColorAthermal || !profile.Selection.HasHUD || profile.Selection.IsAcoustic || !reflect.DeepEqual(profile.ProductIDs, []int{2}) {
		t.Fatalf("athermal property resolves a real profile without a color reference: %+v", profile)
	}
}

func TestPhotoOptionBrandColorRecognizesOnlyExplicitBankMappings(t *testing.T) {
	for _, test := range []struct {
		code string
		want models.PhotoColor
	}{
		{"AB", models.PhotoColorClear}, {"AS", models.PhotoColorClear}, {"CL", models.PhotoColorClear},
		{"CS", models.PhotoColorClear}, {" clear ", models.PhotoColorClear},
		{"bl", models.PhotoColorBlue}, {"blue", models.PhotoColorBlue},
		{"lg", models.PhotoColorGreen}, {"green", models.PhotoColorGreen},
		{"ya", models.PhotoColorGray}, {"gray", models.PhotoColorGray},
		{"zs", models.PhotoColorBronze}, {"bronze", models.PhotoColorBronze},
		{"ck", models.PhotoColorAthermal}, {"athermal", models.PhotoColorAthermal},
	} {
		color, known := photoOptionBrandColor(test.code, false)
		if !known || color != test.want {
			t.Fatalf("recognized color %q = %q, known %v; want %q", test.code, color, known, test.want)
		}
	}
	for _, code := range []string{"", "unknown", "custom", "RG", "transparent"} {
		if color, known := photoOptionBrandColor(code, false); known || color != "" {
			t.Fatalf("unrecognized color %q must not invent a clear profile: %q, %v", code, color, known)
		}
		if color, known := photoOptionBrandColor(code, true); !known || color != models.PhotoColorAthermal {
			t.Fatalf("explicit athermal property must resolve color despite unknown code %q: %q, %v", code, color, known)
		}
	}
}

func findPhotoOption(t *testing.T, optionContext *models.VehicleGroupPhotoOptionContext, code string) models.VehicleGroupPhotoOption {
	t.Helper()
	for _, option := range optionContext.Options {
		if option.Code == code {
			return option
		}
	}
	t.Fatalf("option %q missing from %v", code, optionContext.Options)
	return models.VehicleGroupPhotoOption{}
}

func TestPhotoOptionContextMixedProductsHaveHonestScopeAndExactProfiles(t *testing.T) {
	products := photoOptionTestProducts()
	products = append(products, products[0])
	optionContext := buildPhotoOptionContext(4, products, photoOptionTestDefinitions())
	if optionContext.VehicleGroupID != 4 || optionContext.ProductCount != 2 {
		t.Fatalf("duplicate distributed product inflated context: %+v", optionContext)
	}
	common := findPhotoOption(t, optionContext, "rain_sensor")
	if !common.AllProducts || common.ProductCount != 2 || !reflect.DeepEqual(common.ProductIDs, []int{7, 8}) {
		t.Fatalf("common option scope incorrect: %+v", common)
	}
	partial := findPhotoOption(t, optionContext, "camera_heat")
	if partial.AllProducts || partial.ProductCount != 1 || !reflect.DeepEqual(partial.ProductIDs, []int{7}) {
		t.Fatalf("partial option scope incorrect: %+v", partial)
	}
	if len(optionContext.Options) != 6 || optionContext.Options[0].Code != "rain_sensor" {
		t.Fatalf("catalogue order or false-option exclusion incorrect: %+v", optionContext.Options)
	}
	if !reflect.DeepEqual(optionContext.EquipmentLabels, []string{"ОБОГРЕВ КАМЕРЫ", "ПОЛНЫЙ ОБОГРЕВ"}) {
		t.Fatalf("equipment labels should derive from same context: %v", optionContext.EquipmentLabels)
	}
	if len(optionContext.BrandProfiles) != 2 {
		t.Fatalf("expected the two actual product profiles: %+v", optionContext.BrandProfiles)
	}
	for _, profile := range optionContext.BrandProfiles {
		if profile.ProductCount != 1 || len(profile.ProductIDs) != 1 || !matchesPhotoBrandSelection(optionContext, profile.Selection) {
			t.Fatalf("incorrect brand profile scope: %+v", profile)
		}
	}
	synthetic := models.VehicleGroupBrandPhotoSelection{
		ProductBrandID: 3, PhotoColor: models.PhotoColorClear, IsAcoustic: true, HasHUD: true, HasFullHeatWire: true,
	}
	if matchesPhotoBrandSelection(optionContext, synthetic) {
		t.Fatal("combining properties from different products must not create a valid brand profile")
	}
}

func TestPhotoOptionParametersSupplyMouldingAndCameraValues(t *testing.T) {
	known, unknown, mouldingName := "top", "unknown", "Верхний молдинг"
	cameraCount := 2
	products := []photoOptionProduct{
		{ID: 2, Parameters: []photoOptionParameter{
			{photoOptionDefinition: photoOptionDefinition{Code: "moulding_type", Label: "Тип молдинга", SortOrder: 500}, CatalogueCode: &known, CatalogueLabel: &mouldingName},
			{photoOptionDefinition: photoOptionDefinition{Code: "camera_count", Label: "Количество камер", SortOrder: 100}, IntegerValue: &cameraCount},
		}},
		{ID: 1, Parameters: []photoOptionParameter{
			{photoOptionDefinition: photoOptionDefinition{Code: "moulding_type", Label: "Тип молдинга", SortOrder: 500}, CatalogueCode: &unknown},
		}},
	}
	optionContext := buildPhotoOptionContext(4, products, nil)
	if len(optionContext.Options) != 3 || !reflect.DeepEqual(optionContext.EquipmentLabels, []string{"МОЛДИНГ"}) {
		t.Fatalf("known moulding must produce equipment and parameter options, unknown must not: %+v", optionContext)
	}
	option := findPhotoOption(t, optionContext, "parameter:camera_count:2")
	if option.Label != "Количество камер: 2" || option.ProductCount != 1 || option.AllProducts {
		t.Fatalf("parameter scope/value incorrect: %+v", option)
	}
	option = findPhotoOption(t, optionContext, "moulding")
	if option.AllProducts || !reflect.DeepEqual(option.ProductIDs, []int{2}) {
		t.Fatalf("unknown moulding must not count as present: %+v", option)
	}
}

func TestPhotoOptionIgnoresParametersWhoseFeaturesWereRemoved(t *testing.T) {
	cameraCount, mouldingType := 2, "top"
	parameters := []photoOptionParameter{
		{photoOptionDefinition: photoOptionDefinition{Code: "camera_count", Label: "Количество камер"}, ApplicableFeatureCodes: []string{"adas_camera"}, IntegerValue: &cameraCount},
		{photoOptionDefinition: photoOptionDefinition{Code: "moulding_type", Label: "Тип молдинга"}, ApplicableFeatureCodes: []string{"encapsulation"}, CatalogueCode: &mouldingType},
	}
	optionContext := buildPhotoOptionContext(4, []photoOptionProduct{
		{ID: 1, Features: map[string]bool{"adas_camera": false, "encapsulation": false}, Parameters: parameters},
		{ID: 2, Features: map[string]bool{"adas_camera": true, "encapsulation": false}, Parameters: parameters},
	}, nil)
	cameras := findPhotoOption(t, optionContext, "parameter:camera_count:2")
	if cameras.AllProducts || !reflect.DeepEqual(cameras.ProductIDs, []int{2}) {
		t.Fatalf("stale camera parameters must not count without an effective camera feature: %+v", cameras)
	}
	moulding := findPhotoOption(t, optionContext, "moulding")
	if !moulding.AllProducts {
		t.Fatalf("known moulding parameter still defines actual moulding without encapsulation: %+v", moulding)
	}
}

func TestPhotoOptionSignatureIgnoresIdentityCountsBrandsAndPresentation(t *testing.T) {
	products := photoOptionTestProducts()
	baseline := buildPhotoOptionContext(4, products, photoOptionTestDefinitions())
	products[0].ID = 70
	products[1].ID = 80
	products[0].BrandID = 9
	products[0].BrandName = "Other brand"
	products[0].BrandCode = "OTHER"
	products[0].ColorName = "Renamed color"
	duplicate := products[0]
	duplicate.ID = 71
	products = []photoOptionProduct{products[1], duplicate, products[0]}
	definitions := photoOptionTestDefinitions()
	for index := range definitions {
		definitions[index].Label = "Renamed catalogue option"
		definitions[index].SortOrder = 200 - definitions[index].SortOrder
	}
	changed := buildPhotoOptionContext(44, products, definitions)
	if baseline.Signature != changed.Signature || baseline.ProductCount == changed.ProductCount {
		t.Fatalf("equivalent option semantics must preserve signature despite new brand, counts and display ordering: %s vs %s", baseline.Signature, changed.Signature)
	}
	products[0].Features["rain_sensor"] = false
	partial := buildPhotoOptionContext(4, products, definitions)
	if partial.Signature == baseline.Signature {
		t.Fatal("an option changing from all products to some must change the signature")
	}
	products[0].Features["gps_antenna"] = true
	added := buildPhotoOptionContext(4, products, definitions)
	if added.Signature == partial.Signature {
		t.Fatal("adding a new option must change the signature")
	}
}

func photoOptionSettings(t *testing.T, dependency *models.PhotoOptionDependency) json.RawMessage {
	t.Helper()
	value, err := json.Marshal(map[string]any{"option_dependency": dependency})
	if err != nil {
		t.Fatal(err)
	}
	return value
}

func TestPhotoOptionReviewTracksOnlyRelevantDependencies(t *testing.T) {
	products := photoOptionTestProducts()
	baseline := buildPhotoOptionContext(4, products, photoOptionTestDefinitions())
	allSettings := photoOptionSettings(t, newPhotoOptionDependency("main", nil, nil, baseline))
	labelSettings := photoOptionSettings(t, newPhotoOptionDependency("equipment_1", []string{"ОБОГРЕВ КАМЕРЫ"}, nil, baseline))
	brand := baseline.BrandProfiles[0].Selection
	brandSettings := photoOptionSettings(t, newPhotoOptionDependency("brand_properties", nil, &brand, baseline))
	for _, test := range []struct {
		slot     string
		settings json.RawMessage
	}{{"main", allSettings}, {"equipment_1", labelSettings}, {"brand_properties", brandSettings}} {
		if review, reasons := photoOptionReview(test.slot, test.settings, baseline); review || len(reasons) > 0 {
			t.Fatalf("fresh %s photo incorrectly requires review: %v", test.slot, reasons)
		}
	}
	added := append([]photoOptionProduct(nil), products...)
	added = append(added, photoOptionProduct{ID: 9, Features: map[string]bool{"rain_sensor": true, "gps_antenna": true}})
	current := buildPhotoOptionContext(4, added, photoOptionTestDefinitions())
	if review, _ := photoOptionReview("main", allSettings, current); !review {
		t.Fatal("full-summary photo must require review after options change")
	}
	if review, reasons := photoOptionReview("equipment_1", labelSettings, current); review {
		t.Fatalf("adding an unrelated option must preserve selected-subset equipment photo: %v", reasons)
	}
	if review, reasons := photoOptionReview("brand_properties", brandSettings, current); review {
		t.Fatalf("adding another profile must preserve a still-available exact brand profile: %v", reasons)
	}
	remaining := buildPhotoOptionContext(4, products[1:], photoOptionTestDefinitions())
	if review, reasons := photoOptionReview("equipment_1", labelSettings, remaining); !review || len(reasons) != 1 {
		t.Fatalf("removing last camera-heat product must require review: %v", reasons)
	}
	brandRemaining := make([]photoOptionProduct, 0)
	for _, product := range products {
		one := buildPhotoOptionContext(4, []photoOptionProduct{product}, photoOptionTestDefinitions())
		if !matchesPhotoBrandSelection(one, brand) {
			brandRemaining = append(brandRemaining, product)
		}
	}
	if review, _ := photoOptionReview("brand_properties", brandSettings, buildPhotoOptionContext(4, brandRemaining, photoOptionTestDefinitions())); !review {
		t.Fatal("removing the exact brand profile must require review")
	}
}

func TestPhotoOptionReviewEmptyAndLegacyContexts(t *testing.T) {
	empty := buildPhotoOptionContext(4, nil, nil)
	if empty.ProductCount != 0 || empty.Signature == "" || empty.Options == nil || empty.BrandProfiles == nil || empty.EquipmentLabels == nil {
		t.Fatalf("empty context must serialize stable empty lists: %+v", empty)
	}
	current := buildPhotoOptionContext(4, photoOptionTestProducts(), photoOptionTestDefinitions())
	brand := current.BrandProfiles[0].Selection
	legacyBrand, err := json.Marshal(map[string]any{"brand": brand})
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		slot     string
		settings json.RawMessage
		context  *models.VehicleGroupPhotoOptionContext
		want     bool
	}{
		{"main", json.RawMessage(`{}`), current, true},
		{"options_external", json.RawMessage(`{"option_dependency":{"mode":"all","signature":"old"}}`), current, true},
		{"equipment_1", json.RawMessage(`{"labels":["ОБОГРЕВ КАМЕРЫ"]}`), current, false},
		{"equipment_1", json.RawMessage(`{"labels":["ОБОГРЕВ ЩЁТОК"]}`), current, true},
		{"equipment_1", json.RawMessage(`{"labels":[]}`), current, false},
		{"equipment_1", json.RawMessage(`{"labels":[]}`), empty, true},
		{"brand_properties", legacyBrand, current, false},
		{"brand_properties", json.RawMessage(`{}`), current, true},
		{"glass_inside", json.RawMessage(`bad-json`), current, true},
		{"catalog", json.RawMessage(`{}`), empty, false},
		{"main", json.RawMessage(`{}`), nil, true},
	} {
		review, reasons := photoOptionReview(test.slot, test.settings, test.context)
		if review != test.want || (review && len(reasons) == 0) {
			t.Fatalf("%s %s review = %v, want %v, reasons %v", test.slot, test.settings, review, test.want, reasons)
		}
	}
}

func TestPhotoOptionFeatureDecodeHandlesNullAndFalse(t *testing.T) {
	for _, raw := range []string{"", "null", "[]", "{}"} {
		features, err := decodePhotoOptionFeatures([]byte(raw))
		if err != nil || len(features) != 0 {
			t.Fatalf("empty/null features %q: %v, %v", raw, features, err)
		}
	}
	for _, raw := range []string{
		`[{"glass_feature_code":"antenna","value":true},{"glass_feature_code":"camera_heat","value":false},{"glass_feature_code":"wiper_heat","value":null},{"glass_feature_code":"rain_sensor","value":"present"},{"glass_feature_code":"humidity_sensor"},{"glass_feature_code":"light_sensor","value":" "},{"glass_feature_code":"emergency_sensor","value":"false"},{"glass_feature_code":"sunstrip","value":0}]`,
		`{"antenna":true,"camera_heat":false,"wiper_heat":null,"rain_sensor":true,"humidity_sensor":null,"light_sensor":" ","emergency_sensor":"false","sunstrip":0}`,
	} {
		features, err := decodePhotoOptionFeatures([]byte(raw))
		if err != nil || !features["antenna"] || !features["rain_sensor"] || !features["emergency_sensor"] || !features["sunstrip"] || features["camera_heat"] || features["wiper_heat"] || features["humidity_sensor"] || features["light_sensor"] {
			t.Fatalf("true/false/null feature semantics: %v, %v", features, err)
		}
	}
	if _, err := decodePhotoOptionFeatures([]byte(`bad-json`)); err == nil {
		t.Fatal("malformed source JSON must surface a decode error")
	}
}
