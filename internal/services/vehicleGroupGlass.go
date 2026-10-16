package services

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/dronm/ds/v4"
	"github.com/dronm/modelbind"
	"github.com/dronm/session"
	"github.com/dronm/steklomarket/internal/apperrors"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
	wmodels "github.com/dronm/webapp/models"
)

const vehicleGroupGlassAdvisoryLockNamespace int32 = 7241

type VehicleGroupGlassService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewVehicleGroupGlassService(ctx webapp.ServiceContext) any {
	return &VehicleGroupGlassService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterVehicleGroupGlassService() {
	webapp.MustRegisterService(
		"VehicleGroupGlass",
		&VehicleGroupGlassService{},
		NewVehicleGroupGlassService,
	)
}

func (s *VehicleGroupGlassService) Context(
	ctx context.Context,
	vehicleGroupID int,
) (*models.VehicleGroupGlassContext, error) {
	if err := s.requireSessionAndDB(); err != nil {
		return nil, err
	}
	if vehicleGroupID <= 0 {
		return nil, webapp.BadRequest("vehicle group id is required", nil)
	}

	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, fmt.Errorf("get primary connection for vehicle group glass context: %w", err)
	}
	defer s.DB.Release(poolConn, connID)
	conn := poolConn.Conn()

	result := &models.VehicleGroupGlassContext{VehicleGroupID: vehicleGroupID}
	if err := conn.QueryRow(ctx, `
		SELECT
			vehicle_model.vehicle_brand_id,
			COALESCE(NULLIF(btrim(vehicle_group.name_cache), ''), vehicle_group.id::text),
			vehicle_group.eurocode
		FROM public.vehicle_groups AS vehicle_group
		JOIN public.vehicle_models AS vehicle_model
			ON vehicle_model.id = vehicle_group.vehicle_model_id
		WHERE vehicle_group.id = $1
	`, vehicleGroupID).Scan(&result.VehicleBrandID, &result.Name, &result.Eurocode); err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("vehicle group not found", map[string]any{"id": vehicleGroupID})
		}
		return nil, fmt.Errorf("fetch vehicle group glass context %d: %w", vehicleGroupID, err)
	}

	rows, err := conn.Query(ctx, `
		SELECT
			variant.id,
			COALESCE(NULLIF(btrim(variant.name_cache), ''), variant.id::text),
			variant.article_num,
			variant.is_base,
			variant.year_from,
			variant.year_to,
			variant.restyling_num,
			variant.is_active,
			EXISTS (
				SELECT 1
				FROM public.vehicle_group_variant_glass_summary_annotations AS annotation
				WHERE annotation.vehicle_group_variant_id = variant.id
					AND (
						NULLIF(btrim(annotation.condition_text), '') IS NOT NULL
						OR NULLIF(btrim(annotation.differences_text), '') IS NOT NULL
						OR NULLIF(btrim(annotation.features_text), '') IS NOT NULL
					)
			) AS has_summary_annotations,
			EXISTS (
				SELECT 1
				FROM public.product_vehicle_groups AS binding
				JOIN public.products AS product
					ON product.id = binding.product_id
				CROSS JOIN LATERAL jsonb_array_elements(
					CASE
						WHEN jsonb_typeof(product.product_class) = 'array' THEN product.product_class
						ELSE '[]'::jsonb
					END
				) AS class_item(value)
				JOIN public.product_classes AS product_class
					ON product_class.code = class_item.value->>'code'
				WHERE binding.vehicle_group_id = variant.vehicle_group_id
					AND class_item.value->>'is_selected' = 'true'
					AND (
						EXISTS (
							SELECT 1
							FROM public.product_vehicle_group_variants AS effective_variant
							WHERE effective_variant.product_vehicle_group_id = binding.id
								AND effective_variant.vehicle_group_variant_id = variant.id
						)
						OR EXISTS (
							SELECT 1
							FROM public.product_vehicle_group_bodies AS effective_body
							JOIN public.vehicle_group_bodies AS applicable_body
								ON applicable_body.id = effective_body.vehicle_group_body_id
							WHERE effective_body.product_vehicle_group_id = binding.id
								AND applicable_body.vehicle_group_variant_id = variant.id
						)
					)
			) AS has_summary_rows,
			body.id,
			COALESCE(
				NULLIF(btrim(body.descr_cache), ''),
				NULLIF(btrim(body.name), ''),
				body.id::text
			),
			body.year_from,
			body.year_to,
			body.is_active
		FROM public.vehicle_group_variants AS variant
		LEFT JOIN public.vehicle_group_bodies AS body
			ON body.vehicle_group_variant_id = variant.id
		WHERE variant.vehicle_group_id = $1
		ORDER BY
			variant.restyling_num,
			variant.is_base DESC,
			variant.id,
			body.year_from,
			body.id
	`, vehicleGroupID)
	if err != nil {
		return nil, fmt.Errorf("select vehicle group glass hierarchy %d: %w", vehicleGroupID, err)
	}
	defer rows.Close()

	variantIndexes := make(map[int]int)
	result.Variants = make([]models.VehicleGroupGlassVariant, 0)
	for rows.Next() {
		var variant models.VehicleGroupGlassVariant
		var bodyID *int
		var bodyName *string
		var bodyYearFrom *int
		var bodyYearTo *int
		var bodyIsActive *bool

		if err := rows.Scan(
			&variant.ID,
			&variant.Name,
			&variant.ArticleNum,
			&variant.IsBase,
			&variant.YearFrom,
			&variant.YearTo,
			&variant.Restyling,
			&variant.IsActive,
			&variant.HasSummaryAnnotations,
			&variant.HasSummaryRows,
			&bodyID,
			&bodyName,
			&bodyYearFrom,
			&bodyYearTo,
			&bodyIsActive,
		); err != nil {
			return nil, fmt.Errorf("scan vehicle group glass hierarchy %d: %w", vehicleGroupID, err)
		}

		index, exists := variantIndexes[variant.ID]
		if !exists {
			variant.Bodies = make([]models.VehicleGroupGlassBody, 0)
			result.Variants = append(result.Variants, variant)
			index = len(result.Variants) - 1
			variantIndexes[variant.ID] = index
		}

		if bodyID != nil {
			result.Variants[index].Bodies = append(
				result.Variants[index].Bodies,
				models.VehicleGroupGlassBody{
					ID:       *bodyID,
					Name:     stringValue(bodyName),
					YearFrom: intValue(bodyYearFrom),
					YearTo:   bodyYearTo,
					IsActive: boolValue(bodyIsActive),
				},
			)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate vehicle group glass hierarchy %d: %w", vehicleGroupID, err)
	}

	return result, nil
}

func (s *VehicleGroupGlassService) ProductList(
	ctx context.Context,
	input models.VehicleGroupGlassProductListInput,
) (wmodels.CollectionResponse[*models.VehicleGroupGlassProductList], error) {
	if err := s.requireSessionAndDB(); err != nil {
		return wmodels.CollectionResponse[*models.VehicleGroupGlassProductList]{}, err
	}
	if input.VehicleGroupID <= 0 {
		return wmodels.CollectionResponse[*models.VehicleGroupGlassProductList]{}, webapp.BadRequest("vehicle group id is required", nil)
	}

	if len(input.Params.Sorter) == 0 {
		input.Params.Sorter = []modelbind.CollectionSorter{
			{Field: "eurocode", Direct: modelbind.SortParAsc},
			{Field: "article_num", Direct: modelbind.SortParAsc},
			{Field: "id", Direct: modelbind.SortParAsc},
		}
	}

	input.Params.Filter = append(input.Params.Filter, modelbind.CollectionFilter{
		Join: modelbind.FilterParJoinAnd,
		Fields: map[string]modelbind.CollectionFilterField{
			"vehicle_group_id": {
				Operator: modelbind.FilterOperParEq,
				Value:    input.VehicleGroupID,
			},
		},
	})

	rows, total, err := webapp.FetchCollectionModel(
		ctx,
		s.DB,
		&models.VehicleGroupGlassProductList{},
		input.Params,
	)
	if err != nil {
		return wmodels.CollectionResponse[*models.VehicleGroupGlassProductList]{}, fmt.Errorf(
			"fetch unbound products for vehicle group %d: %w",
			input.VehicleGroupID,
			err,
		)
	}

	return wmodels.CollectionResponse[*models.VehicleGroupGlassProductList]{Rows: rows, Agg: total}, nil
}

func (s *VehicleGroupGlassService) Distribute(
	ctx context.Context,
	request models.VehicleGroupProductDistributeRequest,
) (*models.VehicleGroupProductDistributeResult, error) {
	if err := s.requireSessionAndDB(); err != nil {
		return nil, err
	}
	if request.VehicleGroupID <= 0 {
		return nil, webapp.BadRequest("vehicle group id is required", nil)
	}

	productIDs, err := uniquePositiveIDs(request.Input.ProductIDs, "product_ids")
	if err != nil {
		return nil, err
	}
	if len(productIDs) == 0 {
		return nil, webapp.BadRequest("at least one product is required", nil)
	}

	requestedVariantIDs, err := uniquePositiveIDs(
		request.Input.VehicleGroupVariantIDs,
		"vehicle_group_variant_ids",
	)
	if err != nil {
		return nil, err
	}
	requestedBodyIDs, err := uniquePositiveIDs(
		request.Input.VehicleGroupBodyIDs,
		"vehicle_group_body_ids",
	)
	if err != nil {
		return nil, err
	}

	userID, err := loggedUserID(s.Session)
	if err != nil {
		return nil, err
	}

	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, fmt.Errorf("get primary connection for vehicle group distribution: %w", err)
	}
	defer s.DB.Release(poolConn, connID)

	tx, err := poolConn.Conn().Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin vehicle group product distribution: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := lockPhotoVariantSources(ctx, tx); err != nil {
		return nil, err
	}

	if _, err := tx.Exec(
		ctx,
		"SELECT pg_advisory_xact_lock($1::integer, $2::integer)",
		vehicleGroupGlassAdvisoryLockNamespace,
		request.VehicleGroupID,
	); err != nil {
		return nil, fmt.Errorf("lock vehicle group %d distribution: %w", request.VehicleGroupID, err)
	}

	var groupEurocode *string
	if err := tx.QueryRow(ctx, `
		SELECT eurocode
		FROM public.vehicle_groups
		WHERE id = $1
		FOR SHARE
	`, request.VehicleGroupID).Scan(&groupEurocode); err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("vehicle group not found", map[string]any{"id": request.VehicleGroupID})
		}
		return nil, fmt.Errorf("lock vehicle group %d: %w", request.VehicleGroupID, err)
	}
	if groupEurocode == nil || len(strings.TrimSpace(*groupEurocode)) < 4 {
		return nil, webapp.BadRequest("vehicle group Eurocode must contain at least four characters", map[string]any{
			"vehicle_group_id": request.VehicleGroupID,
		})
	}

	hierarchy, err := loadVehicleGroupDistributionHierarchy(ctx, tx, request.VehicleGroupID)
	if err != nil {
		return nil, err
	}
	variantIDs, bodyIDs, err := normalizeVehicleGroupDistributionSelection(
		hierarchy,
		request.Input.WholeGroupSelected,
		requestedVariantIDs,
		requestedBodyIDs,
	)
	if err != nil {
		return nil, err
	}
	if !request.Input.WholeGroupSelected && len(variantIDs) == 0 && len(bodyIDs) == 0 {
		return nil, webapp.BadRequest("at least one vehicle group, subgroup, or body must be selected", nil)
	}

	unavailableProductIDs, err := unavailableDistributionProductIDs(
		ctx,
		tx,
		request.VehicleGroupID,
		strings.TrimSpace(*groupEurocode),
		productIDs,
	)
	if err != nil {
		return nil, err
	}
	if len(unavailableProductIDs) > 0 {
		return nil, webapp.BadRequest(
			"one or more products are already bound or do not match the vehicle group Eurocode",
			map[string]any{"product_ids": unavailableProductIDs},
		)
	}

	missingRequiredParameters, err := missingRequiredDistributionParameters(
		ctx,
		tx,
		productIDs,
	)
	if err != nil {
		return nil, err
	}
	if len(missingRequiredParameters) > 0 {
		missingProductIDs := make([]int, 0, len(missingRequiredParameters))
		for productID := range missingRequiredParameters {
			missingProductIDs = append(missingProductIDs, productID)
		}
		sort.Ints(missingProductIDs)

		return nil, webapp.BadRequest(
			"one or more products have required option values that are not set",
			map[string]any{
				"product_ids":        missingProductIDs,
				"missing_parameters": missingRequiredParameters,
			},
		)
	}

	var distributionID int
	if err := tx.QueryRow(ctx, `
		INSERT INTO public.vehicle_group_product_distributions (
			vehicle_group_id,
			whole_group_selected,
			created_by
		)
		VALUES ($1, $2, $3)
		RETURNING id
	`, request.VehicleGroupID, request.Input.WholeGroupSelected, userID).Scan(&distributionID); err != nil {
		return nil, fmt.Errorf("insert vehicle group product distribution: %w", err)
	}

	if len(variantIDs) > 0 {
		if _, err := tx.Exec(ctx, `
			INSERT INTO public.vehicle_group_product_distribution_variants (
				distribution_id,
				vehicle_group_variant_id
			)
			SELECT $1, unnest($2::integer[])
		`, distributionID, variantIDs); err != nil {
			return nil, fmt.Errorf("insert distribution variants: %w", err)
		}
	}

	if len(bodyIDs) > 0 {
		if _, err := tx.Exec(ctx, `
			INSERT INTO public.vehicle_group_product_distribution_bodies (
				distribution_id,
				vehicle_group_body_id
			)
			SELECT $1, unnest($2::integer[])
		`, distributionID, bodyIDs); err != nil {
			return nil, fmt.Errorf("insert distribution bodies: %w", err)
		}
	}

	var lastLineNum int
	if err := tx.QueryRow(ctx, `
		SELECT COALESCE(max(line_num), 0)
		FROM public.product_vehicle_groups
		WHERE vehicle_group_id = $1
	`, request.VehicleGroupID).Scan(&lastLineNum); err != nil {
		return nil, fmt.Errorf("select last vehicle group product line number: %w", err)
	}

	bindingRows, err := tx.Query(ctx, `
		INSERT INTO public.product_vehicle_groups (
			distribution_id,
			line_num,
			product_id,
			vehicle_group_id
		)
		SELECT
			$1,
			$2 + selected_product.ordinality::integer,
			selected_product.product_id,
			$3
		FROM unnest($4::integer[]) WITH ORDINALITY
			AS selected_product(product_id, ordinality)
		ON CONFLICT (product_id, vehicle_group_id) DO NOTHING
		RETURNING id, product_id
	`, distributionID, lastLineNum, request.VehicleGroupID, productIDs)
	if err != nil {
		return nil, fmt.Errorf("insert vehicle group product bindings: %w", err)
	}

	bindingIDs := make([]int, 0, len(productIDs))
	boundProductIDs := make([]int, 0, len(productIDs))
	for bindingRows.Next() {
		var bindingID int
		var productID int
		if err := bindingRows.Scan(&bindingID, &productID); err != nil {
			bindingRows.Close()
			return nil, fmt.Errorf("scan inserted vehicle group product binding: %w", err)
		}
		bindingIDs = append(bindingIDs, bindingID)
		boundProductIDs = append(boundProductIDs, productID)
	}
	if err := bindingRows.Err(); err != nil {
		bindingRows.Close()
		return nil, fmt.Errorf("iterate inserted vehicle group product bindings: %w", err)
	}
	bindingRows.Close()

	if len(bindingIDs) != len(productIDs) {
		return nil, webapp.BadRequest(
			"one or more selected products were bound by another user; refresh the product selection",
			map[string]any{"product_ids": productIDs},
		)
	}

	if len(variantIDs) > 0 {
		if _, err := tx.Exec(ctx, `
			INSERT INTO public.product_vehicle_group_variants (
				product_vehicle_group_id,
				vehicle_group_variant_id
			)
			SELECT
				binding.binding_id,
				variant.variant_id
			FROM unnest($1::integer[]) AS binding(binding_id)
			CROSS JOIN unnest($2::integer[]) AS variant(variant_id)
		`, bindingIDs, variantIDs); err != nil {
			return nil, fmt.Errorf("insert effective product subgroup applicability: %w", err)
		}
	}

	if len(bodyIDs) > 0 {
		if _, err := tx.Exec(ctx, `
			INSERT INTO public.product_vehicle_group_bodies (
				product_vehicle_group_id,
				vehicle_group_body_id
			)
			SELECT
				binding.binding_id,
				body.body_id
			FROM unnest($1::integer[]) AS binding(binding_id)
			CROSS JOIN unnest($2::integer[]) AS body(body_id)
		`, bindingIDs, bodyIDs); err != nil {
			return nil, fmt.Errorf("insert effective product body applicability: %w", err)
		}
	}

	analogueBindingIDs, err := createAnalogueVehicleGroupBindings(
		ctx,
		tx,
		distributionID,
		request.VehicleGroupID,
		productIDs,
		userID,
	)
	if err != nil {
		return nil, err
	}

	allBindingIDs := append(append([]int(nil), bindingIDs...), analogueBindingIDs...)
	if err := syncProductOffersForBindingIDs(ctx, tx, allBindingIDs); err != nil {
		return nil, err
	}

	sort.Ints(boundProductIDs)

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit vehicle group product distribution: %w", err)
	}

	return &models.VehicleGroupProductDistributeResult{
		DistributionID:         distributionID,
		VehicleGroupID:         request.VehicleGroupID,
		WholeGroupSelected:     request.Input.WholeGroupSelected,
		VehicleGroupVariantIDs: variantIDs,
		VehicleGroupBodyIDs:    bodyIDs,
		BoundProductIDs:        boundProductIDs,
		BoundProductCount:      len(boundProductIDs),
	}, nil
}

type analogueVehicleGroupScope struct {
	variantIDs map[int]struct{}
	bodyIDs    map[int]struct{}
}

// createAnalogueVehicleGroupBindings expands the selected source subgroups
// through the undirected, transitive vehicle_group_variant_twins graph. Each
// target group receives its own immutable distribution snapshot because the
// database intentionally forbids cross-group variant/body rows in one
// distribution. Inactive groups keep the binding and receive an offer later,
// when VehicleGroupService.Update activates the group.
func createAnalogueVehicleGroupBindings(
	ctx context.Context,
	tx ds.Tx,
	sourceDistributionID int,
	sourceVehicleGroupID int,
	productIDs []int,
	createdBy *int,
) ([]int, error) {
	rows, err := tx.Query(ctx, `
		WITH RECURSIVE
		selected_source_variants(variant_id) AS (
			SELECT distribution_variant.vehicle_group_variant_id
			FROM public.vehicle_group_product_distribution_variants AS distribution_variant
			WHERE distribution_variant.distribution_id = $1

			UNION

			SELECT body.vehicle_group_variant_id
			FROM public.vehicle_group_product_distribution_bodies AS distribution_body
			JOIN public.vehicle_group_bodies AS body
				ON body.id = distribution_body.vehicle_group_body_id
			WHERE distribution_body.distribution_id = $1
		),
		connected_variants(variant_id) AS (
			SELECT variant_id
			FROM selected_source_variants

			UNION

			SELECT CASE
				WHEN twin.variant_id_a = connected.variant_id THEN twin.variant_id_b
				ELSE twin.variant_id_a
			END
			FROM connected_variants AS connected
			JOIN public.vehicle_group_variant_twins AS twin
				ON twin.variant_id_a = connected.variant_id
				OR twin.variant_id_b = connected.variant_id
		),
		target_variants AS (
			SELECT DISTINCT
				variant.vehicle_group_id,
				variant.id AS vehicle_group_variant_id
			FROM connected_variants AS connected
			JOIN public.vehicle_group_variants AS variant
				ON variant.id = connected.variant_id
			WHERE variant.vehicle_group_id <> $2
				AND variant.is_active
		)
		SELECT
			target.vehicle_group_id,
			target.vehicle_group_variant_id,
			body.id AS vehicle_group_body_id
		FROM target_variants AS target
		LEFT JOIN public.vehicle_group_bodies AS body
			ON body.vehicle_group_variant_id = target.vehicle_group_variant_id
			AND body.is_active
		ORDER BY
			target.vehicle_group_id,
			target.vehicle_group_variant_id,
			body.id
	`, sourceDistributionID, sourceVehicleGroupID)
	if err != nil {
		return nil, fmt.Errorf("select analogue vehicle group scopes: %w", err)
	}
	defer rows.Close()

	scopes := make(map[int]*analogueVehicleGroupScope)
	groupIDs := make([]int, 0)
	for rows.Next() {
		var groupID int
		var variantID int
		var bodyID *int
		if err := rows.Scan(&groupID, &variantID, &bodyID); err != nil {
			return nil, fmt.Errorf("scan analogue vehicle group scope: %w", err)
		}

		scope, exists := scopes[groupID]
		if !exists {
			scope = &analogueVehicleGroupScope{
				variantIDs: make(map[int]struct{}),
				bodyIDs:    make(map[int]struct{}),
			}
			scopes[groupID] = scope
			groupIDs = append(groupIDs, groupID)
		}
		scope.variantIDs[variantID] = struct{}{}
		if bodyID != nil {
			scope.bodyIDs[*bodyID] = struct{}{}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate analogue vehicle group scopes: %w", err)
	}
	rows.Close()

	sort.Ints(groupIDs)
	allBindingIDs := make([]int, 0, len(groupIDs)*len(productIDs))
	for _, groupID := range groupIDs {
		if _, err := tx.Exec(
			ctx,
			"SELECT pg_advisory_xact_lock($1::integer, $2::integer)",
			vehicleGroupGlassAdvisoryLockNamespace+1,
			groupID,
		); err != nil {
			return nil, fmt.Errorf("lock analogue vehicle group %d distribution: %w", groupID, err)
		}

		variantIDs := sortedSetIDs(scopes[groupID].variantIDs)
		bodyIDs := sortedSetIDs(scopes[groupID].bodyIDs)

		var distributionID int
		if err := tx.QueryRow(ctx, `
			INSERT INTO public.vehicle_group_product_distributions (
				vehicle_group_id,
				whole_group_selected,
				created_by,
				source_distribution_id
			)
			VALUES ($1, false, $2, $3)
			RETURNING id
		`, groupID, createdBy, sourceDistributionID).Scan(&distributionID); err != nil {
			return nil, fmt.Errorf("insert analogue vehicle group %d distribution: %w", groupID, err)
		}

		if _, err := tx.Exec(ctx, `
			INSERT INTO public.vehicle_group_product_distribution_variants (
				distribution_id,
				vehicle_group_variant_id
			)
			SELECT $1, unnest($2::integer[])
		`, distributionID, variantIDs); err != nil {
			return nil, fmt.Errorf("insert analogue vehicle group %d variants: %w", groupID, err)
		}

		if len(bodyIDs) > 0 {
			if _, err := tx.Exec(ctx, `
				INSERT INTO public.vehicle_group_product_distribution_bodies (
					distribution_id,
					vehicle_group_body_id
				)
				SELECT $1, unnest($2::integer[])
			`, distributionID, bodyIDs); err != nil {
				return nil, fmt.Errorf("insert analogue vehicle group %d bodies: %w", groupID, err)
			}
		}

		var lastLineNum int
		if err := tx.QueryRow(ctx, `
			SELECT COALESCE(max(line_num), 0)
			FROM public.product_vehicle_groups
			WHERE vehicle_group_id = $1
		`, groupID).Scan(&lastLineNum); err != nil {
			return nil, fmt.Errorf("select analogue vehicle group %d last line number: %w", groupID, err)
		}

		if _, err := tx.Exec(ctx, `
			INSERT INTO public.product_vehicle_groups (
				distribution_id,
				line_num,
				product_id,
				vehicle_group_id
			)
			SELECT
				$1,
				$2 + selected_product.ordinality::integer,
				selected_product.product_id,
				$3
			FROM unnest($4::integer[]) WITH ORDINALITY
				AS selected_product(product_id, ordinality)
			ON CONFLICT (product_id, vehicle_group_id) DO NOTHING
		`, distributionID, lastLineNum, groupID, productIDs); err != nil {
			return nil, fmt.Errorf("insert analogue vehicle group %d product bindings: %w", groupID, err)
		}

		bindingRows, err := tx.Query(ctx, `
			SELECT id
			FROM public.product_vehicle_groups
			WHERE vehicle_group_id = $1
				AND product_id = ANY($2::integer[])
			ORDER BY id
		`, groupID, productIDs)
		if err != nil {
			return nil, fmt.Errorf("select analogue vehicle group %d product bindings: %w", groupID, err)
		}

		groupBindingIDs := make([]int, 0, len(productIDs))
		for bindingRows.Next() {
			var bindingID int
			if err := bindingRows.Scan(&bindingID); err != nil {
				bindingRows.Close()
				return nil, fmt.Errorf("scan analogue vehicle group %d product binding: %w", groupID, err)
			}
			groupBindingIDs = append(groupBindingIDs, bindingID)
		}
		if err := bindingRows.Err(); err != nil {
			bindingRows.Close()
			return nil, fmt.Errorf("iterate analogue vehicle group %d product bindings: %w", groupID, err)
		}
		bindingRows.Close()

		if len(groupBindingIDs) != len(productIDs) {
			return nil, fmt.Errorf(
				"analogue vehicle group %d has %d bindings for %d products",
				groupID,
				len(groupBindingIDs),
				len(productIDs),
			)
		}

		if _, err := tx.Exec(ctx, `
			INSERT INTO public.product_vehicle_group_variants (
				product_vehicle_group_id,
				vehicle_group_variant_id
			)
			SELECT binding.binding_id, variant.variant_id
			FROM unnest($1::integer[]) AS binding(binding_id)
			CROSS JOIN unnest($2::integer[]) AS variant(variant_id)
			ON CONFLICT DO NOTHING
		`, groupBindingIDs, variantIDs); err != nil {
			return nil, fmt.Errorf("insert analogue vehicle group %d effective variants: %w", groupID, err)
		}

		if len(bodyIDs) > 0 {
			if _, err := tx.Exec(ctx, `
				INSERT INTO public.product_vehicle_group_bodies (
					product_vehicle_group_id,
					vehicle_group_body_id
				)
				SELECT binding.binding_id, body.body_id
				FROM unnest($1::integer[]) AS binding(binding_id)
				CROSS JOIN unnest($2::integer[]) AS body(body_id)
				ON CONFLICT DO NOTHING
			`, groupBindingIDs, bodyIDs); err != nil {
				return nil, fmt.Errorf("insert analogue vehicle group %d effective bodies: %w", groupID, err)
			}
		}

		allBindingIDs = append(allBindingIDs, groupBindingIDs...)
	}

	return allBindingIDs, nil
}

func (s *VehicleGroupGlassService) requireSessionAndDB() error {
	if s.Session == nil {
		return apperrors.SessionRequired()
	}
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}
	return nil
}

type vehicleGroupDistributionHierarchy struct {
	VariantIDs     map[int]struct{}
	BodyVariantIDs map[int]int
	VariantBodyIDs map[int][]int
}

func loadVehicleGroupDistributionHierarchy(
	ctx context.Context,
	tx ds.Tx,
	vehicleGroupID int,
) (vehicleGroupDistributionHierarchy, error) {
	result := vehicleGroupDistributionHierarchy{
		VariantIDs:     make(map[int]struct{}),
		BodyVariantIDs: make(map[int]int),
		VariantBodyIDs: make(map[int][]int),
	}

	rows, err := tx.Query(ctx, `
		SELECT variant.id, body.id
		FROM public.vehicle_group_variants AS variant
		LEFT JOIN public.vehicle_group_bodies AS body
			ON body.vehicle_group_variant_id = variant.id
		WHERE variant.vehicle_group_id = $1
		ORDER BY variant.id, body.id
	`, vehicleGroupID)
	if err != nil {
		return result, fmt.Errorf("select vehicle group %d hierarchy: %w", vehicleGroupID, err)
	}
	defer rows.Close()

	for rows.Next() {
		var variantID int
		var bodyID *int
		if err := rows.Scan(&variantID, &bodyID); err != nil {
			return result, fmt.Errorf("scan vehicle group %d hierarchy: %w", vehicleGroupID, err)
		}
		result.VariantIDs[variantID] = struct{}{}
		if _, ok := result.VariantBodyIDs[variantID]; !ok {
			result.VariantBodyIDs[variantID] = []int{}
		}
		if bodyID != nil {
			result.BodyVariantIDs[*bodyID] = variantID
			result.VariantBodyIDs[variantID] = append(result.VariantBodyIDs[variantID], *bodyID)
		}
	}
	if err := rows.Err(); err != nil {
		return result, fmt.Errorf("iterate vehicle group %d hierarchy: %w", vehicleGroupID, err)
	}

	return result, nil
}

func normalizeVehicleGroupDistributionSelection(
	hierarchy vehicleGroupDistributionHierarchy,
	wholeGroupSelected bool,
	requestedVariantIDs []int,
	requestedBodyIDs []int,
) ([]int, []int, error) {
	selectedVariants := make(map[int]struct{})
	selectedBodies := make(map[int]struct{})

	if wholeGroupSelected {
		for variantID := range hierarchy.VariantIDs {
			selectedVariants[variantID] = struct{}{}
		}
		for bodyID := range hierarchy.BodyVariantIDs {
			selectedBodies[bodyID] = struct{}{}
		}
	} else {
		for _, variantID := range requestedVariantIDs {
			if _, ok := hierarchy.VariantIDs[variantID]; !ok {
				return nil, nil, webapp.BadRequest("vehicle group variant does not belong to the vehicle group", map[string]any{
					"vehicle_group_variant_id": variantID,
				})
			}
			selectedVariants[variantID] = struct{}{}
			for _, bodyID := range hierarchy.VariantBodyIDs[variantID] {
				selectedBodies[bodyID] = struct{}{}
			}
		}

		for _, bodyID := range requestedBodyIDs {
			if _, ok := hierarchy.BodyVariantIDs[bodyID]; !ok {
				return nil, nil, webapp.BadRequest("vehicle group body does not belong to the vehicle group", map[string]any{
					"vehicle_group_body_id": bodyID,
				})
			}
			selectedBodies[bodyID] = struct{}{}
		}

		// Canonicalize a manually completed subgroup: if every current body is
		// selected, persist the subgroup itself as selected as well.
		for variantID, bodyIDs := range hierarchy.VariantBodyIDs {
			if len(bodyIDs) == 0 {
				continue
			}
			allBodiesSelected := true
			for _, bodyID := range bodyIDs {
				if _, ok := selectedBodies[bodyID]; !ok {
					allBodiesSelected = false
					break
				}
			}
			if allBodiesSelected {
				selectedVariants[variantID] = struct{}{}
			}
		}
	}

	return sortedSetIDs(selectedVariants), sortedSetIDs(selectedBodies), nil
}

func unavailableDistributionProductIDs(
	ctx context.Context,
	tx ds.Tx,
	vehicleGroupID int,
	groupEurocode string,
	productIDs []int,
) ([]int, error) {
	rows, err := tx.Query(ctx, `
		SELECT product.id
		FROM public.products AS product
		WHERE product.id = ANY($1::integer[])
			AND product.is_active
			AND product.eurocode IS NOT NULL
			AND length(btrim(product.eurocode)) >= 4
			AND left(upper(btrim(product.eurocode)), 4)
				= left(upper(btrim($2)), 4)
			AND NOT EXISTS (
				SELECT 1
				FROM public.product_vehicle_groups AS binding
				WHERE binding.vehicle_group_id = $3
					AND binding.product_id = product.id
			)
		ORDER BY product.id
		FOR SHARE OF product
	`, productIDs, groupEurocode, vehicleGroupID)
	if err != nil {
		return nil, fmt.Errorf("validate selected distribution products: %w", err)
	}
	defer rows.Close()

	available := make(map[int]struct{}, len(productIDs))
	for rows.Next() {
		var productID int
		if err := rows.Scan(&productID); err != nil {
			return nil, fmt.Errorf("scan selected distribution product: %w", err)
		}
		available[productID] = struct{}{}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate selected distribution products: %w", err)
	}

	unavailable := make([]int, 0)
	for _, productID := range productIDs {
		if _, ok := available[productID]; !ok {
			unavailable = append(unavailable, productID)
		}
	}
	return unavailable, nil
}

func missingRequiredDistributionParameters(
	ctx context.Context,
	tx ds.Tx,
	productIDs []int,
) (map[int][]string, error) {
	rows, err := tx.Query(ctx, `
		SELECT
			selected_product.product_id,
			missing_parameter.parameter_code
		FROM unnest($1::integer[]) AS selected_product(product_id)
		CROSS JOIN LATERAL unnest(
			public.product_missing_required_feature_parameter_codes(selected_product.product_id)
		) AS missing_parameter(parameter_code)
		ORDER BY
			selected_product.product_id,
			missing_parameter.parameter_code
	`, productIDs)
	if err != nil {
		return nil, fmt.Errorf("validate required product option values: %w", err)
	}
	defer rows.Close()

	result := make(map[int][]string)
	for rows.Next() {
		var productID int
		var parameterCode string
		if err := rows.Scan(&productID, &parameterCode); err != nil {
			return nil, fmt.Errorf("scan missing required product option value: %w", err)
		}
		result[productID] = append(result[productID], parameterCode)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate missing required product option values: %w", err)
	}

	return result, nil
}

func uniquePositiveIDs(values []int, field string) ([]int, error) {
	result := make([]int, 0, len(values))
	seen := make(map[int]struct{}, len(values))
	for _, value := range values {
		if value <= 0 {
			return nil, webapp.BadRequest(field+" must contain positive identifiers", map[string]any{
				"value": value,
			})
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result, nil
}

func sortedSetIDs(values map[int]struct{}) []int {
	result := make([]int, 0, len(values))
	for value := range values {
		result = append(result, value)
	}
	sort.Ints(result)
	return result
}

func stringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func intValue(value *int) int {
	if value == nil {
		return 0
	}
	return *value
}

func boolValue(value *bool) bool {
	return value != nil && *value
}
