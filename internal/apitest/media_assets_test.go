//go:build integration

package apitest

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"
)

func TestMediaAssetsAndSets(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	inputPath := writeAPIProductImageTestPNG(t)
	uploaded := c.DoMultipartFile(
		t,
		http.MethodPost,
		"/api/media-assets",
		"file",
		inputPath,
		map[string]string{
			"name":        "Shared seller certificate",
			"description": "Reusable integration test asset",
			"is_active":   "true",
		},
		http.StatusCreated,
	)
	assetID := StringFromJSON(t, uploaded, "id")
	assetPath := fmt.Sprintf("/api/media-assets/%s", assetID)
	t.Cleanup(func() {
		c.DeleteIgnore(t, assetPath)
	})

	c.DoJSON(t, http.MethodGet, assetPath, nil, http.StatusOK)
	c.DoJSON(t, http.MethodPatch, assetPath, map[string]any{
		"name":        "Updated shared seller certificate",
		"description": "Updated reusable asset",
		"is_active":   true,
	}, http.StatusOK)
	c.DoMultipartFile(
		t,
		http.MethodPost,
		assetPath+"/file",
		"file",
		inputPath,
		nil,
		http.StatusOK,
	)

	createdSet := c.DoJSON(t, http.MethodPost, "/api/media-sets", map[string]any{
		"name":        "Integration test media set",
		"description": "Reusable ordered assets",
		"is_active":   true,
	}, http.StatusCreated)
	mediaSetID := IntFromJSON(t, createdSet, "id")
	mediaSetPath := fmt.Sprintf("/api/media-sets/%d", mediaSetID)
	t.Cleanup(func() {
		c.DeleteIgnore(t, mediaSetPath)
	})

	itemsPath := "/api/media-set-items"
	c.DoJSON(t, http.MethodPost, itemsPath, map[string]any{
		"media_set_id":   mediaSetID,
		"media_asset_id": assetID,
		"sort_order":     100,
	}, http.StatusCreated)

	params := mustCollectionParamsJSON(t, map[string]any{
		"from":  0,
		"count": 10,
		"filter": []any{
			map[string]any{
				"f": map[string]any{
					"media_set_id": map[string]any{
						"o": "e",
						"v": mediaSetID,
					},
				},
			},
		},
	})
	items := c.DoJSON(
		t,
		http.MethodGet,
		itemsPath+"?params="+url.QueryEscape(params),
		nil,
		http.StatusOK,
	)
	rows, ok := items["rows"].([]any)
	if !ok || len(rows) != 1 {
		t.Fatalf("expected one media set item row, got %#v", items["rows"])
	}
	item, ok := rows[0].(map[string]any)
	if !ok || item["media_asset_id"] != assetID {
		t.Fatalf("expected media set item for asset %q, got %#v", assetID, rows[0])
	}

	itemPath := fmt.Sprintf("%s/%d/%s", itemsPath, mediaSetID, assetID)
	c.DoJSON(t, http.MethodPatch, itemPath, map[string]any{
		"sort_order": 200,
	}, http.StatusOK)
	c.DoJSON(t, http.MethodDelete, assetPath, nil, http.StatusBadRequest)
	c.DoJSON(t, http.MethodDelete, itemPath, nil, http.StatusOK)
	c.DoJSON(t, http.MethodDelete, mediaSetPath, nil, http.StatusOK)
	c.DoJSON(t, http.MethodDelete, assetPath, nil, http.StatusOK)
}
