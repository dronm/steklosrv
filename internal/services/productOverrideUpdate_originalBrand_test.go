package services

import (
	"context"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dronm/ds/v4"
	"github.com/dronm/modelbind"
	"github.com/dronm/steklomarket/internal/models"
)

func TestProductOriginalBrandManualUpdate(t *testing.T) {
	const productID = 47
	tests := []struct {
		name       string
		body       string
		wantColumn string
		wantText   *string
	}{
		{name: "sets free text directly", body: `{"original_brand":"BMW / Toyota"}`, wantColumn: "original_brand", wantText: originalBrandUpdateString("BMW / Toyota")},
		{name: "clears to SQL null", body: `{"original_brand":null}`, wantColumn: "original_brand"},
		{name: "saves empty text", body: `{"original_brand":""}`, wantColumn: "original_brand", wantText: originalBrandUpdateString("")},
		{name: "omitted original brand leaves it unchanged", body: `{"processing_comment":"Checked"}`, wantColumn: "processing_comment", wantText: originalBrandUpdateString("Checked")},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			input := decodeOriginalBrandUpdate(t, test.body)
			if !input.IsPresent("original_brand") {
				// Presence, rather than the value held by the model, determines what is written.
				input.Model.OriginalBrand = originalBrandUpdateString("Existing manual brand")
			}
			conn := &originalBrandUpdateConn{t: t, productID: productID}
			affected, err := applyProductUpdateWithOverrides(context.Background(), conn, productID, input, nil)
			if err != nil || affected != 1 {
				t.Fatalf("update product: affected = %d, error = %v", affected, err)
			}
			if conn.locks != 1 || len(conn.updates) != 1 {
				t.Fatalf("ordinary manual edit must only lock and update the product: locks = %d, updates = %d", conn.locks, len(conn.updates))
			}
			update := conn.updates[0]
			if !strings.Contains(update.query, test.wantColumn+" = $2") || !strings.Contains(update.query, "updated_at = now()") {
				t.Fatalf("update must include the supplied manual field and update timestamp: %s", update.query)
			}
			if test.wantColumn != "original_brand" && strings.Contains(update.query, "original_brand") {
				t.Fatalf("omitted original_brand must not be updated: %s", update.query)
			}
			if len(update.args) != 2 || update.args[0] != productID {
				t.Fatalf("update arguments = %#v, want product ID and supplied text", update.args)
			}
			gotText, ok := update.args[1].(*string)
			if !ok {
				t.Fatalf("manual text must retain SQL nullable pointer value: %#v", update.args[1])
			}
			if test.wantText == nil && gotText != nil || test.wantText != nil && (gotText == nil || *gotText != *test.wantText) {
				t.Fatalf("manual value = %#v, want %#v", gotText, test.wantText)
			}
		})
	}
}

func decodeOriginalBrandUpdate(t *testing.T, body string) modelbind.ModelInput[*models.Product] {
	t.Helper()
	request := httptest.NewRequest("PATCH", "/products/47", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	input, err := modelbind.DecodeRequestInput[*models.Product](request)
	if err != nil {
		t.Fatalf("decode update fixture: %v", err)
	}
	return input
}

func originalBrandUpdateString(value string) *string {
	return &value
}

type originalBrandUpdateCall struct {
	query string
	args  []any
}

type originalBrandUpdateConn struct {
	ds.Conn
	t         *testing.T
	productID int
	locks     int
	updates   []originalBrandUpdateCall
}

func (c *originalBrandUpdateConn) QueryRow(_ context.Context, query string, args ...any) ds.Row {
	if strings.Contains(query, "SELECT id FROM public.products") && strings.Contains(query, "FOR UPDATE") && len(args) == 1 && args[0] == c.productID {
		c.locks++
		return originalBrandUpdateRow{id: c.productID}
	}
	c.t.Errorf("manual original brand must not load parser candidates or override data: %s", query)
	return originalBrandUpdateRow{err: fmt.Errorf("unexpected query: %s", query)}
}

func (c *originalBrandUpdateConn) Query(_ context.Context, query string, _ ...any) (ds.Rows, error) {
	c.t.Errorf("manual original brand must not load parser candidates or override data: %s", query)
	return nil, fmt.Errorf("unexpected query: %s", query)
}

func (c *originalBrandUpdateConn) Exec(_ context.Context, query string, args ...any) (ds.ExecResult, error) {
	if !strings.HasPrefix(query, "UPDATE public.products SET ") {
		c.t.Errorf("manual original brand must not write parser overrides: %s", query)
		return nil, fmt.Errorf("unexpected write: %s", query)
	}
	c.updates = append(c.updates, originalBrandUpdateCall{query: query, args: args})
	return originalBrandUpdateResult{}, nil
}

type originalBrandUpdateRow struct {
	id  int
	err error
}

func (r originalBrandUpdateRow) Scan(dest ...any) error {
	if r.err != nil {
		return r.err
	}
	if len(dest) != 1 {
		return fmt.Errorf("expected one product lock destination")
	}
	id, ok := dest[0].(*int)
	if !ok {
		return fmt.Errorf("product lock destination must be *int")
	}
	*id = r.id
	return nil
}

type originalBrandUpdateResult struct{}

func (originalBrandUpdateResult) RowsAffected() int64 { return 1 }
