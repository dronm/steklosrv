package models

import (
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/dronm/modelbind"
	"github.com/dronm/modelbind/metadata"
)

func TestRegisterModelbindEnums(t *testing.T) {
	originalEnums := metadata.Enums
	metadata.Enums = nil
	t.Cleanup(func() {
		metadata.Enums = originalEnums
	})

	RegisterModelbindEnums()

	tests := map[string][]string{
		ModelbindEnumRoleID:                             RoleIDValues(),
		ModelbindEnumVehicleDefaultName:                 VehicleDefaultNameValues(),
		ModelbindEnumVehicleGenerationDescrType:         VehicleGenerationDescrTypeValues(),
		ModelbindEnumVehicleGenerationNumDescrType:      VehicleGenerationNumDescrTypeValues(),
		ModelbindEnumProductSource:                      ProductSourceValues(),
		ModelbindEnumProductParseStatus:                 ProductParseStatusValues(),
		ModelbindEnumProductParseIssueSeverity:          ProductParseIssueSeverityValues(),
		ModelbindEnumProductParseIssueState:             ProductParseIssueStateValues(),
		ModelbindEnumGlassFeatureSummarySection:         GlassFeatureSummarySectionValues(),
		ModelbindEnumGlassFeatureParameterValueType:     GlassFeatureParameterValueTypeValues(),
		ModelbindEnumProductFeatureParameterValueSource: ProductFeatureParameterValueSourceValues(),
		ModelbindEnumPhotoColor:                         PhotoColorValues(),
	}

	for enumID, expected := range tests {
		actual, ok := metadata.Enums[enumID]
		if !ok {
			t.Fatalf("enum %q is not registered", enumID)
		}
		if !reflect.DeepEqual(actual, expected) {
			t.Fatalf("enum %q values: got %v, want %v", enumID, actual, expected)
		}
	}
}

func TestModelbindValidatesNamedStringEnums(t *testing.T) {
	RegisterModelbindEnums()

	t.Run("role", func(t *testing.T) {
		validInput, err := decodeUserInput(`{"role_id":"admin"}`)
		if err != nil {
			t.Fatalf("decode valid role: %v", err)
		}
		if err := validInput.Validate(false); err != nil {
			t.Fatalf("validate valid role: %v", err)
		}

		invalidInput, err := decodeUserInput(`{"role_id":"invalid"}`)
		if err != nil {
			t.Fatalf("decode invalid role: %v", err)
		}
		if err := invalidInput.Validate(false); err == nil {
			t.Fatal("invalid role must fail validation")
		}
	})

	t.Run("nullable role", func(t *testing.T) {
		validInput, err := decodeMainMenuInput(`{"role_id":"admin"}`)
		if err != nil {
			t.Fatalf("decode valid nullable role: %v", err)
		}
		if err := validInput.Validate(false); err != nil {
			t.Fatalf("validate valid nullable role: %v", err)
		}

		invalidInput, err := decodeMainMenuInput(`{"role_id":"invalid"}`)
		if err != nil {
			t.Fatalf("decode invalid nullable role: %v", err)
		}
		if err := invalidInput.Validate(false); err == nil {
			t.Fatal("invalid nullable role must fail validation")
		}
	})

	t.Run("vehicle default name", func(t *testing.T) {
		validInput, err := decodeVehicleBrandInput(`{"default_name":"lat"}`)
		if err != nil {
			t.Fatalf("decode valid vehicle default name: %v", err)
		}
		if err := validInput.Validate(false); err != nil {
			t.Fatalf("validate valid vehicle default name: %v", err)
		}

		invalidInput, err := decodeVehicleBrandInput(`{"default_name":"invalid"}`)
		if err != nil {
			t.Fatalf("decode invalid vehicle default name: %v", err)
		}
		if err := invalidInput.Validate(false); err == nil {
			t.Fatal("invalid vehicle default name must fail validation")
		}
	})

	t.Run("generation description type", func(t *testing.T) {
		validInput, err := decodeVehicleGroupInput(`{"generation_descr_type":"code"}`)
		if err != nil {
			t.Fatalf("decode valid generation description type: %v", err)
		}
		if err := validInput.Validate(false); err != nil {
			t.Fatalf("validate valid generation description type: %v", err)
		}

		invalidInput, err := decodeVehicleGroupInput(`{"generation_descr_type":"invalid"}`)
		if err != nil {
			t.Fatalf("decode invalid generation description type: %v", err)
		}
		if err := invalidInput.Validate(false); err == nil {
			t.Fatal("invalid generation description type must fail validation")
		}
	})

	t.Run("generation number description type", func(t *testing.T) {
		validInput, err := decodeVehicleGroupInput(`{"generation_num_descr_type":"arab"}`)
		if err != nil {
			t.Fatalf("decode valid generation number description type: %v", err)
		}
		if err := validInput.Validate(false); err != nil {
			t.Fatalf("validate valid generation number description type: %v", err)
		}

		invalidInput, err := decodeVehicleGroupInput(`{"generation_num_descr_type":"invalid"}`)
		if err != nil {
			t.Fatalf("decode invalid generation number description type: %v", err)
		}
		if err := invalidInput.Validate(false); err == nil {
			t.Fatal("invalid generation number description type must fail validation")
		}
	})

	t.Run("product source", func(t *testing.T) {
		validInput, err := decodeProductInput(`{"product_source":"agc_catalogue"}`)
		if err != nil {
			t.Fatalf("decode valid product source: %v", err)
		}
		if err := validInput.Validate(false); err != nil {
			t.Fatalf("validate valid product source: %v", err)
		}

		invalidInput, err := decodeProductInput(`{"product_source":"invalid"}`)
		if err != nil {
			t.Fatalf("decode invalid product source: %v", err)
		}
		if err := invalidInput.Validate(false); err == nil {
			t.Fatal("invalid product source must fail validation")
		}
	})

	t.Run("product parse issue state", func(t *testing.T) {
		validInput, err := decodeProductParseIssueUpdate(`{"state":"resolved"}`)
		if err != nil {
			t.Fatalf("decode valid product parse issue state: %v", err)
		}
		if err := validInput.Validate(false); err != nil {
			t.Fatalf("validate valid product parse issue state: %v", err)
		}

		invalidInput, err := decodeProductParseIssueUpdate(`{"state":"invalid"}`)
		if err != nil {
			t.Fatalf("decode invalid product parse issue state: %v", err)
		}
		if err := invalidInput.Validate(false); err == nil {
			t.Fatal("invalid product parse issue state must fail validation")
		}
	})

}

func TestEnumValuesAreValid(t *testing.T) {
	for _, value := range []RoleID{RoleIDAdmin} {
		if !value.IsValid() {
			t.Fatalf("role %q must be valid", value)
		}
	}

	for _, value := range []ProductParseStatus{
		ProductParseStatusSuccess,
		ProductParseStatusWarning,
		ProductParseStatusError,
		ProductParseStatusSkipped,
	} {
		if !value.IsValid() {
			t.Fatalf("product parse status %q must be valid", value)
		}
	}

	for _, value := range []ProductParseIssueSeverity{
		ProductParseIssueSeverityWarning,
		ProductParseIssueSeverityError,
	} {
		if !value.IsValid() {
			t.Fatalf("product parse issue severity %q must be valid", value)
		}
	}

	for _, value := range []ProductParseIssueState{
		ProductParseIssueStateOpen,
		ProductParseIssueStateResolved,
		ProductParseIssueStateIgnored,
	} {
		if !value.IsValid() {
			t.Fatalf("product parse issue state %q must be valid", value)
		}
	}
	for _, value := range []GlassFeatureParameterValueType{
		GlassFeatureParameterValueTypeCatalogue,
		GlassFeatureParameterValueTypeInteger,
		GlassFeatureParameterValueTypeBoolean,
		GlassFeatureParameterValueTypeText,
	} {
		if !value.IsValid() {
			t.Fatalf("glass feature parameter value type %q must be valid", value)
		}
	}

	for _, value := range []ProductFeatureParameterValueSource{
		ProductFeatureParameterValueSourceParsed,
		ProductFeatureParameterValueSourceManual,
	} {
		if !value.IsValid() {
			t.Fatalf("product feature parameter source %q must be valid", value)
		}
	}

	for _, value := range []GlassProperty{
		GlassPropertyAthermal,
		GlassPropertySolarControl,
		GlassPropertyAcoustic,
		GlassPropertyHUD,
		GlassPropertyHydrophobic,
	} {
		if !value.IsValid() {
			t.Fatalf("glass property %q must be valid", value)
		}
	}

	for _, value := range []VehicleDefaultName{VehicleDefaultNameRus, VehicleDefaultNameLat} {
		if !value.IsValid() {
			t.Fatalf("vehicle default name %q must be valid", value)
		}
	}

	for _, value := range []VehicleGenerationDescrType{
		VehicleGenerationDescrTypeCode,
		VehicleGenerationDescrTypeNum,
	} {
		if !value.IsValid() {
			t.Fatalf("vehicle generation description type %q must be valid", value)
		}
	}

	for _, value := range []VehicleGenerationNumDescrType{
		VehicleGenerationNumDescrTypeArab,
		VehicleGenerationNumDescrTypeRome,
	} {
		if !value.IsValid() {
			t.Fatalf("vehicle generation number description type %q must be valid", value)
		}
	}

	for _, value := range []ProductSource{ProductSourceAgcCatalogue} {
		if !value.IsValid() {
			t.Fatalf("product source %q must be valid", value)
		}
	}
}

func decodeUserInput(body string) (modelbind.ModelInput[*User], error) {
	request := httptest.NewRequest("PATCH", "/users/1", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")

	return modelbind.DecodeRequestInput[*User](request)
}

func decodeMainMenuInput(body string) (modelbind.ModelInput[*MainMenu], error) {
	request := httptest.NewRequest("PATCH", "/main-menus/1", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")

	return modelbind.DecodeRequestInput[*MainMenu](request)
}

func decodeVehicleBrandInput(body string) (modelbind.ModelInput[*VehicleBrand], error) {
	request := httptest.NewRequest("PATCH", "/vehicle-brands/1", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")

	return modelbind.DecodeRequestInput[*VehicleBrand](request)
}

func decodeVehicleGroupInput(body string) (modelbind.ModelInput[*VehicleGroup], error) {
	request := httptest.NewRequest("PATCH", "/vehicle-groups/1", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")

	return modelbind.DecodeRequestInput[*VehicleGroup](request)
}

func decodeProductParseIssueUpdate(body string) (modelbind.ModelInput[*ProductParseIssueUpdate], error) {
	request := httptest.NewRequest("PATCH", "/product-parse-issues/1", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")

	return modelbind.DecodeRequestInput[*ProductParseIssueUpdate](request)
}

func decodeProductInput(body string) (modelbind.ModelInput[*Product], error) {
	request := httptest.NewRequest("PATCH", "/products/1", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")

	return modelbind.DecodeRequestInput[*Product](request)
}
