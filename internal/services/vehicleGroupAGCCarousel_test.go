package services

import (
	"reflect"
	"testing"

	"github.com/dronm/steklomarket/internal/models"
)

func TestAGCCarouselMeaningsConditionalSequence(t *testing.T) {
	got := agcCarouselMeanings(map[string]bool{"camera_heat": true, "wiper_heat": true, "full_heat_wire": true}, false, 10)
	want := []string{"F", "R", "O", "OK", "OSH", "PO1", "PO2", "", "", ""}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("meanings = %q, want %q", got, want)
	}

	got = agcCarouselMeanings(map[string]bool{"gps_antenna": true, "full_heat_film": true}, true, 12)
	want = []string{"F", "R", "O", "A", "PO1", "PO2", "M1", "M2", "M3", ""}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("capped meanings = %q, want %q", got, want)
	}

	got = agcCarouselMeanings(nil, false, 2)
	want = []string{"F", "R"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("short meanings = %q, want %q", got, want)
	}
}

func TestOrderAGCCarouselSourcesPreservesManualLabelsAndSparseBoxPositions(t *testing.T) {
	images := []models.ProductAgcItemImage{{Src: "front"}, {Src: "new"}, {Src: "inner"}}
	old := []agcCarouselStored{
		{SourceURL: "front", SourceIndex: 1, Position: 10, Meaning: "F", MeaningSource: "automatic"},
		{SourceURL: "inner", SourceIndex: 2, Position: 4, Meaning: "A", MeaningSource: "manual"},
		{SourceURL: "missing", SourceIndex: 3, Position: 1, Meaning: "O", MeaningSource: "manual"},
	}
	got := orderAGCCarouselSources(images, old, []string{"F", "R", "O"})
	if len(got) != 3 {
		t.Fatalf("items = %d, want 3", len(got))
	}
	if got[0].SourceURL != "new" || got[0].Position != 1 || got[0].Meaning != "R" {
		t.Fatalf("new photo = %+v", got[0])
	}
	if got[1].SourceURL != "inner" || got[1].Position != 4 || got[1].Meaning != "A" || got[1].MeaningSource != "manual" {
		t.Fatalf("manual photo = %+v", got[1])
	}
	if got[2].SourceURL != "front" || got[2].Position != 10 || got[2].Meaning != "F" {
		t.Fatalf("dragged photo = %+v", got[2])
	}
}

func TestOrderAGCCarouselSourcesKeepsManualBlankAndAvoidsCodeCollision(t *testing.T) {
	images := []models.ProductAgcItemImage{{Src: "a"}, {Src: "b"}, {Src: "c"}}
	old := []agcCarouselStored{
		{SourceURL: "a", SourceIndex: 1, Position: 1, Meaning: "", MeaningSource: "manual"},
		{SourceURL: "b", SourceIndex: 2, Position: 2, Meaning: "O", MeaningSource: "manual"},
	}
	got := orderAGCCarouselSources(images, old, []string{"F", "R", "O"})
	if got[0].Meaning != "" || got[0].MeaningSource != "manual" || got[1].Meaning != "O" || got[2].Meaning != "" {
		t.Fatalf("preserved manual edits/collisions = %+v", got)
	}
}

func TestSameAGCCarouselImagesDetectsChangedSource(t *testing.T) {
	original := []models.ProductAgcItemImage{
		{Src: "first", FileName: "/agc/first.jpg"},
		{Src: "second", FileName: "/agc/second.jpg"},
	}
	if !sameAGCCarouselImages(original, append([]models.ProductAgcItemImage(nil), original...)) {
		t.Fatal("identical source images should match")
	}
	updated := append([]models.ProductAgcItemImage(nil), original...)
	updated[1].FileName = "/agc/new-second.jpg"
	if sameAGCCarouselImages(original, updated) {
		t.Fatal("changed local file must invalidate staged import")
	}
	if sameAGCCarouselImages(original, original[:1]) {
		t.Fatal("removed photo must invalidate staged import")
	}
}
