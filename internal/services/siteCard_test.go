package services

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestSiteCardSlugUsesGeneratedRussianTitle(t *testing.T) {
	value, err := siteCardSlugBase("Лобовое стекло Тойота Камри (2017-24) XV70")
	if err != nil {
		t.Fatal(err)
	}
	if value != "lobovoe-steklo-toiota-kamri-2017-24-xv70" {
		t.Fatalf("unexpected transliteration: %q", value)
	}
	for _, title := range []string{"", "  ", "... ()"} {
		if _, err := siteCardSlugBase(title); err == nil {
			t.Fatalf("unusable title accepted: %q", title)
		}
	}
	long, err := siteCardSlugBase(strings.Repeat("Заднее стекло ", 100))
	if err != nil || len(long) > siteCardSlugBaseLimit || strings.HasSuffix(long, "-") {
		t.Fatalf("long title produces invalid slug: %q, %v", long, err)
	}
}

func TestSiteCardSaveRetriesOnlyTransactionAndIdentityConflicts(t *testing.T) {
	for _, test := range []struct {
		code       string
		constraint string
		retry      bool
	}{
		{"40001", "", true}, {"40P01", "", true},
		{"23505", "site_cards_photo_variant_id_key", true},
		{"23505", "site_cards_slug_key", false}, {"23503", "site_cards_variant_scope_fk", false},
	} {
		err := fmt.Errorf("wrapped transaction failure: %w", &pgconn.PgError{Code: test.code, ConstraintName: test.constraint})
		if actual := retryableSiteCardSave(err); actual != test.retry {
			t.Fatalf("retry (%s,%s) = %v", test.code, test.constraint, actual)
		}
	}
	if retryableSiteCardSave(fmt.Errorf("unrelated failure")) || retryableSiteCardSave(nil) {
		t.Fatal("non-PostgreSQL error retried")
	}
}

func TestSiteCardSlugCollisionCandidatesRetainPermanentID(t *testing.T) {
	for attempt, expected := range []string{"toyota-camry", "toyota-camry-42", "toyota-camry-42-2", "toyota-camry-42-3"} {
		if actual := siteCardSlugCandidate("toyota-camry", 42, attempt); actual != expected {
			t.Fatalf("candidate %d: %q, want %q", attempt, actual, expected)
		}
	}
	if candidate := siteCardSlugCandidate(strings.Repeat("a", siteCardSlugBaseLimit), 2147483647, 99); len(candidate) > 240 {
		t.Fatalf("collision suffix exceeds database limit: %d", len(candidate))
	}
}

func TestSiteCardSnapshotHashExcludesOnlyEnvelopeGenerationTime(t *testing.T) {
	stamp := time.Date(2026, time.October, 15, 1, 0, 0, 0, time.UTC)
	imageStamp := stamp.Add(-time.Hour)
	snapshot := models.SiteCardPreview{ContractVersion: 1, MarketplaceCode: "site", GeneratedAt: stamp,
		Cards: []models.SiteCard{{Title: "Лобовое стекло", Sections: []models.SiteCardSection{{
			Images: []models.SiteCardImage{{MediaAssetID: "asset", GeneratedAt: &imageStamp}},
		}}}}, Diagnostics: []models.SiteCardDiagnostic{{Code: "draft"}}}
	before, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	hash, err := siteCardSnapshotHash(snapshot)
	if err != nil || len(hash) != 64 {
		t.Fatalf("invalid hash: %q, %v", hash, err)
	}
	after, _ := json.Marshal(snapshot)
	if string(before) != string(after) {
		t.Fatal("hashing modified the snapshot")
	}
	snapshot.GeneratedAt = stamp.Add(time.Hour)
	same, _ := siteCardSnapshotHash(snapshot)
	if same != hash {
		t.Fatal("volatile preview generation time changed content hash")
	}
	later := imageStamp.Add(time.Second)
	snapshot.Cards[0].Sections[0].Images[0].GeneratedAt = &later
	changed, _ := siteCardSnapshotHash(snapshot)
	if changed == hash {
		t.Fatal("real photo generation time was ignored")
	}
	snapshot.Cards[0].Sections[0].Images[0].GeneratedAt = &imageStamp
	snapshot.Diagnostics[0].Code = "needs_review"
	changed, _ = siteCardSnapshotHash(snapshot)
	if changed == hash {
		t.Fatal("common diagnostic changes were ignored")
	}
}

func TestSiteCardAssetReferencesAreUniqueAndSortedAcrossSections(t *testing.T) {
	cards := []models.SiteCard{{Sections: []models.SiteCardSection{
		{Images: []models.SiteCardImage{{MediaAssetID: "z"}, {MediaAssetID: "a"}}},
		{Images: []models.SiteCardImage{{MediaAssetID: "z"}}},
	}}, {Sections: []models.SiteCardSection{{Images: []models.SiteCardImage{{MediaAssetID: "m"}, {MediaAssetID: "a"}}}}}}
	if actual := siteCardAssetIDs(cards); !reflect.DeepEqual(actual, []string{"a", "m", "z"}) {
		t.Fatalf("asset lock order/references: %v", actual)
	}
	if actual := siteCardAssetIDs(nil); actual == nil || len(actual) != 0 {
		t.Fatalf("empty reference list: %#v", actual)
	}
}

func TestSiteCardPaginationValidation(t *testing.T) {
	for _, test := range []struct {
		limit  int
		offset int
		want   int
		valid  bool
	}{
		{0, 0, 50, true}, {1, 0, 1, true}, {100, 42, 100, true},
		{-1, 0, 0, false}, {101, 0, 0, false}, {50, -1, 0, false},
	} {
		value, err := normalizeSiteCardPage(test.limit, test.offset)
		if (err == nil) != test.valid || value != test.want {
			t.Fatalf("pagination (%d,%d) = %d, %v", test.limit, test.offset, value, err)
		}
	}
}
