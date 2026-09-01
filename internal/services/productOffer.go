package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/dronm/ds/v4"
	"github.com/dronm/modelbind"
	"github.com/dronm/session"
	"github.com/dronm/steklomarket/internal/apperrors"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
	wmodels "github.com/dronm/webapp/models"
)

type ProductOfferService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewProductOfferService(ctx webapp.ServiceContext) any {
	return &ProductOfferService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterProductOfferService() {
	webapp.MustRegisterService(
		"ProductOffer",
		&ProductOfferService{},
		NewProductOfferService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *ProductOfferService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.ProductOfferKey, *models.ProductOfferUpdate],
) (wmodels.RowsAffectedResponse, error) {
	if err := s.requireReady(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if input.Keys == nil || input.Keys.ID <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("product offer id is required", nil)
	}
	if input.Input.Model == nil {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("product offer input is required", nil)
	}

	rowsAffected, err := webapp.UpdateModelInput(ctx, s.DB, input.Keys, input.Input, nil)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("update product offer %d: %w", input.Keys.ID, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound(
			"product offer not found",
			map[string]any{"id": input.Keys.ID},
		)
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *ProductOfferService) Generate(
	ctx context.Context,
	id int,
) (*models.ProductOfferGenerateResult, error) {
	if err := s.requireReady(); err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, webapp.BadRequest("product offer id is required", nil)
	}

	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, fmt.Errorf("get primary connection for product offer generation: %w", err)
	}
	defer s.DB.Release(poolConn, connID)

	tx, err := poolConn.Conn().Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin product offer generation: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var bindingID int
	if err := tx.QueryRow(ctx, `
		SELECT product_vehicle_group_id
		FROM public.product_offers
		WHERE id = $1
		FOR UPDATE
	`, id).Scan(&bindingID); err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("product offer not found", map[string]any{"id": id})
		}
		return nil, fmt.Errorf("lock product offer %d for generation: %w", id, err)
	}

	draftCount, err := generateProductOfferDraftsForBindingIDs(ctx, tx, []int{bindingID})
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit product offer %d generation: %w", id, err)
	}

	return &models.ProductOfferGenerateResult{
		ProductOfferID: id,
		DraftCount:     draftCount,
	}, nil
}

func (s *ProductOfferService) Drafts(
	ctx context.Context,
	id int,
) ([]*models.ProductOfferMarketplaceDraft, error) {
	if err := s.requireReady(); err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, webapp.BadRequest("product offer id is required", nil)
	}

	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, fmt.Errorf("get primary connection for product offer drafts: %w", err)
	}
	defer s.DB.Release(poolConn, connID)

	rows, err := poolConn.Conn().Query(ctx, `
		SELECT
			draft.id,
			draft.product_offer_id,
			draft.card_template_id,
			draft.card_template_revision,
			draft.marketplace_code,
			draft.title,
			draft.description,
			draft.is_current,
			draft.created_at,
			draft.updated_at
		FROM public.product_offer_marketplace_drafts AS draft
		WHERE draft.product_offer_id = $1
		ORDER BY draft.marketplace_code, draft.card_template_revision DESC, draft.id DESC
	`, id)
	if err != nil {
		return nil, fmt.Errorf("select product offer %d marketplace drafts: %w", id, err)
	}
	defer rows.Close()

	result := make([]*models.ProductOfferMarketplaceDraft, 0)
	for rows.Next() {
		item := &models.ProductOfferMarketplaceDraft{}
		if err := rows.Scan(
			&item.ID,
			&item.ProductOfferID,
			&item.CardTemplateID,
			&item.CardTemplateRevision,
			&item.MarketplaceCode,
			&item.Title,
			&item.Description,
			&item.IsCurrent,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan product offer %d marketplace draft: %w", id, err)
		}
		result = append(result, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate product offer %d marketplace drafts: %w", id, err)
	}

	if len(result) == 0 {
		var exists bool
		if err := poolConn.Conn().QueryRow(ctx, `
			SELECT EXISTS (SELECT 1 FROM public.product_offers WHERE id = $1)
		`, id).Scan(&exists); err != nil {
			return nil, fmt.Errorf("check product offer %d: %w", id, err)
		}
		if !exists {
			return nil, webapp.NotFound("product offer not found", map[string]any{"id": id})
		}
	}

	return result, nil
}

func (s *ProductOfferService) Detail(ctx context.Context, id int) (*models.ProductOffer, error) {
	if err := s.requireReady(); err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, webapp.BadRequest("product offer id is required", nil)
	}

	result, err := webapp.FetchModel(ctx, s.DB, models.ProductOfferKey{ID: id}, &models.ProductOffer{})
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("product offer not found", map[string]any{"id": id})
		}
		return nil, fmt.Errorf("fetch product offer %d: %w", id, err)
	}

	return result, nil
}

func (s *ProductOfferService) List(
	ctx context.Context,
	params modelbind.CollectionParams,
) (wmodels.CollectionResponse[*models.ProductOfferList], error) {
	if err := s.requireReady(); err != nil {
		return wmodels.CollectionResponse[*models.ProductOfferList]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(ctx, s.DB, &models.ProductOfferList{}, params)
	if err != nil {
		return wmodels.CollectionResponse[*models.ProductOfferList]{}, fmt.Errorf(
			"fetch product offer collection: %w",
			err,
		)
	}

	return wmodels.CollectionResponse[*models.ProductOfferList]{Rows: rows, Agg: total}, nil
}

func (s *ProductOfferService) requireReady() error {
	if s.Session == nil {
		return apperrors.SessionRequired()
	}
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}

const syncProductOffersForBindingsSQL = `
	INSERT INTO public.product_offers (
		product_vehicle_group_id,
		seller_article_num,
		title,
		description,
		is_active,
		generation_state
	)
	SELECT
		binding.id,
		btrim(vehicle_group.article_num) || '-' || btrim(product.article_num),
		concat_ws(
			' — ',
			COALESCE(
				NULLIF(btrim(product.description), ''),
				NULLIF(btrim(product.article_num), '')
			),
			COALESCE(
				NULLIF(btrim(vehicle_group.name_cache), ''),
				NULLIF(btrim(vehicle_group.article_num), '')
			)
		),
		concat_ws(
			E'\n',
			NULLIF(btrim(product.description), ''),
			annotation_text.description
		),
		product.is_active,
		'dirty'
	FROM public.product_vehicle_groups AS binding
	JOIN public.products AS product
		ON product.id = binding.product_id
	JOIN public.vehicle_groups AS vehicle_group
		ON vehicle_group.id = binding.vehicle_group_id
	LEFT JOIN LATERAL (
		SELECT string_agg(
			annotation_part.text,
			E'\n'
			ORDER BY
				variant.is_base DESC,
				variant.id,
				summary_column.sort_order,
				annotation_part.sort_order
		) AS description
		FROM (
			SELECT effective_variant.vehicle_group_variant_id
			FROM public.product_vehicle_group_variants AS effective_variant
			WHERE effective_variant.product_vehicle_group_id = binding.id

			UNION

			SELECT body.vehicle_group_variant_id
			FROM public.product_vehicle_group_bodies AS effective_body
			JOIN public.vehicle_group_bodies AS body
				ON body.id = effective_body.vehicle_group_body_id
			WHERE effective_body.product_vehicle_group_id = binding.id
		) AS applicable_variant
		JOIN public.vehicle_group_variants AS variant
			ON variant.id = applicable_variant.vehicle_group_variant_id
		JOIN public.vehicle_group_variant_glass_summary_annotations AS annotation
			ON annotation.vehicle_group_variant_id = variant.id
		JOIN public.vehicle_group_glass_summary_columns AS summary_column
			ON summary_column.code = annotation.column_code
		CROSS JOIN LATERAL (
			VALUES
				(1, NULLIF(btrim(annotation.condition_text), '')),
				(2, NULLIF(btrim(annotation.differences_text), '')),
				(3, NULLIF(btrim(annotation.features_text), ''))
		) AS annotation_part(sort_order, text)
		WHERE annotation_part.text IS NOT NULL
	) AS annotation_text ON true
	WHERE binding.id = ANY($1::integer[])
		AND vehicle_group.is_active
	ON CONFLICT (product_vehicle_group_id) DO UPDATE
	SET
		seller_article_num = EXCLUDED.seller_article_num,
		title = EXCLUDED.title,
		description = EXCLUDED.description,
		is_active = EXCLUDED.is_active,
		generation_state = 'dirty',
		generation_error = NULL,
		updated_at = now()
`

func syncProductOffersForBindingIDs(
	ctx context.Context,
	tx ds.Tx,
	bindingIDs []int,
) error {
	if len(bindingIDs) == 0 {
		return nil
	}

	if _, err := tx.Exec(ctx, `
		DELETE FROM public.product_offers AS offer
		USING public.product_vehicle_groups AS binding
		JOIN public.vehicle_groups AS vehicle_group
			ON vehicle_group.id = binding.vehicle_group_id
		WHERE offer.product_vehicle_group_id = binding.id
			AND binding.id = ANY($1::integer[])
			AND NOT vehicle_group.is_active
	`, bindingIDs); err != nil {
		return fmt.Errorf("remove product offers for inactive vehicle groups: %w", err)
	}

	if _, err := tx.Exec(ctx, syncProductOffersForBindingsSQL, bindingIDs); err != nil {
		return fmt.Errorf("synchronize product offers for effective bindings: %w", err)
	}
	if _, err := generateProductOfferDraftsForBindingIDs(ctx, tx, bindingIDs); err != nil {
		return err
	}

	return nil
}

func loadProductOfferBindingIDsForVehicleGroup(
	ctx context.Context,
	tx ds.Tx,
	vehicleGroupID int,
) ([]int, error) {
	rows, err := tx.Query(ctx, `
		SELECT id
		FROM public.product_vehicle_groups
		WHERE vehicle_group_id = $1
		ORDER BY id
	`, vehicleGroupID)
	if err != nil {
		return nil, fmt.Errorf("select product offer bindings for vehicle group %d: %w", vehicleGroupID, err)
	}
	defer rows.Close()

	bindingIDs := make([]int, 0)
	for rows.Next() {
		var bindingID int
		if err := rows.Scan(&bindingID); err != nil {
			return nil, fmt.Errorf("scan product offer binding for vehicle group %d: %w", vehicleGroupID, err)
		}
		bindingIDs = append(bindingIDs, bindingID)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate product offer bindings for vehicle group %d: %w", vehicleGroupID, err)
	}

	return bindingIDs, nil
}

func syncProductOffersForVehicleGroupInTx(
	ctx context.Context,
	tx ds.Tx,
	vehicleGroupID int,
) error {
	bindingIDs, err := loadProductOfferBindingIDsForVehicleGroup(ctx, tx, vehicleGroupID)
	if err != nil {
		return err
	}

	return syncProductOffersForBindingIDs(ctx, tx, bindingIDs)
}

func syncProductOffersForVehicleGroup(
	ctx context.Context,
	db ds.Provider,
	vehicleGroupID int,
) error {
	poolConn, connID, err := db.GetPrimary(ctx)
	if err != nil {
		return fmt.Errorf("get primary connection for vehicle group %d product offers: %w", vehicleGroupID, err)
	}
	defer db.Release(poolConn, connID)

	tx, err := poolConn.Conn().Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin vehicle group %d product offer synchronization: %w", vehicleGroupID, err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := syncProductOffersForVehicleGroupInTx(ctx, tx, vehicleGroupID); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit vehicle group %d product offer synchronization: %w", vehicleGroupID, err)
	}

	return nil
}
