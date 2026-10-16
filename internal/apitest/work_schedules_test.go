//go:build integration

package apitest

import (
	"fmt"
	"net/http"
	"testing"
)

func workScheduleTestBody() map[string]any {
	return map[string]any{
		"name": "Integration office", "days": "ежедневно", "start_time": "08:00", "end_time": "20:00",
		"time_zone": "GMT+5", "city": "г. Тюмень", "address": "Тестовый адрес", "phone_number": "",
		"contact": "", "sort_order": 1000, "is_active": true,
	}
}

func TestWorkScheduleCRUD(t *testing.T) {
	c := NewClient(t)
	c.Login(t)
	RunGeneratedKeyCRUD(t, c, GeneratedKeyCRUDCase{
		Name: "work schedule", BasePath: "/api/work-schedules", CreateBody: workScheduleTestBody(), KeyFromBody: IDKey,
		UpdateBody: map[string]any{"id": 999999, "created_at": "2001-01-01T00:00:00Z", "updated_at": "2001-01-01T00:00:00Z", "name": "Updated office", "start_time": "22:00", "end_time": "06:00", "contact": "", "phone_number": "", "sort_order": 1010, "is_active": false},
		CheckCreated: func(t *testing.T, detail map[string]any) {
			t.Helper()
			if detail["start_time"] != "08:00" || detail["end_time"] != "20:00" || detail["contact"] != "" || detail["time_zone"] != "GMT+5" {
				t.Fatalf("created local hours/contact mismatch: %+v", detail)
			}
			// Distinct locations may use the same caption, as in the workbook.
			other := c.DoJSON(t, http.MethodPost, "/api/work-schedules", workScheduleTestBody(), http.StatusCreated)
			otherID := IntFromJSON(t, other, "id")
			t.Cleanup(func() { c.DeleteIgnore(t, fmt.Sprintf("/api/work-schedules/%d", otherID)) })
		},
		CheckUpdated: func(t *testing.T, detail map[string]any) {
			t.Helper()
			if detail["name"] != "Updated office" || detail["start_time"] != "22:00" || detail["end_time"] != "06:00" || detail["is_active"] != false || detail["city"] != "г. Тюмень" {
				t.Fatalf("partial update must preserve omitted city and accept overnight hours: %+v", detail)
			}
			if IntFromJSON(t, detail, "id") == 999999 || detail["created_at"] == "2001-01-01T00:00:00Z" || detail["updated_at"] == "2001-01-01T00:00:00Z" {
				t.Fatalf("client fields overwrote server ID/timestamps: %+v", detail)
			}
		},
	})
}

func TestWorkScheduleRejectsInvalidHoursWithoutChangingSavedRow(t *testing.T) {
	c := NewClient(t)
	c.Login(t)
	created := c.DoJSON(t, http.MethodPost, "/api/work-schedules", workScheduleTestBody(), http.StatusCreated)
	id := IntFromJSON(t, created, "id")
	path := fmt.Sprintf("/api/work-schedules/%d", id)
	t.Cleanup(func() { c.DeleteIgnore(t, path) })
	for _, update := range []map[string]any{
		{"name": " "}, {"days": ""}, {"start_time": "9:00"}, {"end_time": "24:00"}, {"time_zone": ""}, {"sort_order": -1},
	} {
		c.DoJSON(t, http.MethodPatch, path, update, http.StatusBadRequest)
	}
	detail := c.DoJSON(t, http.MethodGet, path, nil, http.StatusOK)
	if detail["name"] != "Integration office" || detail["start_time"] != "08:00" || detail["end_time"] != "20:00" {
		t.Fatalf("invalid edits changed saved work schedule: %+v", detail)
	}
}
