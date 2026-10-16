package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/dronm/ds/v4"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
	"github.com/jackc/pgx/v5/pgconn"
)

func vehicleBodyTypeWriteError(action string, err error) error {
	var pgError *pgconn.PgError
	if errors.As(err, &pgError) && pgError.Code == "23505" {
		field := ""
		switch pgError.ConstraintName {
		case "vehicle_body_types_article_code_key":
			field = "article_code"
		case "vehicle_body_types_name_idx":
			field = "name"
		}
		if field != "" {
			return webapp.Conflict("a vehicle body type with this value already exists", map[string]any{
				"code": "vehicle_body_type_duplicate", "field": field,
			})
		}
	}
	return fmt.Errorf("%s vehicle body type: %w", action, err)
}

func normalizeAndValidateVehicleBodyType(model *models.VehicleBodyType, namePresent bool) error {
	if model == nil {
		return webapp.BadRequest("vehicle body type input is required", nil)
	}
	if namePresent {
		model.Name = strings.TrimSpace(model.Name)
		if model.Name == "" {
			return webapp.BadRequest("vehicle body type name is required", map[string]any{"field": "name"})
		}
	}
	if model.ArticleCode != nil {
		value := strings.TrimSpace(*model.ArticleCode)
		if value == "" {
			model.ArticleCode = nil
		} else {
			model.ArticleCode = &value
		}
	}
	return nil
}

type vehicleBodyTypeReferenceQueryer interface {
	QueryRow(context.Context, string, ...any) ds.Row
}

// Legacy vehicles are optional in installations using only vehicle groups.
// Check the relation in a separate statement before PostgreSQL parses a query
// that references it; a CASE/AND expression would still resolve the missing table.
func vehicleBodyTypeUsedByLegacyVehicles(ctx context.Context, queryer vehicleBodyTypeReferenceQueryer, id int) (bool, error) {
	var exists bool
	if err := queryer.QueryRow(ctx, `SELECT to_regclass('public.vehicles') IS NOT NULL`).Scan(&exists); err != nil {
		return false, fmt.Errorf("check legacy vehicles relation: %w", err)
	}
	if !exists {
		return false, nil
	}
	var used bool
	if err := queryer.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM public.vehicles
			WHERE body #>> '{body_type,id}' = $1::int::text
		)
	`, id).Scan(&used); err != nil {
		return false, fmt.Errorf("check legacy vehicle body type references: %w", err)
	}
	return used, nil
}

func vehicleBodyTypeReferenceID(body map[string]any) (int, bool, error) {
	value, exists := body["body_type"]
	if !exists || value == nil {
		return 0, false, nil
	}
	ref, ok := value.(map[string]any)
	if !ok {
		return 0, false, webapp.BadRequest("body.body_type must be an ID reference or null", map[string]any{"field": "body.body_type"})
	}
	var number float64
	switch id := ref["id"].(type) {
	case int:
		number = float64(id)
	case int32:
		number = float64(id)
	case int64:
		number = float64(id)
	case float64:
		number = id
	case json.Number:
		var err error
		number, err = id.Float64()
		if err != nil {
			return 0, false, invalidVehicleBodyTypeReferenceID()
		}
	default:
		return 0, false, invalidVehicleBodyTypeReferenceID()
	}
	if math.IsNaN(number) || math.IsInf(number, 0) || number < 1 || number > math.MaxInt32 || math.Trunc(number) != number {
		return 0, false, invalidVehicleBodyTypeReferenceID()
	}
	return int(number), true, nil
}

func invalidVehicleBodyTypeReferenceID() error {
	return webapp.BadRequest("body.body_type.id must be a positive integer", map[string]any{"field": "body.body_type.id"})
}

// The ID is authoritative. A submitted name is replaced with the catalogue's
// current label, and obsolete code/title snapshots are not persisted.
func normalizeVehicleBodyTypeReference(ctx context.Context, queryer vehicleBodyTypeReferenceQueryer, body map[string]any) error {
	id, present, err := vehicleBodyTypeReferenceID(body)
	if err != nil || !present {
		return err
	}
	var name string
	if err := queryer.QueryRow(ctx, `SELECT name FROM public.vehicle_body_types WHERE id = $1 FOR KEY SHARE`, id).Scan(&name); err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return webapp.BadRequest("body.body_type.id was not found", map[string]any{"field": "body.body_type.id", "id": id})
		}
		return fmt.Errorf("resolve vehicle body type %d: %w", id, err)
	}
	body["body_type"] = map[string]any{"id": id, "name": name}
	return nil
}

// Resolve distinct IDs once per response so catalogue label edits are reflected
// in both detail and collection results without one query per vehicle.
func hydrateVehicleBodyTypeReferences(ctx context.Context, conn ds.Conn, vehicles []*models.Vehicle) error {
	ids := make([]int, 0)
	seen := make(map[int]bool)
	for _, vehicle := range vehicles {
		if vehicle == nil {
			continue
		}
		id, present, err := vehicleBodyTypeReferenceID(vehicle.Body)
		if err != nil {
			return err
		}
		if present && !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	rows, err := conn.Query(ctx, `SELECT id, name FROM public.vehicle_body_types WHERE id = ANY($1::int[])`, ids)
	if err != nil {
		return fmt.Errorf("load vehicle body type labels: %w", err)
	}
	defer rows.Close()
	names := make(map[int]string)
	for rows.Next() {
		var id int
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			return fmt.Errorf("scan vehicle body type label: %w", err)
		}
		names[id] = name
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate vehicle body type labels: %w", err)
	}
	for _, vehicle := range vehicles {
		if vehicle == nil {
			continue
		}
		id, present, _ := vehicleBodyTypeReferenceID(vehicle.Body)
		if !present {
			continue
		}
		name, exists := names[id]
		if !exists {
			return fmt.Errorf("vehicle %d refers to missing body type %d", vehicle.ID, id)
		}
		vehicle.Body["body_type"] = map[string]any{"id": id, "name": name}
	}
	return nil
}

// Hold the selected catalogue key until a JSON reference write commits. The
// matching delete path locks the same row before checking legacy JSON usage.
func withVehicleBodyTypeReferenceTransaction(ctx context.Context, conn ds.Conn, fn func() error) (err error) {
	if _, err := conn.Exec(ctx, "BEGIN"); err != nil {
		return fmt.Errorf("begin vehicle body type reference transaction: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			if _, rollbackErr := conn.Exec(context.WithoutCancel(ctx), "ROLLBACK"); rollbackErr != nil && err == nil {
				err = fmt.Errorf("rollback vehicle body type reference transaction: %w", rollbackErr)
			}
		}
	}()
	if err = fn(); err != nil {
		return err
	}
	if _, err = conn.Exec(ctx, "COMMIT"); err != nil {
		return fmt.Errorf("commit vehicle body type reference transaction: %w", err)
	}
	committed = true
	return nil
}
