//go:build integration

package apitest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"testing"
)

func TestMainMenuCRUDAndRouteAutocomplete(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	status, body := c.Status(
		t,
		http.MethodGet,
		"/api/main-menus/routes/autocomplete?q="+url.QueryEscape("Все формы")+"&limit=10",
		nil,
	)
	if status != http.StatusOK {
		t.Fatalf("route autocomplete: expected HTTP 200, got %d: %s", status, body)
	}

	var options []map[string]any
	if err := json.Unmarshal([]byte(body), &options); err != nil {
		t.Fatalf("decode route autocomplete response: %v: %s", err, body)
	}

	var routeID int
	for _, option := range options {
		if option["name"] == "applicationRoutes" {
			routeID = IntFromJSON(t, option, "id")
			break
		}
	}
	if routeID <= 0 {
		t.Fatalf("applicationRoutes was not returned by autocomplete: %s", body)
	}

	created := c.DoJSON(t, http.MethodPost, "/api/main-menus", map[string]any{
		"role_id":    "admin",
		"caption":    "Integration test caption",
		"route_id":   routeID,
		"sort_order": 999,
		"is_active":  true,
	}, http.StatusCreated)
	id := IntFromJSON(t, created, "id")
	detailPath := fmt.Sprintf("/api/main-menus/%d", id)

	t.Cleanup(func() {
		c.DeleteIgnore(t, detailPath)
	})

	detail := c.DoJSON(t, http.MethodGet, detailPath, nil, http.StatusOK)
	if IntFromJSON(t, detail, "route_id") != routeID {
		t.Fatalf("expected route_id %d, got %v", routeID, detail["route_id"])
	}
	if detail["caption"] != "Integration test caption" {
		t.Fatalf("expected independent menu caption, got %v", detail["caption"])
	}

	c.DoJSON(t, http.MethodPatch, detailPath, map[string]any{
		"caption": "Updated integration test menu",
	}, http.StatusOK)

	c.DoJSON(t, http.MethodDelete, detailPath, nil, http.StatusOK)
	c.DoJSON(t, http.MethodGet, detailPath, nil, http.StatusNotFound)
}
