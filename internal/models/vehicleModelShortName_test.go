package models

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dronm/modelbind"
)

func TestVehicleModelShortNameInput(t *testing.T) {
	RegisterModelbindEnums()
	longLabel := strings.Repeat("Камри / Camry XV70 — 日本語 🚘\n", 1000)
	tests := []struct {
		name      string
		body      string
		present   bool
		value     *string
		forInsert bool
	}{
		{name: "partial update omits value", body: `{}`},
		{name: "explicit null clears value", body: `{"name_short":null}`, present: true},
		{name: "empty text is allowed", body: `{"name_short":""}`, present: true, value: vehicleModelShortNameString("")},
		{name: "free label retains whitespace and punctuation", body: `{"name_short":"  Camry / Камри (XV70)\n2017–2024  "}`, present: true, value: vehicleModelShortNameString("  Camry / Камри (XV70)\n2017–2024  ")},
		{name: "long Unicode label has no short-code limit", body: vehicleModelShortNameJSON(t, longLabel), present: true, value: &longLabel},
		{name: "creation may omit short name", body: `{"name":"Camry","name_rus":"Камри","default_name":"lat","is_active":true}`, forInsert: true},
		{name: "creation accepts null short name", body: `{"name":"Camry","name_rus":"Камри","default_name":"lat","is_active":true,"name_short":null}`, present: true, forInsert: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			input, err := decodeVehicleModelShortNameInput(test.body)
			if err != nil {
				t.Fatalf("decode vehicle model request: %v", err)
			}
			if input.IsPresent("name_short") != test.present {
				t.Fatalf("name_short presence = %v, want %v", input.IsPresent("name_short"), test.present)
			}
			if err := input.Validate(test.forInsert); err != nil {
				t.Fatalf("validate vehicle model request: %v", err)
			}
			got := input.Model.NameShort
			if test.value == nil && got != nil || test.value != nil && (got == nil || *got != *test.value) {
				t.Fatal("nullable short-name text must be preserved without trimming, conversion, or truncation")
			}
		})
	}
}

func TestVehicleModelShortNameRejectsNonText(t *testing.T) {
	for _, body := range []string{
		`{"name_short":123}`,
		`{"name_short":true}`,
		`{"name_short":["Camry"]}`,
		`{"name_short":{"name":"Camry"}}`,
	} {
		if _, err := decodeVehicleModelShortNameInput(body); err == nil {
			t.Fatalf("non-text short name must fail decoding: %s", body)
		}
	}
}

func TestVehicleModelShortNameDetailAndGridJSON(t *testing.T) {
	label := "Camry / Камри XV70"
	brandID, popularityID, vehicleTypeID := 42, 3, 7
	tests := []struct {
		name  string
		model any
		want  map[string]any
	}{
		{
			name:  "detail exposes nullable edit values",
			model: VehicleModel{},
			want:  map[string]any{"name_short": nil, "vehicle_brand_id": nil, "popularity_type_id": nil, "vehicle_type_id": nil},
		},
		{
			name:  "grid exposes nullable edit values",
			model: VehicleModelList{},
			want:  map[string]any{"name_short": nil, "vehicle_brand_id": nil, "popularity_type_id": nil, "vehicle_type_id": nil},
		},
		{
			name: "detail exposes populated edit values",
			model: VehicleModel{
				NameShort: &label, VehicleBrandID: &brandID, PopularityTypeID: &popularityID, VehicleTypeID: &vehicleTypeID,
			},
			want: map[string]any{"name_short": label, "vehicle_brand_id": brandID, "popularity_type_id": popularityID, "vehicle_type_id": vehicleTypeID},
		},
		{
			name: "grid exposes populated raw reference keys",
			model: VehicleModelList{
				NameShort: &label, VehicleBrandID: &brandID, PopularityTypeID: &popularityID, VehicleTypeID: &vehicleTypeID,
			},
			want: map[string]any{"name_short": label, "vehicle_brand_id": brandID, "popularity_type_id": popularityID, "vehicle_type_id": vehicleTypeID},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			data, err := json.Marshal(test.model)
			if err != nil {
				t.Fatalf("encode vehicle model response: %v", err)
			}
			var response map[string]json.RawMessage
			if err := json.Unmarshal(data, &response); err != nil {
				t.Fatalf("decode vehicle model response: %v", err)
			}
			for key, value := range test.want {
				got, exists := response[key]
				if !exists {
					t.Fatalf("vehicle model response must expose %q for grid editing", key)
				}
				want, err := json.Marshal(value)
				if err != nil {
					t.Fatalf("encode expected %s: %v", key, err)
				}
				if string(got) != string(want) {
					t.Fatalf("response %s = %s, want %s", key, got, want)
				}
			}
		})
	}
}

func decodeVehicleModelShortNameInput(body string) (modelbind.ModelInput[*VehicleModel], error) {
	request := httptest.NewRequest("PATCH", "/vehicle-models/1", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	return modelbind.DecodeRequestInput[*VehicleModel](request)
}

func vehicleModelShortNameJSON(t *testing.T, value string) string {
	t.Helper()
	data, err := json.Marshal(map[string]string{"name_short": value})
	if err != nil {
		t.Fatalf("encode short-name fixture: %v", err)
	}
	return string(data)
}

func vehicleModelShortNameString(value string) *string {
	return &value
}
