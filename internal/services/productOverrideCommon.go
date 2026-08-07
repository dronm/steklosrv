package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/dronm/ds/v4"
	"github.com/dronm/session"
	"github.com/dronm/steklomarket/internal/apperrors"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/steklomarket/internal/productoverride"
	"github.com/dronm/steklomarket/internal/productstore"
	"github.com/dronm/webapp"
)

func loggedUserID(sess session.Session) (*int, error) {
	if sess == nil {
		return nil, apperrors.SessionRequired()
	}

	user := models.UserLogin{}
	if err := sess.Get("user", &user); err != nil {
		return nil, fmt.Errorf("read logged user from session: %w", err)
	}
	if user.ID <= 0 {
		return nil, webapp.Unauthorized("logged user is required", nil)
	}

	return &user.ID, nil
}

func lockProductForUpdate(
	ctx context.Context,
	conn ds.Conn,
	productID int,
) error {
	if productID <= 0 {
		return webapp.BadRequest("product id is required", nil)
	}

	var lockedID int
	if err := conn.QueryRow(
		ctx,
		`SELECT id FROM public.products WHERE id = $1 FOR UPDATE`,
		productID,
	).Scan(&lockedID); err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return webapp.NotFound("product not found", map[string]any{"id": productID})
		}
		return fmt.Errorf("lock product %d: %w", productID, err)
	}

	return nil
}

func rebuildEffectiveProduct(
	ctx context.Context,
	conn ds.Conn,
	productID int,
) error {
	parsed, err := productoverride.LoadLatestParsedCandidate(ctx, conn, productID)
	if err != nil {
		return err
	}

	effective, err := productoverride.Apply(ctx, conn, productID, parsed)
	if err != nil {
		return err
	}

	storedID, err := productstore.Upsert(ctx, conn, effective)
	if err != nil {
		return err
	}
	if storedID != productID {
		return fmt.Errorf(
			"effective product upsert returned id %d instead of %d",
			storedID,
			productID,
		)
	}

	return productstore.SyncParsedBrandArticles(ctx, conn, productID, effective)
}

func rebuildOrApplySingleField(
	ctx context.Context,
	conn ds.Conn,
	productID int,
	field models.ProductOverrideField,
	value []byte,
) error {
	err := rebuildEffectiveProduct(ctx, conn, productID)
	if err == nil {
		return nil
	}
	if !errors.Is(err, productoverride.ErrParsedCandidateNotFound) {
		return err
	}

	return productoverride.UpdateFieldColumn(ctx, conn, productID, field, value)
}
