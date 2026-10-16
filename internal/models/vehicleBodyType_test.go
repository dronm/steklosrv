package models

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dronm/modelbind"
)

func TestVehicleBodyTypeOptionalTextFields(t *testing.T) {
	for _, body := range []string{
		`{"name":"Седан","is_active":true}`,
		`{"name":"Седан","is_active":true,"article_code":null,"title":null,"description":null}`,
		`{"name":"Седан","is_active":true,"article_code":"4D Sed","title":"в кузове седан","description":"Sedan (четырёхдверный седан)"}`,
	} {
		request := httptest.NewRequest("POST", "/vehicle-body-types", strings.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		input, err := modelbind.DecodeRequestInput[*VehicleBodyType](request)
		if err != nil {
			t.Fatalf("decode body type: %v", err)
		}
		if err := input.Validate(true); err != nil {
			t.Fatalf("validate body type without generic code: %v", err)
		}
		data, err := json.Marshal(input.Model)
		if err != nil {
			t.Fatal(err)
		}
		var response map[string]json.RawMessage
		if err := json.Unmarshal(data, &response); err != nil {
			t.Fatal(err)
		}
		if _, exists := response["code"]; exists {
			t.Fatal("generic code must not remain in the body type contract")
		}
		for _, key := range []string{"article_code", "title", "description"} {
			if _, exists := response[key]; !exists {
				t.Fatalf("nullable %s must be explicit in the catalogue response", key)
			}
		}
	}
}

func TestVehicleGroupBodyUsesNullableIDReference(t *testing.T) {
	for _, test := range []struct {
		body    string
		present bool
		wantErr bool
	}{
		{body: `{}`},
		{body: `{"vehicle_body_type_id":null}`, present: true},
		{body: `{"vehicle_body_type_id":7}`, present: true},
		{body: `{"vehicle_body_type_id":0}`, present: true, wantErr: true},
		{body: `{"vehicle_body_type_id":-1}`, present: true, wantErr: true},
		{body: `{"vehicle_body_type_id":2147483648}`, present: true, wantErr: true},
	} {
		request := httptest.NewRequest("PATCH", "/vehicle-group-bodies/1", strings.NewReader(test.body))
		request.Header.Set("Content-Type", "application/json")
		input, err := modelbind.DecodeRequestInput[*VehicleGroupBody](request)
		if err != nil {
			t.Fatal(err)
		}
		if input.IsPresent("vehicle_body_type_id") != test.present {
			t.Fatalf("reference presence incorrect for %s", test.body)
		}
		if err := input.Validate(false); (err != nil) != test.wantErr {
			t.Fatalf("reference validation = %v for %s", err, test.body)
		}
	}
	ref := &Ref{Descr: "Седан"}
	ref.Keys.ID = 7
	id := 7
	for _, row := range []any{
		VehicleGroupBodyList{VehicleBodyTypeID: &id, BodyType: ref},
		VehicleGroupEffectiveBodyList{VehicleBodyTypeID: &id, BodyType: ref},
	} {
		data, err := json.Marshal(row)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(data), "body_type_code") || !strings.Contains(string(data), `"vehicle_body_type_id":7`) || !strings.Contains(string(data), `"keys":{"id":7}`) {
			t.Fatalf("body projection must expose an ID reference: %s", data)
		}
	}
}
