//go:build integration

package apitest

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"
)

func TestProductBrandGlassPhotos(t *testing.T) {
	c := NewClient(t)
	c.Login(t)
	brandID := createProductBrand(t, c, "GLASS_PHOTO_BRAND")
	basePath := "/api/product-brand-glass-photos"
	created := c.DoJSON(t, http.MethodPost, basePath, map[string]any{
		"product_brand_id": brandID, "photo_color": "green",
	}, http.StatusCreated)
	id := IntFromJSON(t, created, "id")
	path := fmt.Sprintf("%s/%d", basePath, id)
	t.Cleanup(func() { c.DeleteIgnore(t, path) })
	detail := c.DoJSON(t, http.MethodGet, path, nil, http.StatusOK)
	for _, field := range []string{"is_acoustic", "has_hud", "has_full_heat_wire", "bsz_manufactured", "media_asset_is_active"} {
		if detail[field] != false {
			t.Fatalf("%s default must be false: %#v", field, detail)
		}
	}
	if detail["media_asset_id"] != nil || detail["is_active"] != false {
		t.Fatalf("new entry must be inactive without an asset: %#v", detail)
	}
	if StringFromJSON(t, detail, "product_brand_name") == "" || StringFromJSON(t, detail, "product_brand_code") == "" {
		t.Fatalf("brand labels must be present: %#v", detail)
	}
	if StringFromJSON(t, detail, "created_at") == "" || StringFromJSON(t, detail, "updated_at") == "" {
		t.Fatalf("timestamps must be present: %#v", detail)
	}
	// The same options are a duplicate even when the BSZ flag differs.
	c.DoJSON(t, http.MethodPost, basePath, map[string]any{
		"product_brand_id": brandID, "photo_color": "green", "bsz_manufactured": true,
	}, http.StatusConflict)
	c.DoJSON(t, http.MethodPost, basePath, map[string]any{
		"product_brand_id": brandID, "photo_color": "invalid",
	}, http.StatusBadRequest)
	c.DoJSON(t, http.MethodPatch, path, map[string]any{"photo_color": nil}, http.StatusBadRequest)
	c.DoJSON(t, http.MethodPatch, path, map[string]any{"id": id + 1}, http.StatusBadRequest)
	c.DoJSON(t, http.MethodPatch, path, map[string]any{"created_at": "2000-01-01T00:00:00Z"}, http.StatusBadRequest)
	c.DoJSON(t, http.MethodPatch, path, map[string]any{"media_asset_id": "missing_photo_asset"}, http.StatusBadRequest)

	asset := c.DoMultipartFile(t, http.MethodPost, "/api/media-assets", "file",
		writeAPIProductImageTestPNG(t), map[string]string{"name": "Brand glass photo", "is_active": "true"}, http.StatusCreated)
	assetID := StringFromJSON(t, asset, "id")
	assetPath := "/api/media-assets/" + assetID
	t.Cleanup(func() {
		c.DeleteIgnore(t, path)
		c.DeleteIgnore(t, assetPath)
	})
	c.DoJSON(t, http.MethodPatch, path, map[string]any{
		"media_asset_id": assetID, "is_acoustic": true, "bsz_manufactured": true,
	}, http.StatusOK)
	detail = c.DoJSON(t, http.MethodGet, path, nil, http.StatusOK)
	if StringFromJSON(t, detail, "media_asset_id") != assetID || StringFromJSON(t, detail, "stored_url") == "" {
		t.Fatalf("uploaded photo and URL must be available: %#v", detail)
	}
	if detail["is_acoustic"] != true || detail["bsz_manufactured"] != true || detail["photo_color"] != "green" {
		t.Fatalf("partial update must preserve omitted color: %#v", detail)
	}
	c.DoJSON(t, http.MethodDelete, assetPath, nil, http.StatusBadRequest)

	params := mustCollectionParamsJSON(t, map[string]any{
		"from": 0, "count": 100,
		"filter": []any{map[string]any{"f": map[string]any{
			"product_brand_id": map[string]any{"o": "e", "v": brandID},
		}}},
	})
	list := c.DoJSON(t, http.MethodGet, basePath+"?params="+url.QueryEscape(params), nil, http.StatusOK)
	rows, ok := list["rows"].([]any)
	if !ok || len(rows) != 1 {
		t.Fatalf("brand filtering must return one row: %#v", list)
	}
	c.DoJSON(t, http.MethodPatch, path, map[string]any{"media_asset_id": nil, "is_acoustic": false}, http.StatusOK)
	detail = c.DoJSON(t, http.MethodGet, path, nil, http.StatusOK)
	if detail["media_asset_id"] != nil || detail["is_acoustic"] != false || detail["photo_color"] != "green" || detail["stored_url"] != "" {
		t.Fatalf("null clearing and explicit false must persist: %#v", detail)
	}
	c.DoJSON(t, http.MethodDelete, assetPath, nil, http.StatusOK)
	c.DoJSON(t, http.MethodDelete, path, nil, http.StatusOK)
	c.DoJSON(t, http.MethodGet, path, nil, http.StatusNotFound)
}
