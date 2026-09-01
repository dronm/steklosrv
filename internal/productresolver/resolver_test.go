package productresolver

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"unicode"

	"github.com/dronm/steklomarket/internal/eurocode"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/steklomarket/internal/productsource"
)

func TestResolveThermalPropertiesFromSourceOptions(t *testing.T) {
	tests := []struct {
		name        string
		options     []string
		description string
		want        []models.GlassProperty
	}{
		{
			name:    "athermal",
			options: []string{"атермальное остекление"},
			want:    []models.GlassProperty{models.GlassPropertyAthermal},
		},
		{
			name:    "solar control",
			options: []string{"детермальное остекление"},
			want:    []models.GlassProperty{models.GlassPropertySolarControl},
		},
		{
			name:    "both",
			options: []string{"атермальное", "детермальное"},
			want: []models.GlassProperty{
				models.GlassPropertyAthermal,
				models.GlassPropertySolarControl,
			},
		},
		{
			name:        "description is not source properties",
			description: "атермальное детермальное",
			want:        []models.GlassProperty{},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := Result{}
			resolveProperties(
				&result,
				productsource.Product{
					Options:     test.options,
					Description: test.description,
				},
				eurocode.Facts{},
			)

			if !reflect.DeepEqual(result.Product.GlassProperty, test.want) {
				t.Fatalf(
					"GlassProperty = %#v, want %#v",
					result.Product.GlassProperty,
					test.want,
				)
			}
		})
	}
}

func TestResolveCameraCalibration(t *testing.T) {
	vehicleBrandID := 11
	repository := &fakeRepository{
		cameraCalibrationResolution: &CameraCalibrationResolution{
			ValueCode:               "kafas",
			RuleID:                  77,
			VehicleBrandID:          &vehicleBrandID,
			AGCCalibrationSubstring: "динамическая калибровка",
		},
	}
	resolver := newTestResolver(t, repository)

	source := validSource()
	source.Eurocode = "8428AGAC"
	source.ProductType = "ветровое"
	source.Description = "камера"
	source.Calibration = " Требуется динамическая калибровка камеры "

	result, err := resolver.Resolve(context.Background(), source)
	if err != nil {
		t.Fatalf("Resolve() error: %v", err)
	}

	if repository.requestedCalibration != "Требуется динамическая калибровка камеры" {
		t.Fatalf("requested calibration = %q", repository.requestedCalibration)
	}
	if repository.requestedCalibrationEurocode != "8428AGAC" {
		t.Fatalf("requested calibration Eurocode = %q", repository.requestedCalibrationEurocode)
	}
	if len(result.Product.FeatureParameterValues) != 1 {
		t.Fatalf("FeatureParameterValues = %#v, want one value", result.Product.FeatureParameterValues)
	}

	value := result.Product.FeatureParameterValues[0]
	if value.ParameterCode != "camera_calibration" {
		t.Fatalf("ParameterCode = %q", value.ParameterCode)
	}
	if !reflect.DeepEqual(value.CatalogueValueCodes, []string{"kafas"}) {
		t.Fatalf("CatalogueValueCodes = %#v", value.CatalogueValueCodes)
	}
	if value.Source != models.ProductFeatureParameterValueSourceParsed {
		t.Fatalf("Source = %q", value.Source)
	}
	if value.Rule != "camera_calibration_resolution_rule:77" {
		t.Fatalf("Rule = %q", value.Rule)
	}
}

func TestResolveCameraCalibrationRequiresCameraFeature(t *testing.T) {
	repository := &fakeRepository{
		cameraCalibrationResolution: &CameraCalibrationResolution{
			ValueCode:               "dynamic",
			RuleID:                  12,
			AGCCalibrationSubstring: "динамическая калибровка",
		},
	}
	resolver := newTestResolver(t, repository)

	source := validSource()
	source.Eurocode = "8428AGA"
	source.ProductType = "ветровое"
	source.Description = "обычное стекло"
	source.Calibration = "динамическая калибровка"

	result, err := resolver.Resolve(context.Background(), source)
	if err != nil {
		t.Fatalf("Resolve() error: %v", err)
	}
	if repository.cameraCalibrationCalls != 0 {
		t.Fatalf("ResolveCameraCalibration calls = %d, want 0", repository.cameraCalibrationCalls)
	}
	if len(result.Product.FeatureParameterValues) != 0 {
		t.Fatalf("FeatureParameterValues = %#v, want none", result.Product.FeatureParameterValues)
	}
}

func TestResolveWindshield(t *testing.T) {
	repository := &fakeRepository{
		colors:    map[string]bool{"GA": true},
		sunStrips: map[string]bool{"BL": true},
		changes:   map[string]bool{"95": true},
	}
	resolver := newTestResolver(t, repository)

	width := 1450.0
	height := 920.0
	weight := 18.75
	source := validSource()
	source.Eurocode = "8428AGABLHPZ95"
	source.RawEurocode = source.Eurocode
	source.ProductType = "ветровое"
	source.Description = "ДД, камера, полный обогрев, инкапсуляция, акустик"
	source.Options = []string{"атермальное"}
	source.WidthMM = &width
	source.HeightMM = &height
	source.WeightKG = &weight

	result, err := resolver.Resolve(context.Background(), source)
	if err != nil {
		t.Fatalf("Resolve() error: %v", err)
	}

	product := result.Product
	if product.Eurocode == nil || *product.Eurocode != source.Eurocode {
		t.Fatalf("Product.Eurocode = %v, want %q", product.Eurocode, source.Eurocode)
	}
	if product.EurocodeGlassType == nil || *product.EurocodeGlassType != eurocode.GlassTypeWindshield {
		t.Fatalf("Product.EurocodeGlassType = %v, want %q", product.EurocodeGlassType, eurocode.GlassTypeWindshield)
	}
	if product.ProductBrandID != 17 || product.ProductBrandCode != "XYG" {
		t.Fatalf("product brand = (%d, %q)", product.ProductBrandID, product.ProductBrandCode)
	}
	if product.SupplierID != 1 {
		t.Fatalf("SupplierID = %d, want 1", product.SupplierID)
	}
	if product.ProductKindCode != eurocode.ProductKindWindshield || product.ProductKindID != 10 {
		t.Fatalf("product kind = (%d, %q)", product.ProductKindID, product.ProductKindCode)
	}
	assertStringPointer(t, "GlassManufacturingTypeCode", product.GlassManufacturingTypeCode, "laminated")
	assertStringPointer(
		t,
		"requested brand manufacturing type",
		repository.requestedBrandManufacturingType,
		"laminated",
	)
	assertStringPointer(t, "GlassMountTypeCode", product.GlassMountTypeCode, "bonded")
	assertIntPointer(t, "GlassColorID", product.GlassColorID, 101)
	assertIntPointer(t, "SunStripColorID", product.SunStripColorID, 202)
	assertStringPointer(t, "GlassChangeCode", product.GlassChangeCode, "95")

	wantClasses := []ProductClass{
		{IsSelected: true, Code: "OM"},
		{Code: "OEM"},
	}
	if !reflect.DeepEqual(product.ProductClass, wantClasses) {
		t.Fatalf("ProductClass = %#v, want %#v", product.ProductClass, wantClasses)
	}

	wantProperties := []models.GlassProperty{
		models.GlassPropertyAthermal,
		models.GlassPropertyAcoustic,
	}
	if !reflect.DeepEqual(product.GlassProperty, wantProperties) {
		t.Fatalf("GlassProperty = %#v, want %#v", product.GlassProperty, wantProperties)
	}

	wantFeatureCodes := []string{
		"rain_sensor",
		"adas_camera",
		"full_heat_wire",
		"silkscreen_windows",
		"encapsulation",
		"sunstrip",
	}
	if got := featureCodes(product.Features); !reflect.DeepEqual(got, wantFeatureCodes) {
		t.Fatalf("feature codes = %#v, want %#v", got, wantFeatureCodes)
	}
	assertFeatureOptionCodes(t, product.Features, "rain_sensor", []string{"P"})
	assertFeatureOptionCodes(t, product.Features, "adas_camera", []string{"P"})
	assertFeatureOptionCodes(t, product.Features, "full_heat_wire", []string{"H"})
	assertFeatureOptionCodes(t, product.Features, "silkscreen_windows", []string{"P"})
	assertFeatureOptionCodes(t, product.Features, "encapsulation", []string{"Z"})
	assertFeatureOptionCodes(t, product.Features, "sunstrip", nil)
	if !product.SensCameraWindow {
		t.Fatal("SensCameraWindow = false, want true")
	}

	if product.ProductWeightKG == source.WeightKG {
		t.Fatal("numeric pointers must be cloned")
	}
	if product.ProductWeightKG == nil || *product.ProductWeightKG != 18.75 {
		t.Fatalf("ProductWeightKG = %v", product.ProductWeightKG)
	}

	assertStringPointer(
		t,
		"VehicleSteeringPositionCode",
		product.VehicleSteeringPositionCode,
		"L",
	)
	if issueCodeExists(result.Issues, IssueCodeSteeringEvidenceConflict) ||
		issueCodeExists(result.Issues, IssueCodeSteeringGenerationUnresolved) {
		t.Fatalf("unexpected steering issue: %#v", result.Issues)
	}
}

func TestResolveOriginalProductBrandFromArticleDictionary(t *testing.T) {
	originalBrandID := 91
	resolver := newTestResolver(t, &fakeRepository{
		originalProductBrandID: &originalBrandID,
	})

	source := validSource()
	source.Description = "OEM product"

	result, err := resolver.Resolve(context.Background(), source)
	if err != nil {
		t.Fatalf("Resolve() error: %v", err)
	}

	if result.Product.OriginalProductBrandID == nil ||
		*result.Product.OriginalProductBrandID != originalBrandID {
		t.Fatalf(
			"OriginalProductBrandID = %v, want %d",
			result.Product.OriginalProductBrandID,
			originalBrandID,
		)
	}
}

func TestResolveOriginalProductBrandFromAGCOEMName(t *testing.T) {
	resolver := newTestResolver(t, &fakeRepository{})

	source := validSource()
	source.Description = "Стекло oem с молдингом"

	result, err := resolver.Resolve(context.Background(), source)
	if err != nil {
		t.Fatalf("Resolve() error: %v", err)
	}

	if result.Product.OriginalProductBrandID == nil ||
		*result.Product.OriginalProductBrandID != result.Product.ProductBrandID {
		t.Fatalf(
			"OriginalProductBrandID = %v, want current brand %d",
			result.Product.OriginalProductBrandID,
			result.Product.ProductBrandID,
		)
	}
}

func TestResolveOriginalProductBrandRemainsNilWithoutRule(t *testing.T) {
	resolver := newTestResolver(t, &fakeRepository{})

	source := validSource()
	source.Description = "Стекло с молдингом"

	result, err := resolver.Resolve(context.Background(), source)
	if err != nil {
		t.Fatalf("Resolve() error: %v", err)
	}

	if result.Product.OriginalProductBrandID != nil {
		t.Fatalf(
			"OriginalProductBrandID = %v, want nil",
			result.Product.OriginalProductBrandID,
		)
	}
}

func TestResolveRHDWindshield(t *testing.T) {
	resolver := newTestResolver(t, &fakeRepository{
		colors:    map[string]bool{"GA": true},
		sunStrips: map[string]bool{"BL": true},
	})

	source := validSource()
	source.Eurocode = "8428AGABLR"
	source.ProductType = "windshield"
	source.Description = "RHD"

	result, err := resolver.Resolve(context.Background(), source)
	if err != nil {
		t.Fatalf("Resolve() error: %v", err)
	}

	assertStringPointer(
		t,
		"VehicleSteeringPositionCode",
		result.Product.VehicleSteeringPositionCode,
		"R",
	)
	if issueCodeExists(result.Issues, IssueCodeSteeringEvidenceConflict) ||
		issueCodeExists(result.Issues, IssueCodeSteeringGenerationUnresolved) {
		t.Fatalf("unexpected steering issue: %#v", result.Issues)
	}
}

func TestResolveWindshieldReportsConflictingRHDEvidence(t *testing.T) {
	tests := []struct {
		name        string
		eurocode    string
		description string
	}{
		{
			name:        "Eurocode option only",
			eurocode:    "8428AGABLR",
			description: "ordinary windshield",
		},
		{
			name:        "description only",
			eurocode:    "8428AGABL",
			description: "windshield RHD",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			resolver := newTestResolver(t, &fakeRepository{
				colors:    map[string]bool{"GA": true},
				sunStrips: map[string]bool{"BL": true},
			})

			source := validSource()
			source.Eurocode = test.eurocode
			source.ProductType = "windshield"
			source.Description = test.description

			result, err := resolver.Resolve(context.Background(), source)
			if err != nil {
				t.Fatalf("Resolve() error: %v", err)
			}

			if result.Product.VehicleSteeringPositionCode != nil {
				t.Fatalf(
					"VehicleSteeringPositionCode = %v, want nil for conflicting evidence",
					result.Product.VehicleSteeringPositionCode,
				)
			}
			if !issueCodeExists(result.Issues, IssueCodeSteeringEvidenceConflict) {
				t.Fatalf("issues = %#v, expected steering evidence conflict", result.Issues)
			}
		})
	}
}

func TestResolveWithoutEurocodeUsesSourceProductType(t *testing.T) {
	repository := &fakeRepository{}
	resolver := newTestResolver(t, repository)

	source := validSource()
	source.Eurocode = ""
	source.ProductType = "Боковое стекло"
	source.Description = "обычное стекло"

	result, err := resolver.Resolve(context.Background(), source)
	if err != nil {
		t.Fatalf("Resolve() error: %v", err)
	}

	if result.Product.Eurocode != nil {
		t.Fatalf("Product.Eurocode = %v, want nil", result.Product.Eurocode)
	}
	if result.Product.ProductKindCode != eurocode.ProductKindSideGlass {
		t.Fatalf("ProductKindCode = %q", result.Product.ProductKindCode)
	}
	assertStringPointer(t, "GlassManufacturingTypeCode", result.Product.GlassManufacturingTypeCode, "tempered")
	assertStringPointer(
		t,
		"requested brand manufacturing type",
		repository.requestedBrandManufacturingType,
		"tempered",
	)
	assertStringPointer(t, "GlassMountTypeCode", result.Product.GlassMountTypeCode, "bonded")
	if len(result.Issues) != 0 {
		t.Fatalf("Issues = %#v, want none", result.Issues)
	}
}

func TestResolveReportsConflictsAndUnknownReferences(t *testing.T) {
	resolver := newTestResolver(t, &fakeRepository{})

	source := validSource()
	source.Eurocode = "8428AXXBZ9Q"
	source.ProductType = "заднее"

	result, err := resolver.Resolve(context.Background(), source)
	if err != nil {
		t.Fatalf("Resolve() error: %v", err)
	}

	wantCodes := []IssueCode{
		IssueCodeProductTypeConflict,
		IssueCodeUnknownGlassColor,
		IssueCodeUnknownSunStripColor,
		IssueCodeUnknownGlassChange,
	}
	for _, code := range wantCodes {
		if !issueCodeExists(result.Issues, code) {
			t.Errorf("issues = %#v, missing %q", result.Issues, code)
		}
	}

	if result.Product.GlassColorID != nil ||
		result.Product.SunStripColorID != nil ||
		result.Product.GlassChangeCode != nil {
		t.Fatalf("unknown references must remain nil: %#v", result.Product)
	}
	assertStringPointer(
		t,
		"VehicleSteeringPositionCode",
		result.Product.VehicleSteeringPositionCode,
		"L",
	)
}

func TestResolveRejectsUnsupportedEurocodeGlassType(t *testing.T) {
	resolver := newTestResolver(t, &fakeRepository{})

	source := validSource()
	source.Eurocode = "8428XGA"
	source.RawEurocode = source.Eurocode

	_, err := resolver.Resolve(context.Background(), source)
	if !errors.Is(err, eurocode.ErrUnsupportedGlassType) {
		t.Fatalf("Resolve() error = %v, want ErrUnsupportedGlassType", err)
	}
}

func TestResolveKnownFittingGlassType(t *testing.T) {
	resolver := newTestResolver(t, &fakeRepository{})

	source := validSource()
	source.Eurocode = "8428D"
	source.RawEurocode = source.Eurocode
	source.ProductType = "молдинг"

	result, err := resolver.Resolve(context.Background(), source)
	if err != nil {
		t.Fatalf("Resolve() error: %v", err)
	}
	if result.Facts.GlassType != eurocode.GlassTypeWindshieldFitting {
		t.Fatalf("Facts.GlassType = %q", result.Facts.GlassType)
	}
	if !result.Facts.IsFitting || result.Facts.IsGlass {
		t.Fatalf("Facts fitting flags = is_fitting:%v is_glass:%v", result.Facts.IsFitting, result.Facts.IsGlass)
	}
	if result.Product.ProductKindCode != eurocode.ProductKindMoulding {
		t.Fatalf("ProductKindCode = %q", result.Product.ProductKindCode)
	}
	if result.Product.EurocodeGlassType == nil ||
		*result.Product.EurocodeGlassType != eurocode.GlassTypeWindshieldFitting {
		t.Fatalf("EurocodeGlassType = %v", result.Product.EurocodeGlassType)
	}
}

func TestResolveMouldingLeavesNonApplicableFieldsNil(t *testing.T) {
	resolver := newTestResolver(t, &fakeRepository{})

	source := validSource()
	source.Eurocode = "8428AS"
	source.ProductType = "молдинг"

	result, err := resolver.Resolve(context.Background(), source)
	if err != nil {
		t.Fatalf("Resolve() error: %v", err)
	}

	if result.Product.ProductKindCode != eurocode.ProductKindMoulding {
		t.Fatalf("ProductKindCode = %q", result.Product.ProductKindCode)
	}
	if result.Product.GlassManufacturingTypeCode != nil {
		t.Fatalf("GlassManufacturingTypeCode = %v, want nil", result.Product.GlassManufacturingTypeCode)
	}
	if result.Product.GlassMountTypeCode != nil {
		t.Fatalf("GlassMountTypeCode = %v, want nil", result.Product.GlassMountTypeCode)
	}
}

func TestDeriveEurocodeFeatures(t *testing.T) {
	tests := []struct {
		name            string
		options         string
		description     string
		wantCode        string
		wantOptionCodes []string
	}{
		{name: "rain sensor M", options: "M", description: "ДД", wantCode: "rain_sensor", wantOptionCodes: []string{"M"}},
		{name: "rain sensor P", options: "P", description: "датчик дождя", wantCode: "rain_sensor", wantOptionCodes: []string{"P"}},
		{name: "humidity", options: "O", description: "датчик влажности", wantCode: "humidity_sensor", wantOptionCodes: []string{"O"}},
		{name: "VIN", options: "V", description: "VIN", wantCode: "vin_window", wantOptionCodes: []string{"V"}},
		{name: "universal mount", options: "I", wantCode: "universal_mount", wantOptionCodes: []string{"I"}},
		{name: "equipment", options: "W", description: "доп. оборудование", wantCode: "additional_equipment", wantOptionCodes: []string{"W"}},
		{name: "encapsulation", options: "Z", description: "инкапсуляция", wantCode: "encapsulation", wantOptionCodes: []string{"Z"}},
		{name: "camera", options: "C", description: "камера", wantCode: "adas_camera", wantOptionCodes: []string{"C"}},
		{name: "wiper heat", options: "H", description: "обогрев дворников", wantCode: "wiper_heat", wantOptionCodes: []string{"H"}},
		{name: "wire heat", options: "H", description: "полный обогрев", wantCode: "full_heat_wire", wantOptionCodes: []string{"H"}},
		{name: "film heat", options: "K", description: "токопроводящее покрытие", wantCode: "full_heat_film", wantOptionCodes: []string{"K"}},
		{name: "radio antenna", options: "A", description: "антенна", wantCode: "antenna", wantOptionCodes: []string{"A"}},
		{name: "ERA", options: "E", description: "экстренная система", wantCode: "era_glonass_antenna", wantOptionCodes: []string{"E"}},
		{name: "GPS", options: "G", description: "GPS", wantCode: "gps_antenna", wantOptionCodes: []string{"G"}},
		{name: "TV", options: "J", description: "TV", wantCode: "tv_antenna", wantOptionCodes: []string{"J"}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			features := deriveEurocodeFeatures(
				productsource.Product{Description: test.description},
				eurocode.Facts{Options: test.options},
			)

			if !featureExists(features, test.wantCode) {
				t.Fatalf("features = %#v, missing %q", features, test.wantCode)
			}
			assertFeatureOptionCodes(t, features, test.wantCode, test.wantOptionCodes)
		})
	}
}

func TestDeriveEurocodeFeaturesRequiresContextualEvidence(t *testing.T) {
	features := deriveEurocodeFeatures(
		productsource.Product{Description: "обычное стекло"},
		eurocode.Facts{Options: "MOPCHKAEGJ"},
	)

	for _, featureCode := range []string{
		"rain_sensor",
		"humidity_sensor",
		"adas_camera",
		"wiper_heat",
		"full_heat_wire",
		"full_heat_film",
		"antenna",
		"era_glonass_antenna",
		"gps_antenna",
		"tv_antenna",
	} {
		if featureExists(features, featureCode) {
			t.Fatalf("feature %q must require contextual source evidence", featureCode)
		}
	}
}

func TestDeriveEurocodeFeaturesLimitsSilkscreenWindowsToWindshields(t *testing.T) {
	tests := []struct {
		name        string
		productKind eurocode.ProductKind
		wantFeature bool
	}{
		{
			name:        "windshield",
			productKind: eurocode.ProductKindWindshield,
			wantFeature: true,
		},
		{
			name:        "rear glass",
			productKind: eurocode.ProductKindRearGlass,
			wantFeature: false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			features := deriveEurocodeFeatures(
				productsource.Product{},
				eurocode.Facts{
					ProductKind: test.productKind,
					Options:     "P",
				},
			)

			if got := featureExists(features, "silkscreen_windows"); got != test.wantFeature {
				t.Fatalf("silkscreen_windows present = %v, want %v", got, test.wantFeature)
			}
		})
	}
}

func TestDeriveEurocodeFeaturesPreservesAllMatchingOptionCodes(t *testing.T) {
	features := deriveEurocodeFeatures(
		productsource.Product{Description: "ДД камера"},
		eurocode.Facts{
			Options: "MPC",
			Tokens: []eurocode.Token{
				{Type: eurocode.TokenTypeOption, Value: "M"},
				{Type: eurocode.TokenTypeOption, Value: "P"},
				{Type: eurocode.TokenTypeOption, Value: "C"},
			},
		},
	)

	assertFeatureOptionCodes(t, features, "rain_sensor", []string{"M", "P"})
	assertFeatureOptionCodes(t, features, "adas_camera", []string{"P", "C"})
}

func TestNewValidatesDependencies(t *testing.T) {
	repository := &fakeRepository{}
	decoder, err := eurocode.NewDecoder(StandardSunStripCodes)
	if err != nil {
		t.Fatalf("NewDecoder() error: %v", err)
	}

	if _, err := New(nil, repository); !errors.Is(err, ErrDecoderRequired) {
		t.Fatalf("New(nil, repository) error = %v", err)
	}
	if _, err := New(decoder, nil); !errors.Is(err, ErrRepositoryRequired) {
		t.Fatalf("New(decoder, nil) error = %v", err)
	}
}

func assertFeatureOptionCodes(
	t *testing.T,
	features []Feature,
	featureCode string,
	want []string,
) {
	t.Helper()

	for _, feature := range features {
		if feature.GlassFeatureCode != featureCode {
			continue
		}
		if !reflect.DeepEqual(feature.EurocodeOptionCodes, want) {
			t.Fatalf(
				"feature %q option codes = %#v, want %#v",
				featureCode,
				feature.EurocodeOptionCodes,
				want,
			)
		}
		return
	}

	t.Fatalf("feature %q not found in %#v", featureCode, features)
}

type fakeRepository struct {
	colors                          map[string]bool
	sunStrips                       map[string]bool
	changes                         map[string]bool
	originalProductBrandID          *int
	requestedBrandManufacturingType *string
	cameraCalibrationResolution     *CameraCalibrationResolution
	requestedCalibration            string
	requestedCalibrationEurocode    string
	cameraCalibrationCalls          int
}

func (r *fakeRepository) FindProductBrand(
	_ context.Context,
	_ string,
	glassManufacturingTypeCode *string,
) (ProductBrandReference, error) {
	r.requestedBrandManufacturingType = cloneStringPointerForTest(glassManufacturingTypeCode)
	alt := "OEM"
	return ProductBrandReference{
		ID:                   17,
		Code:                 "XYG",
		Name:                 "XYG Automotive Glass",
		BrandGroupID:         3,
		ProductClassCodeMain: "OM",
		ProductClassCodeAlt:  &alt,
	}, nil
}

func assertIntPointer(t *testing.T, name string, value *int, want int) {
	t.Helper()
	if value == nil || *value != want {
		t.Fatalf("%s = %v, want %d", name, value, want)
	}
}

func cloneStringPointerForTest(value *string) *string {
	if value == nil {
		return nil
	}

	cloned := *value
	return &cloned
}

func (r *fakeRepository) FindOriginalProductBrandID(
	context.Context,
	string,
) (*int, error) {
	return cloneIntPointer(r.originalProductBrandID), nil
}

func (r *fakeRepository) FindSupplier(
	context.Context,
	string,
) (SupplierReference, error) {
	return SupplierReference{ID: 1, Name: productsource.AGCSupplierName}, nil
}

func (r *fakeRepository) FindProductKind(
	_ context.Context,
	code eurocode.ProductKind,
) (ProductKindReference, error) {
	ids := map[eurocode.ProductKind]int{
		eurocode.ProductKindWindshield: 10,
		eurocode.ProductKindRearGlass:  20,
		eurocode.ProductKindSideGlass:  30,
		eurocode.ProductKindMoulding:   40,
		eurocode.ProductKindOther:      50,
	}

	return ProductKindReference{ID: ids[code], Code: code}, nil
}

func (r *fakeRepository) FindGlassColorID(
	_ context.Context,
	code string,
	_ int,
	_ eurocode.GlassType,
) (*int, error) {
	if !r.colors[code] {
		return nil, nil
	}

	id := 101
	return &id, nil
}

func (r *fakeRepository) FindSunStripColorID(
	_ context.Context,
	code string,
	_ int,
	_ eurocode.GlassType,
) (*int, error) {
	if !r.sunStrips[code] {
		return nil, nil
	}

	id := 202
	return &id, nil
}

func (r *fakeRepository) GlassChangeExists(_ context.Context, code string) (bool, error) {
	return r.changes[code], nil
}

func (r *fakeRepository) ResolveCameraCalibration(
	_ context.Context,
	rawCalibration string,
	eurocodeValue string,
) (*CameraCalibrationResolution, error) {
	r.cameraCalibrationCalls++
	r.requestedCalibration = rawCalibration
	r.requestedCalibrationEurocode = eurocodeValue
	if r.cameraCalibrationResolution == nil {
		return nil, nil
	}

	result := *r.cameraCalibrationResolution
	result.VehicleBrandID = cloneIntPointer(r.cameraCalibrationResolution.VehicleBrandID)
	return &result, nil
}

func newTestResolver(t *testing.T, repository Repository) *Resolver {
	t.Helper()

	decoder, err := eurocode.NewDecoder(StandardSunStripCodes)
	if err != nil {
		t.Fatalf("NewDecoder() error: %v", err)
	}

	resolver, err := New(decoder, repository)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}

	return resolver
}

func validSource() productsource.Product {
	return productsource.Product{
		Source:     models.ProductSourceAgcCatalogue,
		SourceCode: "4179517",
		ArticleNum: "4179517",
		Supplier:   productsource.AGCSupplierName,
		Brand:      "XYG",
	}
}

func featureCodes(features []Feature) []string {
	result := make([]string, 0, len(features))
	for _, feature := range features {
		result = append(result, feature.GlassFeatureCode)
	}
	return result
}

func issueCodeExists(issues []Issue, code IssueCode) bool {
	for _, issue := range issues {
		if issue.Code == code {
			return true
		}
	}
	return false
}

func assertStringPointer(t *testing.T, name string, got *string, want string) {
	t.Helper()
	if got == nil || *got != want {
		t.Fatalf("%s = %v, want %q", name, got, want)
	}
}

func TestValidateEurocodeConsistencyOptionConflicts(t *testing.T) {
	tests := []struct {
		name        string
		options     string
		description string
		issueKey    string
	}{
		{
			name:        "P and M",
			options:     "PM",
			description: "ДД камера",
			issueKey:    "eurocode_option_conflict:P:M",
		},
		{
			name:        "P and C",
			options:     "PC",
			description: "ДД камера",
			issueKey:    "eurocode_option_conflict:P:C",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := Result{}
			validateEurocodeConsistency(
				&result,
				productsource.Product{Description: test.description},
				eurocode.Facts{Present: true, Options: test.options},
			)

			issue, ok := findIssueByKey(result.Issues, test.issueKey)
			if !ok {
				t.Fatalf("Issues = %#v, missing %q", result.Issues, test.issueKey)
			}
			assertConsistencyIssue(
				t,
				issue,
				IssueCodeEurocodeOptionConflict,
				IssueFieldEurocodeFeatures,
			)
			if issue.Blocking {
				t.Fatal("Eurocode option conflict must be non-blocking")
			}
		})
	}
}

func TestValidateEurocodeConsistencyFeatureRules(t *testing.T) {
	for _, rule := range featureEvidenceRules {
		rule := rule
		t.Run(rule.FeatureCode+"/description requires option", func(t *testing.T) {
			result := Result{}
			validateEurocodeConsistency(
				&result,
				productsource.Product{Description: rule.DescriptionKeys[0]},
				eurocode.Facts{Present: true},
			)

			issueKey := "feature_option_missing:" + rule.FeatureCode
			issue, ok := findIssueByKey(result.Issues, issueKey)
			if !ok {
				t.Fatalf("Issues = %#v, missing %q", result.Issues, issueKey)
			}
			assertConsistencyIssue(
				t,
				issue,
				IssueCodeFeatureOptionMissing,
				IssueFieldEurocodeFeatures,
			)
			if got := issue.Details["direction"]; got != "description_to_eurocode" {
				t.Fatalf("direction = %#v, want description_to_eurocode", got)
			}
		})

		t.Run(rule.FeatureCode+"/option requires description", func(t *testing.T) {
			result := Result{}
			validateEurocodeConsistency(
				&result,
				productsource.Product{},
				eurocode.Facts{Present: true, Options: rule.Options[0]},
			)

			issueKey := "feature_description_missing:" + rule.FeatureCode
			issue, ok := findIssueByKey(result.Issues, issueKey)
			if !ok {
				t.Fatalf("Issues = %#v, missing %q", result.Issues, issueKey)
			}
			assertConsistencyIssue(
				t,
				issue,
				IssueCodeFeatureDescriptionMissing,
				IssueFieldDescription,
			)
			if got := issue.Details["direction"]; got != "eurocode_to_description" {
				t.Fatalf("direction = %#v, want eurocode_to_description", got)
			}
		})

		t.Run(rule.FeatureCode+"/matching evidence", func(t *testing.T) {
			result := Result{}
			validateEurocodeConsistency(
				&result,
				productsource.Product{Description: rule.DescriptionKeys[0]},
				eurocode.Facts{Present: true, Options: rule.Options[0]},
			)

			for _, issueKey := range []string{
				"feature_option_missing:" + rule.FeatureCode,
				"feature_description_missing:" + rule.FeatureCode,
			} {
				if _, exists := findIssueByKey(result.Issues, issueKey); exists {
					t.Fatalf("Issues = %#v, unexpected %q", result.Issues, issueKey)
				}
			}
		})
	}
}

func TestValidateEurocodeConsistencyNormalizesDescription(t *testing.T) {
	result := Result{}
	validateEurocodeConsistency(
		&result,
		productsource.Product{Description: "  GPS   АНТЕННА  "},
		eurocode.Facts{Present: true, Options: "GA"},
	)

	for _, issueKey := range []string{
		"feature_option_missing:gps_antenna",
		"feature_description_missing:gps_antenna",
		"feature_option_missing:antenna",
		"feature_description_missing:antenna",
	} {
		if _, exists := findIssueByKey(result.Issues, issueKey); exists {
			t.Fatalf("Issues = %#v, unexpected %q", result.Issues, issueKey)
		}
	}
}

func TestValidateEurocodeConsistencySkipsMissingEurocode(t *testing.T) {
	result := Result{}
	validateEurocodeConsistency(
		&result,
		productsource.Product{Description: "ДД камера VIN"},
		eurocode.Facts{},
	)

	if len(result.Issues) != 0 {
		t.Fatalf("Issues = %#v, want none", result.Issues)
	}
}

func assertConsistencyIssue(
	t *testing.T,
	issue Issue,
	wantCode IssueCode,
	wantField string,
) {
	t.Helper()

	if issue.Code != wantCode {
		t.Fatalf("Code = %q, want %q", issue.Code, wantCode)
	}
	if issue.Severity != IssueSeverityError {
		t.Fatalf("Severity = %q, want %q", issue.Severity, IssueSeverityError)
	}
	if issue.Field != wantField {
		t.Fatalf("Field = %q, want %q", issue.Field, wantField)
	}
	if issue.Blocking {
		t.Fatal("consistency issue must be non-blocking")
	}
	if issue.Message == "" {
		t.Fatal("Message must not be empty")
	}
	if !containsCyrillic(issue.Message) {
		t.Fatalf("Message = %q, expected Russian text", issue.Message)
	}
}

func findIssueByKey(issues []Issue, key string) (Issue, bool) {
	for _, issue := range issues {
		if issue.Key == key {
			return issue, true
		}
	}

	return Issue{}, false
}

func containsCyrillic(value string) bool {
	for _, symbol := range value {
		if unicode.In(symbol, unicode.Cyrillic) {
			return true
		}
	}

	return false
}

func (r *fakeRepository) ValidateFeatureParameterValues(
	ctx context.Context,
	featureCodes []string,
	values []models.ProductFeatureParameterResolvedValue,
) error {
	return nil
}
