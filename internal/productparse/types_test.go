package productparse

import (
	"testing"

	"github.com/dronm/steklomarket/internal/models"
)

func TestStatusFromIssues(t *testing.T) {
	tests := []struct {
		name   string
		issues []Issue
		want   Status
	}{
		{name: "success", want: StatusSuccess},
		{
			name: "warning",
			issues: []Issue{{
				Severity: IssueSeverityWarning,
			}},
			want: StatusWarning,
		},
		{
			name: "error",
			issues: []Issue{
				{Severity: IssueSeverityWarning},
				{Severity: IssueSeverityError},
			},
			want: StatusError,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := StatusFromIssues(test.issues); got != test.want {
				t.Fatalf("StatusFromIssues() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestStoreInputEffectiveStatus(t *testing.T) {
	skipped := StatusSkipped
	input := StoreInput{
		Status: &skipped,
		Issues: []Issue{{Severity: IssueSeverityError}},
	}

	if got := input.EffectiveStatus(); got != StatusSkipped {
		t.Fatalf("EffectiveStatus() = %q, want %q", got, StatusSkipped)
	}
}

func TestStoreInputValidate(t *testing.T) {
	valid := StoreInput{
		ProductSource:     models.ProductSourceAgcCatalogue,
		ProductSourceCode: "4179517",
		Issues: []Issue{{
			Key:      "unknown_glass_color:XX",
			Code:     "unknown_glass_color",
			Severity: IssueSeverityWarning,
			Message:  "Код цвета стекла «XX» отсутствует в справочнике.",
		}},
	}

	if err := valid.Validate(); err != nil {
		t.Fatalf("Validate() error: %v", err)
	}

	invalid := valid
	invalid.Issues = append([]Issue(nil), valid.Issues...)
	invalid.Issues[0].Message = ""
	if err := invalid.Validate(); err == nil {
		t.Fatal("Validate() error = nil, want error")
	}

	invalidStatus := Status("invalid")
	invalid = valid
	invalid.Status = &invalidStatus
	if err := invalid.Validate(); err == nil {
		t.Fatal("Validate() invalid status error = nil, want error")
	}

	skipped := StatusSkipped
	invalid = valid
	invalid.Status = &skipped
	if err := invalid.Validate(); err == nil {
		t.Fatal("Validate() skipped result with issues error = nil, want error")
	}

	invalid = StoreInput{
		ProductSource:     models.ProductSourceAgcCatalogue,
		ProductSourceCode: "4179517",
		Status:            &skipped,
		CandidateSnapshot: map[string]any{"article_num": "4179517"},
	}
	if err := invalid.Validate(); err == nil {
		t.Fatal("Validate() skipped result with candidate error = nil, want error")
	}
}

func TestHasBlockingIssues(t *testing.T) {
	if HasBlockingIssues([]Issue{{Blocking: false}}) {
		t.Fatal("HasBlockingIssues() = true, want false")
	}
	if !HasBlockingIssues([]Issue{{Blocking: true}}) {
		t.Fatal("HasBlockingIssues() = false, want true")
	}
}
