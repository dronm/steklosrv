//go:build integration

package apitest

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"
)

func TestMediaBankEntryCategoryCatalogue(t *testing.T) {
	c := NewClient(t)
	c.Login(t)
	category := c.DoJSON(t, http.MethodPost, "/api/media-bank-entry-categories", map[string]any{
		"code": "category_catalogue_test", "name": "Категория для проверки",
	}, http.StatusCreated)
	id := IntFromJSON(t, category, "id")
	path := fmt.Sprintf("/api/media-bank-entry-categories/%d", id)
	t.Cleanup(func() { c.DeleteIgnore(t, path) })
	c.DoJSON(t, http.MethodPatch, path, map[string]any{"name": "Новое название"}, http.StatusOK)
	detail := c.DoJSON(t, http.MethodGet, path, nil, http.StatusOK)
	if StringFromJSON(t, detail, "name") != "Новое название" {
		t.Fatalf("category name was not updated: %#v", detail)
	}
	c.DoJSON(t, http.MethodPatch, path, map[string]any{"code": "Invalid"}, http.StatusBadRequest)
	c.DoJSON(t, http.MethodDelete, path, nil, http.StatusOK)
	c.DoJSON(t, http.MethodGet, path, nil, http.StatusNotFound)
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

	category := c.DoJSON(t, http.MethodPost, "/api/media-bank-entry-categories", map[string]any{
		"code": "certificate_" + assetID, "name": "Сертификаты",
	}, http.StatusCreated)
	categoryID := IntFromJSON(t, category, "id")
	categoryPath := fmt.Sprintf("/api/media-bank-entry-categories/%d", categoryID)
	t.Cleanup(func() { c.DeleteIgnore(t, categoryPath) })
	code := "certificate_cups_2026_a3_landscape_" + assetID
	path := "/api/media-bank-entries/" + code
	created := c.DoJSON(t, http.MethodPost, "/api/media-bank-entries", map[string]any{
		"code":                         code,
		"name":                         "Сертификат (2026) на фоне кубков",
		"description":                  "Горизонтальная версия",
		"media_bank_entry_category_id": categoryID,
		"media_asset_id":               assetID,
		"subject_year":                 2026,
		"layout_orientation":           "landscape",
		"format_label":                 "A3",
		"is_active":                    true,
	}, http.StatusCreated)
	if got := StringFromJSON(t, created, "code"); got != code {
		t.Fatalf("created photo-bank entry code = %q, want %q: %#v", got, code, created)
	}
	t.Cleanup(func() { c.DeleteIgnore(t, path) })

	c.DoJSON(t, http.MethodDelete, categoryPath, nil, http.StatusConflict)
	detail := c.DoJSON(t, http.MethodGet, path, nil, http.StatusOK)
	if IntFromJSON(t, detail, "media_bank_entry_category_id") != categoryID {
		t.Fatalf("wrong category: %#v", detail)
	}
	if StringFromJSON(t, detail, "category_name") != "Сертификаты" {
		t.Fatalf("wrong category name: %#v", detail)
	}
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
			"media_bank_entry_category_id": map[string]any{"o": "e", "v": categoryID},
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
