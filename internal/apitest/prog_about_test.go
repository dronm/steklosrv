//go:build integration

package apitest

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

const progAboutInfoPath = "/api/prog-about/info"

func TestProgAboutInfoRequiresAuthentication(t *testing.T) {
	c := NewClient(t)

	status, body := c.Status(
		t,
		http.MethodGet,
		progAboutInfoPath,
		nil,
	)

	if status != http.StatusUnauthorized && status != http.StatusForbidden {
		t.Fatalf(
			"GET %s without authentication: expected HTTP %d or %d, got %d\nbody: %s",
			progAboutInfoPath,
			http.StatusUnauthorized,
			http.StatusForbidden,
			status,
			body,
		)
	}
}

func TestProgAboutInfo(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	info := c.DoJSON(
		t,
		http.MethodGet,
		progAboutInfoPath,
		nil,
		http.StatusOK,
	)

	requireNonEmptyJSONText(t, info, "name")

	author := requireJSONObject(t, info, "author")
	requireNonEmptyJSONText(t, author, "name")
	requireNonEmptyJSONText(t, author, "email")

	db := requireJSONObject(t, info, "db")
	requireNonEmptyJSONText(t, db, "server_type")
	requireNonEmptyJSONText(t, db, "server_version")
	requireNonEmptyJSONText(t, db, "migration")

	updatedAtValue := requireNonEmptyJSONText(t, info, "updated_at")
	updatedAt, err := time.Parse(time.RFC3339Nano, updatedAtValue)
	if err != nil {
		t.Fatalf("expected updated_at to be an RFC3339 timestamp, got %q: %v", updatedAtValue, err)
	}
	if updatedAt.IsZero() {
		t.Fatal("expected updated_at to be non-zero")
	}

	backend := requireJSONObject(t, info, "backend")
	requireNonEmptyJSONText(t, backend, "version")
	requireNonEmptyJSONText(t, backend, "build_date")
	requireNonEmptyJSONText(t, backend, "commit")
	requireJSONString(t, backend, "ip")
}

func requireJSONObject(t *testing.T, data map[string]any, key string) map[string]any {
	t.Helper()

	value, ok := data[key]
	if !ok {
		t.Fatalf("expected key %q in JSON object", key)
	}

	object, ok := value.(map[string]any)
	if !ok {
		t.Fatalf("expected %q to be an object, got %T", key, value)
	}

	return object
}

func requireJSONString(t *testing.T, data map[string]any, key string) string {
	t.Helper()

	value, ok := data[key]
	if !ok {
		t.Fatalf("expected key %q in JSON object", key)
	}

	text, ok := value.(string)
	if !ok {
		t.Fatalf("expected %q to be a string, got %T", key, value)
	}

	return text
}

func requireNonEmptyJSONText(t *testing.T, data map[string]any, key string) string {
	t.Helper()

	text := requireJSONString(t, data, key)
	if strings.TrimSpace(text) == "" {
		t.Fatalf("expected %q to be non-empty", key)
	}

	return text
}
