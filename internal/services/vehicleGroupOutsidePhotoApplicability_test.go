package services

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/dronm/ds/v4"
	"github.com/dronm/steklomarket/internal/models"
)

func outsideApplicabilityTestContext(mask int) *models.VehicleGroupPhotoOptionContext {
	firstID := 7
	result := &models.VehicleGroupPhotoOptionContext{ProductCount: 2, FirstProductID: &firstID, Signature: "current-options"}
	if mask&1 != 0 {
		result.Options = append(result.Options, models.VehicleGroupPhotoOption{Code: "silkscreen_windows", ProductIDs: []int{firstID}})
	}
	if mask&2 != 0 {
		result.SummaryOptions = append(result.SummaryOptions, models.VehicleGroupPhotoSummaryOption{Code: "rain_light_sensor", Value: "+ ДС"})
	}
	if mask&4 != 0 {
		result.SummaryOptions = append(result.SummaryOptions, models.VehicleGroupPhotoSummaryOption{Code: "camera_count", Value: "?"})
	}
	return result
}

func TestOutsidePhotoApplicabilityPreservesFirstProductFeatureScope(t *testing.T) {
	for mask := 0; mask < 8; mask++ {
		if got := outsidePhotoApplicable(outsideApplicabilityTestContext(mask)); got != (mask != 0) {
			t.Fatalf("feature combination %03b applicability=%v", mask, got)
		}
	}
	firstID := 7
	for _, optionContext := range []*models.VehicleGroupPhotoOptionContext{
		nil,
		{FirstProductID: &firstID, Options: []models.VehicleGroupPhotoOption{{Code: "silkscreen_windows", ProductIDs: []int{9}, AllProducts: true}}},
		{Options: []models.VehicleGroupPhotoOption{{Code: "silkscreen_windows", ProductIDs: []int{7}}}},
		{FirstProductID: &firstID, Options: []models.VehicleGroupPhotoOption{{Code: "silkscreen_windows", AllProducts: true}}},
		{SummaryOptions: []models.VehicleGroupPhotoSummaryOption{{Code: "rain_light_sensor", Value: "ДС"}, {Code: "camera_heat", Value: "+"}, {Code: "camera_count", Value: "-"}}},
	} {
		if outsidePhotoApplicable(optionContext) {
			t.Fatalf("unavailable first-product feature made outside photo applicable: %+v", optionContext)
		}
	}
	if !outsidePhotoApplicable(&models.VehicleGroupPhotoOptionContext{SummaryOptions: []models.VehicleGroupPhotoSummaryOption{{Code: "camera_count", Value: "0"}}}) {
		t.Fatal("present camera with zero count lost existing summary semantics")
	}
}

func TestSiteCardsSkipOnlyInapplicableOutsidePhotosWithoutDeletingSources(t *testing.T) {
	for mask := 0; mask < 8; mask++ {
		t.Run(fmt.Sprintf("features_%03b", mask), func(t *testing.T) {
			optionContext := outsideApplicabilityTestContext(mask)
			tx := &outsidePhotoSnapshotTestTx{rows: &outsidePhotoSnapshotTestRows{}}
			service := &VehicleGroupPhotoService{Assets: &MediaAssetService{}}
			photos, err := service.loadSiteCardPhotos(context.Background(), tx, 42, "windshield", "", nil, optionContext)
			if err != nil {
				t.Fatal(err)
			}
			outside, included := photos.Common["options_external"]
			if included != (mask != 0) {
				t.Fatalf("snapshot included outside=%v for feature combination %03b", included, mask)
			}
			if included && (!outside.NeedsReview || outside.MediaAssetID != "saved-outside") {
				t.Fatalf("applicable legacy image was not reviewed normally: %+v", outside)
			}
			if _, included := photos.Common["options_inside"]; !included {
				t.Fatal("outside applicability changed another saved photo slot")
			}
			if tx.mutations != 0 || !tx.rows.closed {
				t.Fatalf("read-only filtering modified stored photos or leaked rows: mutations=%d closed=%v", tx.mutations, tx.rows.closed)
			}
			var outsideSection models.SiteCardSection
			for _, section := range buildSiteCardSections(1, nil, photos) {
				if section.Code == "options_external" {
					outsideSection = section
				}
			}
			if mask == 0 && (outsideSection.Status != "missing_source" || len(outsideSection.Images) != 0) {
				t.Fatalf("inapplicable outside image did not become the ordinary optional empty section: %+v", outsideSection)
			}
			if mask != 0 && (outsideSection.Status != "needs_review" || len(outsideSection.Images) != 1) {
				t.Fatalf("applicable legacy image lost its review state: %+v", outsideSection)
			}
			stamp := time.Now()
			card := models.SiteCard{
				Title: "Ready title", Offers: []models.SiteCardOffer{{IsActive: true}},
				Sections: []models.SiteCardSection{
					{Code: "glass_title", Status: "ready", Text: "Ready title"},
					{Code: "main", Status: "ready", Images: []models.SiteCardImage{{SourceScope: "vehicle", Slot: "main", GeneratedAt: &stamp, ImageURL: "/media/main.webp"}}},
					outsideSection,
				},
			}
			if blockers := siteCardPublicationBlockers(card); (len(blockers) != 0) != (mask != 0) {
				t.Fatalf("outside image unexpectedly changed publication blockers: %v", blockers)
			}
		})
	}
}

type outsidePhotoSnapshotTestTx struct {
	rows      *outsidePhotoSnapshotTestRows
	mutations int
}

func (tx *outsidePhotoSnapshotTestTx) Exec(context.Context, string, ...any) (ds.ExecResult, error) {
	tx.mutations++
	return nil, fmt.Errorf("unexpected photo mutation")
}

func (tx *outsidePhotoSnapshotTestTx) Query(_ context.Context, query string, _ ...any) (ds.Rows, error) {
	if !strings.Contains(query, "public.vehicle_group_common_photos") {
		return nil, fmt.Errorf("unexpected photo query")
	}
	return tx.rows, nil
}

func (tx *outsidePhotoSnapshotTestTx) QueryRow(context.Context, string, ...any) ds.Row {
	return outsidePhotoSnapshotTestMissingRow{}
}

func (tx *outsidePhotoSnapshotTestTx) Commit(context.Context) error   { return nil }
func (tx *outsidePhotoSnapshotTestTx) Rollback(context.Context) error { return nil }

type outsidePhotoSnapshotTestMissingRow struct{}

func (outsidePhotoSnapshotTestMissingRow) Scan(...any) error { return ds.ErrNoRows }

type outsidePhotoSnapshotTestRows struct {
	index  int
	closed bool
}

func (rows *outsidePhotoSnapshotTestRows) Close() error { rows.closed = true; return nil }
func (rows *outsidePhotoSnapshotTestRows) Err() error   { return nil }
func (rows *outsidePhotoSnapshotTestRows) Next() bool   { rows.index++; return rows.index <= 2 }
func (rows *outsidePhotoSnapshotTestRows) Scan(dest ...any) error {
	slot, asset := "options_external", "saved-outside"
	if rows.index == 2 {
		slot, asset = "options_inside", "saved-inside"
	}
	*dest[0].(*string) = "common"
	*dest[1].(*int), *dest[2].(*int) = 0, 0
	*dest[3].(*string), *dest[4].(*string), *dest[5].(*string) = slot, asset, "photos/"+asset+".webp"
	*dest[6].(**time.Time) = nil
	*dest[7].(*[]byte) = []byte(`{"labels":["Legacy caption"],"option_dependency":{"mode":"all","signature":"current-options"}}`)
	return nil
}
