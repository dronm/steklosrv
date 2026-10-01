package models

import (
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/dronm/modelbind"
)

func TestPhotoColorValues(t *testing.T) {
	expected := []string{"clear", "blue", "green", "athermal", "gray", "bronze"}
	if actual := PhotoColorValues(); !reflect.DeepEqual(actual, expected) {
		t.Fatalf("PhotoColorValues() = %v, want %v", actual, expected)
	}
	for _, value := range expected {
		if !PhotoColor(value).IsValid() || PhotoColor(value).String() != value {
			t.Fatalf("photo color %q must be valid and preserve its value", value)
		}
	}
	for _, value := range []string{"", "invalid", "green_athermal", "Green"} {
		if PhotoColor(value).IsValid() {
			t.Fatalf("photo color %q must be invalid", value)
		}
	}
}

func TestProductBrandGlassPhotoInput(t *testing.T) {
	RegisterModelbindEnums()
	for _, value := range PhotoColorValues() {
		input, err := decodeProductBrandGlassPhotoInput(`{"product_brand_id":1,"photo_color":"` + value + `"}`)
		if err != nil {
			t.Fatalf("decode photo color %q: %v", value, err)
		}
		if err := input.Validate(true); err != nil {
			t.Fatalf("validate photo color %q: %v", value, err)
		}
	}
	for _, body := range []string{
		`{"product_brand_id":1,"photo_color":"invalid"}`,
		`{"product_brand_id":1,"photo_color":null}`,
		`{"product_brand_id":1}`,
	} {
		input, err := decodeProductBrandGlassPhotoInput(body)
		if err == nil && input.Validate(true) == nil {
			t.Fatalf("invalid color input must fail: %s", body)
		}
	}
	t.Run("explicit null preserves patch presence", func(t *testing.T) {
		input, err := decodeProductBrandGlassPhotoInput(`{"media_asset_id":null,"is_acoustic":false}`)
		if err != nil {
			t.Fatalf("decode photo clearing patch: %v", err)
		}
		if err := input.Validate(false); err != nil {
			t.Fatalf("validate photo clearing patch: %v", err)
		}
		if !input.IsPresent("media_asset_id") || input.Model.MediaAssetID != nil {
			t.Fatal("explicit media_asset_id null must remain present with a nil pointer")
		}
		if !input.IsPresent("is_acoustic") || input.Model.IsAcoustic {
			t.Fatal("explicit false must remain present")
		}
		if input.IsPresent("photo_color") {
			t.Fatal("omitted color must remain absent in a partial update")
		}
	})
}

func decodeProductBrandGlassPhotoInput(body string) (modelbind.ModelInput[*ProductBrandGlassPhoto], error) {
	request := httptest.NewRequest("PATCH", "/product-brand-glass-photos/1", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	return modelbind.DecodeRequestInput[*ProductBrandGlassPhoto](request)
}
