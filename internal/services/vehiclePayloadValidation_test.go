package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/dronm/ds/v4"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestVehicleBodyTypeDuplicatesAreFieldConflicts(t *testing.T) {
	for constraint, field := range map[string]string{
		"vehicle_body_types_article_code_key": "article_code",
		"vehicle_body_types_name_idx":         "name",
	} {
		for _, action := range []string{"insert", "update"} {
			dbError := &pgconn.PgError{Code: "23505", ConstraintName: constraint}
			err := vehicleBodyTypeWriteError(action, fmt.Errorf("database operation: %w", dbError))
			var httpError webapp.HTTPError
			if !errors.As(err, &httpError) || httpError.StatusCode() != http.StatusConflict {
				t.Fatalf("%s duplicate %s must return409: %v", action, field, err)
			}
			details, ok := httpError.Details().(map[string]any)
			if !ok || details["field"] != field {
				t.Fatalf("duplicate error must identify %s: %v", field, httpError.Details())
			}
		}
	}
	other := &pgconn.PgError{Code: "23505", ConstraintName: "unrelated_constraint"}
	if err := vehicleBodyTypeWriteError("insert", other); !errors.Is(err, other) {
		t.Fatalf("unrelated constraint failures must retain their cause: %v", err)
	}
}

func TestNormalizeVehicleBodyTypeCatalogueFields(t *testing.T) {
	article, title, description := " 4D Sed ", " Заголовок\n ", " Описание\n "
	model := &models.VehicleBodyType{Name: " Седан ", ArticleCode: &article, Title: &title, Description: &description}
	if err := normalizeAndValidateVehicleBodyType(model, true); err != nil {
		t.Fatal(err)
	}
	if model.Name != "Седан" || model.ArticleCode == nil || *model.ArticleCode != "4D Sed" || *model.Title != title || *model.Description != description {
		t.Fatalf("catalogue normalization changed display text incorrectly: %+v", model)
	}
	blank := " \n "
	model.ArticleCode = &blank
	if err := normalizeAndValidateVehicleBodyType(model, false); err != nil || model.ArticleCode != nil {
		t.Fatalf("blank article must normalize to null: %+v, %v", model, err)
	}
	if err := normalizeAndValidateVehicleBodyType(&models.VehicleBodyType{}, false); err != nil {
		t.Fatalf("omitted name on a partial update must be preserved: %v", err)
	}
	if err := normalizeAndValidateVehicleBodyType(&models.VehicleBodyType{Name: blank}, true); err == nil {
		t.Fatal("a supplied blank name must fail")
	}
}

func TestVehicleBodyTypeLegacyUsageAllowsMissingTable(t *testing.T) {
	for _, tc := range []struct {
		name        string
		tableExists bool
		used        bool
		wantQueries int
	}{
		{name: "missing legacy table", wantQueries: 1},
		{name: "unused legacy table", tableExists: true, wantQueries: 2},
		{name: "legacy reference", tableExists: true, used: true, wantQueries: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			queryer := &vehicleBodyTypeLegacyUsageQueryer{tableExists: tc.tableExists, used: tc.used}
			used, err := vehicleBodyTypeUsedByLegacyVehicles(context.Background(), queryer, 17)
			if err != nil || used != tc.used || queryer.queries != tc.wantQueries {
				t.Fatalf("optional legacy relation usage: used=%v, queries=%d, error=%v", used, queryer.queries, err)
			}
		})
	}
}

func TestVehicleBodyTypeLegacyUsagePropagatesDatabaseErrors(t *testing.T) {
	failure := errors.New("database unavailable")
	for _, failQuery := range []int{1, 2} {
		queryer := &vehicleBodyTypeLegacyUsageQueryer{tableExists: true, failQuery: failQuery, err: failure}
		if used, err := vehicleBodyTypeUsedByLegacyVehicles(context.Background(), queryer, 17); used || !errors.Is(err, failure) || queryer.queries != failQuery {
			t.Fatalf("failed query %d must stop and preserve its cause: used=%v, queries=%d, error=%v", failQuery, used, queryer.queries, err)
		}
	}
}

func TestLegacyVehicleBodyTypeUsesExistingID(t *testing.T) {
	for _, id := range []any{17, int32(17), int64(17), float64(17), json.Number("17")} {
		conn := &vehicleBodyTypePayloadConn{name: "Текущий седан"}
		body := map[string]any{"code": "XV70", "body_type": map[string]any{"id": id, "name": "stale", "code": "old", "title": "client value"}}
		if err := normalizeVehicleBodyTypeReference(context.Background(), conn, body); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(body["body_type"], map[string]any{"id": 17, "name": "Текущий седан"}) || body["code"] != "XV70" || conn.lookups != 1 {
			t.Fatalf("only the selected ID and current master label are authoritative: %+v", body)
		}
	}
	for _, body := range []map[string]any{nil, {}, {"body_type": nil}} {
		conn := &vehicleBodyTypePayloadConn{}
		if err := normalizeVehicleBodyTypeReference(context.Background(), conn, body); err != nil || conn.lookups != 0 {
			t.Fatalf("missing/null reference must be accepted without lookup: %v", err)
		}
	}
	for _, ref := range []any{
		"4D Sed", map[string]any{"code": "4D Sed"}, map[string]any{},
		map[string]any{"id": nil}, map[string]any{"id": "17"}, map[string]any{"id": true},
		map[string]any{"id": 0}, map[string]any{"id": -1}, map[string]any{"id": 1.5},
		map[string]any{"id": math.Inf(1)}, map[string]any{"id": math.NaN()}, map[string]any{"id": int64(math.MaxInt32) + 1},
	} {
		conn := &vehicleBodyTypePayloadConn{}
		if err := normalizeVehicleBodyTypeReference(context.Background(), conn, map[string]any{"body_type": ref}); err == nil || conn.lookups != 0 {
			t.Fatalf("invalid reference must fail before a database query: %#v, %v", ref, err)
		}
	}
	conn := &vehicleBodyTypePayloadConn{err: ds.ErrNoRows}
	if err := normalizeVehicleBodyTypeReference(context.Background(), conn, map[string]any{"body_type": map[string]any{"id": 17}}); err == nil {
		t.Fatal("a positive ID absent from the catalogue must be rejected")
	}
}

func TestLegacyVehicleBodyTypeLabelsHydrateInOneQuery(t *testing.T) {
	vehicles := []*models.Vehicle{
		{ID: 1, Body: map[string]any{"code": "XV70", "body_type": map[string]any{"id": float64(17), "name": "old"}}},
		{ID: 2, Body: map[string]any{"body_type": map[string]any{"id": 17, "name": "old"}}},
		{ID: 3},
	}
	conn := &vehicleBodyTypePayloadConn{name: "Renamed master"}
	if err := hydrateVehicleBodyTypeReferences(context.Background(), conn, vehicles); err != nil {
		t.Fatal(err)
	}
	if conn.batchQueries != 1 || !reflect.DeepEqual(conn.ids, []int{17}) {
		t.Fatalf("collection hydration must deduplicate IDs in one lookup: %+v", conn)
	}
	for _, vehicle := range vehicles[:2] {
		if !reflect.DeepEqual(vehicle.Body["body_type"], map[string]any{"id": 17, "name": "Renamed master"}) {
			t.Fatalf("response label must follow master edits: %+v", vehicle.Body)
		}
	}
	if vehicles[0].Body["code"] != "XV70" || vehicles[2].Body != nil {
		t.Fatal("hydration must preserve unrelated body data and null references")
	}
}

func TestVehicleBodyTypeReferenceTransactionRollsBackFailures(t *testing.T) {
	failure := errors.New("validation failed")
	conn := &vehicleBodyTypePayloadConn{}
	if err := withVehicleBodyTypeReferenceTransaction(context.Background(), conn, func() error { return failure }); !errors.Is(err, failure) || !reflect.DeepEqual(conn.commands, []string{"BEGIN", "ROLLBACK"}) {
		t.Fatalf("failed writes must roll back: %v, %v", err, conn.commands)
	}
	conn.commands = nil
	if err := withVehicleBodyTypeReferenceTransaction(context.Background(), conn, func() error { return nil }); err != nil || !reflect.DeepEqual(conn.commands, []string{"BEGIN", "COMMIT"}) {
		t.Fatalf("successful writes must commit: %v, %v", err, conn.commands)
	}
}

type vehicleBodyTypeLegacyUsageQueryer struct {
	tableExists bool
	used        bool
	queries     int
	failQuery   int
	err         error
}

func (q *vehicleBodyTypeLegacyUsageQueryer) QueryRow(_ context.Context, query string, args ...any) ds.Row {
	q.queries++
	if q.queries == q.failQuery {
		return vehicleBodyTypePayloadRow{err: q.err}
	}
	if q.queries == 1 {
		if query != "SELECT to_regclass('public.vehicles') IS NOT NULL" || len(args) != 0 {
			return vehicleBodyTypePayloadRow{err: fmt.Errorf("unexpected relation check: %s, %v", query, args)}
		}
		return vehicleBodyTypePayloadRow{values: []any{q.tableExists}}
	}
	if !q.tableExists || !strings.Contains(query, "FROM public.vehicles") || !strings.Contains(query, "$1::int::text") || len(args) != 1 || args[0] != 17 {
		return vehicleBodyTypePayloadRow{err: fmt.Errorf("unexpected legacy usage query: %s, %v", query, args)}
	}
	return vehicleBodyTypePayloadRow{values: []any{q.used}}
}

type vehicleBodyTypePayloadConn struct {
	ds.Conn
	name         string
	err          error
	lookups      int
	batchQueries int
	ids          []int
	commands     []string
}

func (c *vehicleBodyTypePayloadConn) QueryRow(_ context.Context, query string, args ...any) ds.Row {
	c.lookups++
	if !strings.Contains(query, "WHERE id = $1 FOR KEY SHARE") || len(args) != 1 || args[0] != 17 {
		return vehicleBodyTypePayloadRow{err: fmt.Errorf("unexpected reference query: %s, %v", query, args)}
	}
	return vehicleBodyTypePayloadRow{values: []any{c.name}, err: c.err}
}

func (c *vehicleBodyTypePayloadConn) Query(_ context.Context, query string, args ...any) (ds.Rows, error) {
	c.batchQueries++
	if !strings.Contains(query, "id = ANY($1::int[])") {
		return nil, fmt.Errorf("unexpected label hydration query: %s", query)
	}
	c.ids = args[0].([]int)
	return &vehicleBodyTypePayloadRows{name: c.name}, c.err
}

func (c *vehicleBodyTypePayloadConn) Exec(_ context.Context, query string, _ ...any) (ds.ExecResult, error) {
	c.commands = append(c.commands, query)
	return vehicleBodyTypePayloadResult{}, c.err
}

type vehicleBodyTypePayloadRows struct {
	name string
	done bool
}

func (r *vehicleBodyTypePayloadRows) Next() bool {
	if r.done {
		return false
	}
	r.done = true
	return true
}
func (r *vehicleBodyTypePayloadRows) Scan(dest ...any) error {
	return vehicleBodyTypePayloadRow{values: []any{17, r.name}}.Scan(dest...)
}
func (r *vehicleBodyTypePayloadRows) Close() error { return nil }
func (r *vehicleBodyTypePayloadRows) Err() error   { return nil }

type vehicleBodyTypePayloadRow struct {
	values []any
	err    error
}

func (r vehicleBodyTypePayloadRow) Scan(dest ...any) error {
	if r.err != nil {
		return r.err
	}
	if len(dest) != len(r.values) {
		return fmt.Errorf("unexpected body type scan destination count")
	}
	for i, value := range r.values {
		reflect.ValueOf(dest[i]).Elem().Set(reflect.ValueOf(value))
	}
	return nil
}

type vehicleBodyTypePayloadResult struct{}

func (vehicleBodyTypePayloadResult) RowsAffected() int64 { return 1 }
