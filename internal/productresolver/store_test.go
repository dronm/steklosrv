package productresolver

import (
	"testing"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/steklomarket/internal/productsource"
)

func TestResultStoreInput(t *testing.T) {
	productID := 17
	source := productsource.Product{
		Source:     models.ProductSourceAgcCatalogue,
		SourceCode: "4179517",
	}
	result := Result{
		Product: Candidate{ArticleNum: "4179517"},
		Issues: []Issue{{
			Key:      "unknown_glass_color:XX",
			Code:     IssueCodeUnknownGlassColor,
			Severity: IssueSeverityWarning,
			Message:  "Код цвета стекла «XX» отсутствует в справочнике.",
		}},
	}

	input := result.StoreInput(source, &productID, " resolver-v1 ")
	if input.ProductSource != source.Source || input.ProductSourceCode != source.SourceCode {
		t.Fatalf("source identity = (%q, %q)", input.ProductSource, input.ProductSourceCode)
	}
	if input.ParserVersion == nil || *input.ParserVersion != "resolver-v1" {
		t.Fatalf("ParserVersion = %v", input.ParserVersion)
	}
	if input.ProductID == nil || *input.ProductID != productID {
		t.Fatalf("ProductID = %v", input.ProductID)
	}
	if len(input.Issues) != 1 || input.Issues[0].Code != IssueCodeUnknownGlassColor {
		t.Fatalf("Issues = %#v", input.Issues)
	}
}
