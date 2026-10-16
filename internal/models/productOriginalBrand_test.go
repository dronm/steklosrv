package models

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dronm/modelbind"
)

func TestProductOriginalBrandInput(t *testing.T) {
	RegisterModelbindEnums()
	longText := strings.Repeat("BMW / Audi / Toyota — оригинальный бренд\n", 1000)
	tests := []struct {
		name    string
		body    string
		present bool
		value   *string
	}{
		{name: "missing remains absent", body: `{}`},
		{name: "null clears value", body: `{"original_brand":null}`, present: true},
		{name: "empty text remains text", body: `{"original_brand":""}`, present: true, value: productOriginalBrandString("")},
		{name: "free text retains whitespace and line breaks", body: `{"original_brand":"  BMW / Audi\nToyota  "}`, present: true, value: productOriginalBrandString("  BMW / Audi\nToyota  ")},
		{name: "long text has no short-name limit", body: productOriginalBrandJSON(t, longText), present: true, value: &longText},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			input, err := decodeProductOriginalBrandInput(test.body)
			if err != nil {
				t.Fatalf("decode request: %v", err)
			}
			if input.IsPresent("original_brand") != test.present {
				t.Fatalf("original_brand presence = %v, want %v", input.IsPresent("original_brand"), test.present)
			}
			if err := input.Validate(false); err != nil {
				t.Fatalf("validate partial product update: %v", err)
			}
			if test.value == nil {
				if input.Model.OriginalBrand != nil {
					t.Fatalf("original_brand = %q, want nil", *input.Model.OriginalBrand)
				}
			} else if input.Model.OriginalBrand == nil || *input.Model.OriginalBrand != *test.value {
				t.Fatal("original_brand text must remain unchanged when decoded")
			}

			data, err := json.Marshal(input.Model)
			if err != nil {
				t.Fatalf("encode product response: %v", err)
			}
			var response map[string]json.RawMessage
			if err := json.Unmarshal(data, &response); err != nil {
				t.Fatalf("decode product response: %v", err)
			}
			if _, ok := response["original_brand"]; !ok {
				t.Fatal("product responses must expose original_brand")
			}
			var roundTrip *string
			if err := json.Unmarshal(response["original_brand"], &roundTrip); err != nil {
				t.Fatalf("decode response original_brand: %v", err)
			}
			if test.value == nil && roundTrip != nil || test.value != nil && (roundTrip == nil || *roundTrip != *test.value) {
				t.Fatal("product responses must preserve nullable original_brand text")
			}
		})
	}
}

func TestProductOriginalBrandRejectsNonText(t *testing.T) {
	for _, body := range []string{
		`{"original_brand":123}`,
		`{"original_brand":true}`,
		`{"original_brand":["BMW"]}`,
		`{"original_brand":{"name":"BMW"}}`,
	} {
		if _, err := decodeProductOriginalBrandInput(body); err == nil {
			t.Fatalf("non-text original_brand must fail decoding: %s", body)
		}
	}
}

func decodeProductOriginalBrandInput(body string) (modelbind.ModelInput[*Product], error) {
	request := httptest.NewRequest("PATCH", "/products/1", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	return modelbind.DecodeRequestInput[*Product](request)
}

func productOriginalBrandJSON(t *testing.T, value string) string {
	t.Helper()
	data, err := json.Marshal(map[string]string{"original_brand": value})
	if err != nil {
		t.Fatalf("encode original_brand fixture: %v", err)
	}
	return string(data)
}

func productOriginalBrandString(value string) *string {
	return &value
}
