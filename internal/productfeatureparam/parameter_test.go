package productfeatureparam

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/dronm/steklomarket/internal/models"
)

func TestEncodeSetInput(t *testing.T) {
	integer := 2
	text := " value "

	tests := []struct {
		name    string
		input   models.ProductFeatureParameterSetInput
		want    any
		wantErr bool
	}{
		{
			name: "single catalogue",
			input: models.ProductFeatureParameterSetInput{
				CatalogueValueCodes: []string{"static_dynamic"},
			},
			want: "static_dynamic",
		},
		{
			name: "multiple catalogue",
			input: models.ProductFeatureParameterSetInput{
				CatalogueValueCodes: []string{"small_trapezoid", "cutout"},
			},
			want: []any{"small_trapezoid", "cutout"},
		},
		{
			name:  "integer",
			input: models.ProductFeatureParameterSetInput{IntegerValue: &integer},
			want:  float64(2),
		},
		{
			name:  "trim text",
			input: models.ProductFeatureParameterSetInput{TextValue: &text},
			want:  "value",
		},
		{
			name: "conflicting values",
			input: models.ProductFeatureParameterSetInput{
				CatalogueValueCodes: []string{"static"},
				IntegerValue:        &integer,
			},
			wantErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			data, err := EncodeSetInput(test.input)
			if test.wantErr {
				if err == nil {
					t.Fatal("EncodeSetInput() error = nil, want error")
				}
				return
			}
			if err != nil {
				t.Fatalf("EncodeSetInput(): %v", err)
			}
			var got any
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatalf("decode result: %v", err)
			}
			if !reflect.DeepEqual(got, test.want) {
				t.Fatalf("EncodeSetInput() = %#v, want %#v", got, test.want)
			}
		})
	}
}
