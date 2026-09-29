//go:build integration

package apitest

import (
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"
)

func TestMediaBankCategoryAutocomplete(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	asset := c.DoMultipartFile(t, http.MethodPost, "/api/media-assets", "file",
		writeAPIProductImageTestPNG(t), map[string]string{
			"name": "Category autocomplete test image", "is_active": "true",
		}, http.StatusCreated)
	assetID := StringFromJSON(t, asset, "id")
	t.Cleanup(func() { c.DeleteIgnore(t, "/api/media-assets/"+assetID) })

	prefix := "photo_category_" + assetID
	want := []any{prefix + "_a", prefix + "_b"}
	for i, category := range []string{prefix + "_a", prefix + "_a", prefix + "_b"} {
		code := "category_option_" + string(rune('a'+i)) + "_" + assetID
		path := "/api/media-bank-entries/" + code
		c.DoJSON(t, http.MethodPost, "/api/media-bank-entries", map[string]any{
			"code":           code,
			"name":           "Test photo category",
			"category_code":  category,
			"media_asset_id": assetID,
			"is_active":      i != 2,
		}, http.StatusCreated)
		t.Cleanup(func() { c.DeleteIgnore(t, path) })
	}

	actual := c.DoJSONArray(t, http.MethodGet,
		"/api/media-bank-categories?q="+url.QueryEscape(strings.ToUpper(prefix)), nil, http.StatusOK)
	if !reflect.DeepEqual(actual, want) {
		t.Fatalf("category autocomplete = %#v, want %#v", actual, want)
	}

	// A typed percent sign must be treated as a literal, not as a LIKE wildcard.
	actual = c.DoJSONArray(t, http.MethodGet,
		"/api/media-bank-categories?q="+url.QueryEscape(prefix+"_%"), nil, http.StatusOK)
	if len(actual) != 0 {
		t.Fatalf("category autocomplete with a literal percent = %#v, want no results", actual)
	}
}

func TestMediaBankEntryResolvesReusableAsset(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	asset := c.DoMultipartFile(t, http.MethodPost, "/api/media-assets", "file",
		writeAPIProductImageTestPNG(t), map[string]string{
			"name":      "Certificate 2026, A3 landscape",
			"is_active": "true",
		}, http.StatusCreated)
	assetID := StringFromJSON(t, asset, "id")
	assetPath := "/api/media-assets/" + assetID
	t.Cleanup(func() { c.DeleteIgnore(t, assetPath) })

	code := "certificate_cups_2026_a3_landscape_" + assetID
	path := "/api/media-bank-entries/" + code
	created := c.DoJSON(t, http.MethodPost, "/api/media-bank-entries", map[string]any{
		"code":               code,
		"name":               "Сертификат (2026) на фоне кубков",
		"description":        "Горизонтальная версия",
		"category_code":      "certificate",
		"media_asset_id":     assetID,
		"subject_year":       2026,
		"layout_orientation": "landscape",
		"format_label":       "A3",
		"is_active":          true,
	}, http.StatusCreated)
	if got := StringFromJSON(t, created, "code"); got != code {
		t.Fatalf("created photo-bank entry code = %q, want %q: %#v", got, code, created)
	}
	t.Cleanup(func() { c.DeleteIgnore(t, path) })

	detail := c.DoJSON(t, http.MethodGet, path, nil, http.StatusOK)
	if StringFromJSON(t, detail, "media_asset_id") != assetID {
		t.Fatalf("photo-bank entry points at another asset: %#v", detail)
	}
	resolved := c.DoJSON(t, http.MethodGet, path+"/resolve", nil, http.StatusOK)
	if StringFromJSON(t, resolved, "stored_url") == "" {
		t.Fatalf("photo-bank entry has no stored image URL: %#v", resolved)
	}
	c.DoJSON(t, http.MethodPatch, path, map[string]any{"code": "changed_certificate"}, http.StatusBadRequest)
	c.DoJSON(t, http.MethodPatch, path, map[string]any{"code": nil}, http.StatusBadRequest)

	params := mustCollectionParamsJSON(t, map[string]any{
		"from": 0, "count": 10,
		"filter": []any{map[string]any{"f": map[string]any{
			"category_code": map[string]any{"o": "e", "v": "certificate"},
		}}},
	})
	list := c.DoJSON(t, http.MethodGet,
		"/api/media-bank-entries?params="+url.QueryEscape(params), nil, http.StatusOK)
	rows, ok := list["rows"].([]any)
	if !ok || len(rows) == 0 {
		t.Fatalf("expected certificate in photo-bank list: %#v", list)
	}

	c.DoJSON(t, http.MethodDelete, assetPath, nil, http.StatusBadRequest)
	c.DoJSON(t, http.MethodPatch, assetPath, map[string]any{"is_active": false}, http.StatusOK)
	c.DoJSON(t, http.MethodGet, path+"/resolve", nil, http.StatusNotFound)
	c.DoJSON(t, http.MethodPatch, assetPath, map[string]any{"is_active": true}, http.StatusOK)
	c.DoJSON(t, http.MethodPatch, path, map[string]any{"is_active": false}, http.StatusOK)
	c.DoJSON(t, http.MethodGet, path, nil, http.StatusOK)
	c.DoJSON(t, http.MethodGet, path+"/resolve", nil, http.StatusNotFound)
	c.DoJSON(t, http.MethodDelete, path, nil, http.StatusOK)
	c.DoJSON(t, http.MethodDelete, assetPath, nil, http.StatusOK)
}
