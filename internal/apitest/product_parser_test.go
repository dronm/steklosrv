//go:build integration

package apitest

import (
	"testing"
)

func TestProductParserCRUD(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	id := TestID("TestParser")

	RunCRUD(t, c, CRUDCase{
		Name:     "product parser",
		BasePath: "/api/product-parsers",
		Key:      id,
		CreateBody: map[string]any{
			"id": id,
			"schedule": map[string]any{
				"start_interval_sec": 3600,
				"start_fix_time":     "",
			},
			"active": false,
		},
		UpdateBody: map[string]any{
			"schedule": map[string]any{
				"start_interval_sec": 7200,
				"start_fix_time":     "",
			},
		},
		CheckCreated: func(t *testing.T, detail map[string]any) {
			t.Helper()

			if detail["id"] != id {
				t.Fatalf("expected id %q, got %v", id, detail["id"])
			}
		},
		CheckUpdated: func(t *testing.T, detail map[string]any) {
			t.Helper()

			schedule, ok := detail["schedule"].(map[string]any)
			if !ok {
				t.Fatalf("expected schedule object, got %T", detail["schedule"])
			}

			if schedule["start_interval_sec"] != float64(7200) {
				t.Fatalf("expected start_interval_sec=7200, got %v", schedule["start_interval_sec"])
			}
		},
	})
}
