package models

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dronm/modelbind"
)

func TestProductKindPhotoCaptionIsOptionalEditableText(t *testing.T) {
	for _, test := range []struct {
		body    string
		present bool
		value   string
	}{
		{body: `{"code":"windshield","name":"Ветровые","sort_order":10,"is_active":true}`},
		{body: `{"photo_caption":"лобовое стекло"}`, present: true, value: "лобовое стекло"},
		{body: `{"photo_caption":"  заднее стекло / Toyota  "}`, present: true, value: "  заднее стекло / Toyota  "},
		{body: `{"photo_caption":""}`, present: true},
	} {
		request := httptest.NewRequest("PATCH", "/product-kinds/1", strings.NewReader(test.body))
		request.Header.Set("Content-Type", "application/json")
		input, err := modelbind.DecodeRequestInput[*ProductKind](request)
		if err != nil {
			t.Fatalf("decode caption: %v", err)
		}
		if input.IsPresent("photo_caption") != test.present || input.Model.PhotoCaption != test.value {
			t.Fatalf("optional caption presence/value lost: %+v", input.Model)
		}
		if err := input.Validate(false); err != nil {
			t.Fatalf("validate caption: %v", err)
		}
	}
	for _, body := range []string{`{"photo_caption":123}`, `{"photo_caption":true}`, `{"photo_caption":["glass"]}`} {
		request := httptest.NewRequest("PATCH", "/product-kinds/1", strings.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		if _, err := modelbind.DecodeRequestInput[*ProductKind](request); err == nil {
			t.Fatalf("non-text caption accepted: %s", body)
		}
	}
	data, err := json.Marshal(ProductKind{PhotoCaption: "лобовое стекло"})
	if err != nil {
		t.Fatal(err)
	}
	var response map[string]any
	if err := json.Unmarshal(data, &response); err != nil || response["photo_caption"] != "лобовое стекло" {
		t.Fatalf("caption missing from catalogue response: %s, %v", data, err)
	}
}
