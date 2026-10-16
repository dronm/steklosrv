package productstore

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/dronm/ds/v4"
	"github.com/dronm/steklomarket/internal/productresolver"
)

func TestParserProductWritesPreserveManualOriginalBrand(t *testing.T) {
	for _, operation := range []string{"parser upsert", "Eurocode recalculation"} {
		t.Run(operation, func(t *testing.T) {
			conn := &originalBrandStoreConn{t: t}
			candidate := productresolver.Candidate{}
			if operation == "parser upsert" {
				id, err := Upsert(context.Background(), conn, candidate)
				if err != nil || id != 47 {
					t.Fatalf("parser upsert: id = %d, error = %v", id, err)
				}
			} else if err := UpdateEurocodeDerivedFields(context.Background(), conn, 47, candidate); err != nil {
				t.Fatalf("Eurocode recalculation: %v", err)
			}
			if conn.productWrites != 1 {
				t.Fatalf("expected one canonical product write, got %d", conn.productWrites)
			}
		})
	}
}

type originalBrandStoreConn struct {
	ds.Conn
	t             *testing.T
	productWrites int
}

func (c *originalBrandStoreConn) QueryRow(_ context.Context, query string, _ ...any) ds.Row {
	if !strings.Contains(query, "INSERT INTO public.products") || !strings.Contains(query, "ON CONFLICT") {
		c.t.Errorf("unexpected productstore query: %s", query)
		return originalBrandStoreRow{err: fmt.Errorf("unexpected query")}
	}
	c.assertProductWritePreservesManualBrand(query)
	return originalBrandStoreRow{}
}

func (c *originalBrandStoreConn) Exec(_ context.Context, query string, _ ...any) (ds.ExecResult, error) {
	if strings.Contains(query, "UPDATE public.products") {
		c.assertProductWritePreservesManualBrand(query)
	} else if !strings.Contains(query, "DELETE FROM public.product_feature_parameter_values") {
		c.t.Errorf("unexpected productstore write: %s", query)
		return nil, fmt.Errorf("unexpected write")
	}
	return originalBrandStoreResult{}, nil
}

func (c *originalBrandStoreConn) assertProductWritePreservesManualBrand(query string) {
	c.t.Helper()
	c.productWrites++
	if strings.Contains(query, "original_brand") {
		c.t.Fatalf("parser product writes must leave the manually maintained original_brand column unchanged: %s", query)
	}
}

type originalBrandStoreRow struct{ err error }

func (r originalBrandStoreRow) Scan(dest ...any) error {
	if r.err != nil {
		return r.err
	}
	if len(dest) != 1 {
		return fmt.Errorf("expected one product ID destination")
	}
	id, ok := dest[0].(*int)
	if !ok {
		return fmt.Errorf("product ID destination must be *int")
	}
	*id = 47
	return nil
}

type originalBrandStoreResult struct{}

func (originalBrandStoreResult) RowsAffected() int64 { return 1 }
