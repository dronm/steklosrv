package models

import "testing"

func TestVehicleBrandShortNameValidation(t *testing.T) {
	RegisterModelbindEnums()

	tests := []struct {
		name    string
		body    string
		present bool
		wantErr bool
	}{
		{name: "missing remains absent", body: `{}`},
		{name: "explicit null clears value", body: `{"name_short":null}`, present: true},
		{name: "seed code", body: `{"name_short":"NSU"}`, present: true},
		{name: "editable short label", body: `{"name_short":"Brand alias"}`, present: true},
		{name: "sixteen characters", body: `{"name_short":"1234567890123456"}`, present: true},
		{name: "too long", body: `{"name_short":"12345678901234567"}`, present: true, wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			input, err := decodeVehicleBrandInput(test.body)
			if err != nil {
				t.Fatalf("decode request: %v", err)
			}
			if input.IsPresent("name_short") != test.present {
				t.Fatalf("name_short presence: got %v, want %v", input.IsPresent("name_short"), test.present)
			}
			if err := input.Validate(false); (err != nil) != test.wantErr {
				t.Fatalf("validation error = %v, wantErr %v", err, test.wantErr)
			}
		})
	}
}
