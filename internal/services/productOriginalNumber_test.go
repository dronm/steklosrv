package services

import "testing"

func TestNormalizeOriginalArticleNumber(t *testing.T) {
	got, err := normalizeOriginalArticleNumber(" 51 11-7.165 445 ")
	if err != nil {
		t.Fatalf("normalizeOriginalArticleNumber() error = %v", err)
	}
	if got != "51117165445" {
		t.Fatalf("normalizeOriginalArticleNumber() = %q, want %q", got, "51117165445")
	}

	got, err = normalizeOriginalArticleNumber(" ab-c 123 ")
	if err != nil {
		t.Fatalf("normalizeOriginalArticleNumber() error = %v", err)
	}
	if got != "ABC123" {
		t.Fatalf("normalizeOriginalArticleNumber() = %q, want %q", got, "ABC123")
	}
}
