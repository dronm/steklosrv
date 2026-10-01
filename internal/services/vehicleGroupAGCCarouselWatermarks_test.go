package services

import (
	"context"
	"errors"
	"net/http"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/dronm/ds/v4"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func TestReimportPreservesOriginalCleanedChoiceAndIdentityOnlyForSameBytes(t *testing.T) {
	images := []models.ProductAgcItemImage{{Src: "front"}, {Src: "changed"}, {Src: "new"}}
	old := []agcCarouselStored{
		{ID: 20, SourceURL: "front", SourceIndex: 1, Position: 8, AssetID: "cleaned", OriginalAssetID: "original",
			CleanedAssetID: "cleaned", OriginalChecksum: "unchanged", WatermarkRevision: 4, Meaning: "F", MeaningSource: "manual"},
		{ID: 21, SourceURL: "changed", SourceIndex: 2, Position: 5, AssetID: "old-cleaned", OriginalAssetID: "old-original",
			CleanedAssetID: "old-cleaned", OriginalChecksum: "old-bytes", Meaning: "R", MeaningSource: "manual"},
	}
	staged := []*models.MediaAsset{
		{ID: "unused-copy", ChecksumSHA256: "unchanged"},
		{ID: "new-original", ChecksumSHA256: "new-bytes"},
		{ID: "new-photo", ChecksumSHA256: "new-photo-bytes"},
	}
	ordered := orderAGCCarouselSources(images, old, []string{"F", "R", "O"})
	for i := range ordered {
		ordered[i] = reconcileAGCCarouselAsset(ordered[i], staged[ordered[i].SourceIndex-1])
	}
	// Sparse slots survive, and a newly added photo fills the first empty box.
	if ordered[0].Position != 1 || ordered[0].ID != 0 || ordered[0].OriginalAssetID != "new-photo" {
		t.Fatalf("new photo: %+v", ordered[0])
	}
	changed := ordered[1]
	if changed.Position != 5 || changed.Meaning != "R" || changed.ID != 0 || changed.AssetID != "new-original" || changed.OriginalAssetID != "new-original" || changed.CleanedAssetID != "" {
		t.Fatalf("changed bytes must replace both image versions: %+v", changed)
	}
	if !reflect.DeepEqual(ordered[2], old[0]) {
		t.Fatalf("same source and bytes must retain all saved state: got %+v, want %+v", ordered[2], old[0])
	}
	restored := old[0]
	restored.AssetID = restored.OriginalAssetID
	got := reconcileAGCCarouselAsset(restored, staged[0])
	if !reflect.DeepEqual(got, restored) {
		t.Fatalf("restored original choice must also survive reimport: %+v", got)
	}
	newURL := orderAGCCarouselSources([]models.ProductAgcItemImage{{Src: "different-front"}}, old, []string{"F"})
	got = reconcileAGCCarouselAsset(newURL[0], staged[0])
	if got.ID != 0 || got.OriginalAssetID != "unused-copy" || got.CleanedAssetID != "" {
		t.Fatalf("same bytes from a different source must not inherit edits: %+v", got)
	}
}

func TestAGCCarouselImageRevisionDetectsConcurrentRestoreReapplyAndSourceReplacement(t *testing.T) {
	snapshot := agcCarouselImageState{ItemID: 1, CarouselID: 2, AssetID: "cleaned", OriginalAssetID: "original", CleanedAssetID: "cleaned", OriginalChecksum: "checksum", Revision: 3}
	if !sameAGCCarouselImageVersion(snapshot, snapshot) {
		t.Fatal("unchanged version must match")
	}
	for _, mutate := range []func(*agcCarouselImageState){
		func(s *agcCarouselImageState) { s.Revision += 2 }, // Restore and reapply: same IDs, newer revision.
		func(s *agcCarouselImageState) { s.OriginalAssetID = "replacement" },
		func(s *agcCarouselImageState) { s.OriginalChecksum = "changed" },
		func(s *agcCarouselImageState) { s.CleanedAssetID = "other-result" },
		func(s *agcCarouselImageState) { s.AssetID = "original" },
		func(s *agcCarouselImageState) { s.ItemID = 5 },
	} {
		current := snapshot
		mutate(&current)
		if sameAGCCarouselImageVersion(current, snapshot) {
			t.Fatalf("concurrent change was accepted: %+v", current)
		}
	}
}

func TestAGCCarouselDuplicateProcessingClaimIsSharedAndReleased(t *testing.T) {
	input := models.VehicleGroupAGCCarouselImageRequest{VehicleGroupID: 12, ItemID: 42}
	defer activeAGCWatermarkRequests.Delete(input)
	var claims atomic.Int32
	var wg sync.WaitGroup
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if claimAGCWatermarkRequest(input) {
				claims.Add(1)
			}
		}()
	}
	wg.Wait()
	if claims.Load() != 1 {
		t.Fatalf("duplicate paid processing calls claimed the same photo %d times", claims.Load())
	}
	activeAGCWatermarkRequests.Delete(input)
	if !claimAGCWatermarkRequest(input) {
		t.Fatal("completed or failed request must allow a later retry")
	}
}

type agcVersionTestRow struct {
	values []any
	err    error
}

func (r agcVersionTestRow) Scan(dest ...any) error {
	if r.err != nil {
		return r.err
	}
	for i, value := range r.values {
		reflect.ValueOf(dest[i]).Elem().Set(reflect.ValueOf(value))
	}
	return nil
}

type agcVersionTestTx struct {
	ds.Tx
	state     agcCarouselImageState
	groupID   int
	updates   int
	commits   int
	rollbacks int
}

func (tx *agcVersionTestTx) QueryRow(ctx context.Context, query string, args ...any) ds.Row {
	if strings.Contains(query, "FROM public.vehicle_groups") {
		if args[0] != tx.groupID {
			return agcVersionTestRow{err: ds.ErrNoRows}
		}
		return agcVersionTestRow{values: []any{tx.groupID}}
	}
	if args[0] != tx.state.ItemID || args[1] != tx.groupID {
		return agcVersionTestRow{err: ds.ErrNoRows}
	}
	s := tx.state
	return agcVersionTestRow{values: []any{s.ItemID, s.CarouselID, s.AssetID, s.OriginalAssetID, s.CleanedAssetID,
		s.OriginalChecksum, s.OriginalPath, s.OriginalName, s.Article, s.Revision}}
}

func (tx *agcVersionTestTx) Exec(ctx context.Context, query string, args ...any) (ds.ExecResult, error) {
	tx.updates++
	tx.state.AssetID, tx.state.CleanedAssetID = args[1].(string), args[2].(string)
	tx.state.Revision++
	return agcVersionTestResult{}, nil
}

func (tx *agcVersionTestTx) Commit(ctx context.Context) error {
	tx.commits++
	return nil
}

func (tx *agcVersionTestTx) Rollback(ctx context.Context) error {
	tx.rollbacks++
	return nil
}

type agcVersionTestResult struct{}

func (agcVersionTestResult) RowsAffected() int64 { return 1 }

type agcVersionTestConn struct {
	ds.Conn
	tx *agcVersionTestTx
}

func (c agcVersionTestConn) Begin(ctx context.Context) (ds.Tx, error) { return c.tx, nil }

type agcVersionTestPool struct {
	ds.PoolConn
	conn ds.Conn
}

func (p agcVersionTestPool) Conn() ds.Conn { return p.conn }

type agcVersionTestDB struct {
	ds.Provider
	tx *agcVersionTestTx
}

func (db agcVersionTestDB) GetPrimary(ctx context.Context) (ds.PoolConn, ds.ServerID, error) {
	return agcVersionTestPool{conn: agcVersionTestConn{tx: db.tx}}, "primary", nil
}

func (db agcVersionTestDB) Release(ds.PoolConn, ds.ServerID) {}

func TestAGCCarouselVersionLifecycleRetainsBothFilesWithoutReprocessing(t *testing.T) {
	tx := &agcVersionTestTx{groupID: 4, state: agcCarouselImageState{
		ItemID: 5, CarouselID: 6, AssetID: "original", OriginalAssetID: "original", OriginalChecksum: "checksum",
	}}
	s := &VehicleGroupAGCCarouselService{DB: agcVersionTestDB{tx: tx}}
	input := models.VehicleGroupAGCCarouselImageRequest{VehicleGroupID: 4, ItemID: 5}
	snapshot := tx.state
	previous, err := s.setAGCCarouselImageVersion(context.Background(), input, "result", &snapshot, "cleaned")
	if err != nil || previous != "" || tx.state.OriginalAssetID != "original" || tx.state.AssetID != "cleaned" || tx.state.CleanedAssetID != "cleaned" {
		t.Fatalf("first processing: state=%+v previous=%q err=%v", tx.state, previous, err)
	}
	if _, err := s.setAGCCarouselImageVersion(context.Background(), input, "original", nil, ""); err != nil || tx.state.AssetID != "original" || tx.state.CleanedAssetID != "cleaned" {
		t.Fatalf("restore lost cleaned result: state=%+v err=%v", tx.state, err)
	}
	if _, err := s.setAGCCarouselImageVersion(context.Background(), input, "cleaned", nil, ""); err != nil || tx.state.AssetID != "cleaned" {
		t.Fatalf("reuse cleaned result: state=%+v err=%v", tx.state, err)
	}
	snapshot = tx.state
	previous, err = s.setAGCCarouselImageVersion(context.Background(), input, "result", &snapshot, "retry-result")
	if err != nil || previous != "cleaned" || tx.state.AssetID != "retry-result" || tx.state.OriginalAssetID != "original" || tx.state.Revision != 4 || tx.commits != 4 {
		t.Fatalf("retry must replace only latest result: state=%+v previous=%q err=%v", tx.state, previous, err)
	}
}

func TestAGCCarouselPublishingRejectsStaleAndWrongGroupWithoutChanges(t *testing.T) {
	tx := &agcVersionTestTx{groupID: 4, state: agcCarouselImageState{
		ItemID: 5, CarouselID: 6, AssetID: "original", OriginalAssetID: "original", Revision: 2,
	}}
	s := &VehicleGroupAGCCarouselService{DB: agcVersionTestDB{tx: tx}}
	input := models.VehicleGroupAGCCarouselImageRequest{VehicleGroupID: 4, ItemID: 5}
	stale := tx.state
	stale.Revision--
	_, err := s.setAGCCarouselImageVersion(context.Background(), input, "result", &stale, "new-result")
	var httpErr webapp.HTTPError
	if !errors.As(err, &httpErr) || httpErr.StatusCode() != http.StatusConflict || tx.updates != 0 || tx.commits != 0 {
		t.Fatalf("stale result must be rejected without publishing: updates=%d commits=%d err=%v", tx.updates, tx.commits, err)
	}
	input.VehicleGroupID = 9
	_, err = s.setAGCCarouselImageVersion(context.Background(), input, "original", nil, "")
	if !errors.As(err, &httpErr) || httpErr.StatusCode() != http.StatusNotFound || tx.updates != 0 {
		t.Fatalf("wrong group must not modify photo: %v", err)
	}
	input.VehicleGroupID = 4
	_, err = s.setAGCCarouselImageVersion(context.Background(), input, "cleaned", nil, "")
	if !errors.As(err, &httpErr) || httpErr.StatusCode() != http.StatusBadRequest || tx.updates != 0 {
		t.Fatalf("missing cleaned image must not modify photo: %v", err)
	}
}
