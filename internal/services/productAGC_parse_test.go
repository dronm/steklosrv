package services

import (
	"errors"
	"testing"

	"github.com/dronm/steklomarket/internal/eurocode"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/steklomarket/internal/productparse"
	"github.com/dronm/steklomarket/internal/productresolver"
	"github.com/dronm/steklomarket/internal/productsource"
)

func TestParseFailureIssue(t *testing.T) {
	tests := []struct {
		name      string
		err       error
		wantKey   string
		wantField string
	}{
		{
			name:      "invalid source data",
			err:       productsource.ErrBrandRequired,
			wantKey:   "source_product_invalid",
			wantField: "source_data",
		},
		{
			name:      "invalid eurocode",
			err:       eurocode.ErrInvalidGeneration,
			wantKey:   "invalid_eurocode",
			wantField: "eurocode",
		},
		{
			name:      "brand not found",
			err:       productresolver.ErrProductBrandNotFound,
			wantKey:   "product_brand_not_found",
			wantField: "product_brand_id",
		},
		{
			name:      "supplier not found",
			err:       productresolver.ErrSupplierNotFound,
			wantKey:   "supplier_not_found",
			wantField: "supplier_id",
		},
		{
			name:      "kind not found",
			err:       productresolver.ErrProductKindNotFound,
			wantKey:   "product_kind_not_found",
			wantField: "product_kind_id",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			wrapped := errors.Join(errors.New("wrapper"), test.err)
			issue := parseFailureIssue(wrapped)

			if issue.Key != test.wantKey {
				t.Fatalf("Key = %q, want %q", issue.Key, test.wantKey)
			}
			if issue.Field != test.wantField {
				t.Fatalf("Field = %q, want %q", issue.Field, test.wantField)
			}
			if !issue.Blocking {
				t.Fatal("Blocking = false, want true")
			}
			if issue.Message == "" {
				t.Fatal("Message is empty")
			}
		})
	}
}

func TestSkippedParseStoreInput(t *testing.T) {
	productID := 17
	source := productsource.Product{
		Source:     models.ProductSourceAgcCatalogue,
		SourceCode: "4179517",
		ArticleNum: "4179517",
		Eurocode:   "8428XGA",
	}

	input := skippedParseStoreInput(source, &productID)
	if input.Status == nil || *input.Status != productparse.StatusSkipped {
		t.Fatalf("Status = %v, want %q", input.Status, productparse.StatusSkipped)
	}
	if len(input.Issues) != 0 {
		t.Fatalf("Issues count = %d, want 0", len(input.Issues))
	}
	if input.CandidateSnapshot != nil {
		t.Fatalf("CandidateSnapshot = %#v, want nil", input.CandidateSnapshot)
	}
	if input.ProductID == nil || *input.ProductID != productID {
		t.Fatalf("ProductID = %v, want %d", input.ProductID, productID)
	}
}

func TestUnsupportedGlassTypeIsEurocodeFormatError(t *testing.T) {
	if !isEurocodeFormatError(eurocode.ErrUnsupportedGlassType) {
		t.Fatal("ErrUnsupportedGlassType must be reported as a manual Eurocode format error")
	}
}
