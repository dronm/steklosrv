package services

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/dronm/ds/v4"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

type vehicleGroupGlassSummaryProductRow struct {
	ProductClassCode string
	ClassSortOrder   int
	BindingID        int
	LineNum          int
	ProductID        int
	Eurocode         *string
	Acoustic         bool
	Athermal         bool
	SolarControl     bool
	Projection       bool
	SunStrip         *string
	Steering         *string
	RainSensor       bool
	LightSensor      bool
	HumiditySensor   bool
	Camera           bool
	CameraCount      *int
	CameraHeat       bool
	WiperHeat        bool
	FullHeatWire     bool
	FullHeatFilm     bool
	Antenna          bool
	EraAntenna       bool
	GPSAntenna       bool
	TVAntenna        bool
	Brand            string
	ArticleNum       string
}

type vehicleGroupGlassSummaryRowBuilder struct {
	row          models.VehicleGroupGlassSummaryRow
	eurocodes    []string
	eurocodeSeen map[string]struct{}
	productSeen  map[int]struct{}
	bindingSeen  map[int]struct{}
}

func (s *VehicleGroupGlassService) Summary(
	ctx context.Context,
	request models.VehicleGroupGlassVariantSummaryRequest,
) (*models.VehicleGroupGlassVariantSummary, error) {
	if err := s.requireSessionAndDB(); err != nil {
		return nil, err
	}
	if request.VehicleGroupID <= 0 || request.VehicleGroupVariantID <= 0 {
		return nil, webapp.BadRequest("vehicle group and subgroup ids are required", nil)
	}

	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, fmt.Errorf("get primary connection for vehicle group glass summary: %w", err)
	}
	defer s.DB.Release(poolConn, connID)

	tx, err := poolConn.Conn().Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin vehicle group glass summary: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := validateVehicleGroupSummaryVariant(
		ctx,
		tx,
		request.VehicleGroupID,
		request.VehicleGroupVariantID,
	); err != nil {
		return nil, err
	}

	columns, err := loadVehicleGroupGlassSummaryColumns(ctx, tx)
	if err != nil {
		return nil, err
	}
	annotations, err := loadVehicleGroupGlassSummaryAnnotations(
		ctx,
		tx,
		request.VehicleGroupVariantID,
		columns,
	)
	if err != nil {
		return nil, err
	}
	rows, err := loadVehicleGroupGlassSummaryRows(
		ctx,
		tx,
		request.VehicleGroupID,
		request.VehicleGroupVariantID,
	)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit vehicle group glass summary read: %w", err)
	}

	return &models.VehicleGroupGlassVariantSummary{
		VehicleGroupID:        request.VehicleGroupID,
		VehicleGroupVariantID: request.VehicleGroupVariantID,
		Columns:               columns,
		Rows:                  rows,
		Annotations:           annotations,
	}, nil
}

func (s *VehicleGroupGlassService) SaveSummaryAnnotations(
	ctx context.Context,
	request models.VehicleGroupGlassSummaryAnnotationsRequest,
) (*models.VehicleGroupGlassVariantSummary, error) {
	if err := s.requireSessionAndDB(); err != nil {
		return nil, err
	}
	if request.VehicleGroupID <= 0 || request.VehicleGroupVariantID <= 0 {
		return nil, webapp.BadRequest("vehicle group and subgroup ids are required", nil)
	}

	userID, err := loggedUserID(s.Session)
	if err != nil {
		return nil, err
	}

	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, fmt.Errorf("get primary connection for subgroup summary annotations: %w", err)
	}
	defer s.DB.Release(poolConn, connID)

	tx, err := poolConn.Conn().Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin subgroup summary annotation update: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(
		ctx,
		"SELECT pg_advisory_xact_lock($1::integer, $2::integer)",
		vehicleGroupGlassAdvisoryLockNamespace,
		request.VehicleGroupID,
	); err != nil {
		return nil, fmt.Errorf("lock vehicle group %d summary annotations: %w", request.VehicleGroupID, err)
	}

	if err := validateVehicleGroupSummaryVariant(
		ctx,
		tx,
		request.VehicleGroupID,
		request.VehicleGroupVariantID,
	); err != nil {
		return nil, err
	}

	validColumns, err := loadConditionableVehicleGroupGlassSummaryColumns(ctx, tx)
	if err != nil {
		return nil, err
	}

	items := make(map[string]models.VehicleGroupGlassSummaryAnnotationInput, len(request.Input.Items))
	for _, item := range request.Input.Items {
		columnCode := strings.TrimSpace(item.ColumnCode)
		if columnCode == "" {
			return nil, webapp.BadRequest("summary annotation column_code is required", nil)
		}
		if _, ok := validColumns[columnCode]; !ok {
			return nil, webapp.BadRequest(
				"summary column cannot have annotations",
				map[string]any{"column_code": columnCode},
			)
		}
		item.ColumnCode = columnCode
		item.Condition = strings.TrimSpace(item.Condition)
		item.Differences = strings.TrimSpace(item.Differences)
		item.Features = strings.TrimSpace(item.Features)
		items[columnCode] = item
	}

	if _, err := tx.Exec(ctx, `
		DELETE FROM public.vehicle_group_variant_glass_summary_annotations
		WHERE vehicle_group_variant_id = $1
	`, request.VehicleGroupVariantID); err != nil {
		return nil, fmt.Errorf("replace subgroup summary annotations: %w", err)
	}

	codes := make([]string, 0, len(items))
	for code := range items {
		codes = append(codes, code)
	}
	sort.Slice(codes, func(left, right int) bool {
		return validColumns[codes[left]] < validColumns[codes[right]]
	})
	for _, code := range codes {
		item := items[code]
		if _, err := tx.Exec(ctx, `
			INSERT INTO public.vehicle_group_variant_glass_summary_annotations (
				vehicle_group_variant_id,
				column_code,
				condition_text,
				differences_text,
				features_text,
				created_by,
				updated_by
			)
			VALUES (
				$1,
				$2,
				NULLIF($3, ''),
				NULLIF($4, ''),
				NULLIF($5, ''),
				$6,
				$6
			)
		`,
			request.VehicleGroupVariantID,
			code,
			item.Condition,
			item.Differences,
			item.Features,
			userID,
		); err != nil {
			return nil, fmt.Errorf("insert subgroup summary annotation %s: %w", code, err)
		}
	}

	if err := syncProductOffersForVehicleGroupInTx(ctx, tx, request.VehicleGroupID); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit subgroup summary annotations: %w", err)
	}

	return s.Summary(ctx, models.VehicleGroupGlassVariantSummaryRequest{
		VehicleGroupID:        request.VehicleGroupID,
		VehicleGroupVariantID: request.VehicleGroupVariantID,
	})
}

func (s *VehicleGroupGlassService) RemoveSummaryClass(
	ctx context.Context,
	request models.VehicleGroupGlassRemoveSummaryClassRequest,
) (*models.VehicleGroupGlassRemoveSummaryClassResult, error) {
	if err := s.requireSessionAndDB(); err != nil {
		return nil, err
	}
	request.ProductClassCode = strings.TrimSpace(request.ProductClassCode)
	if request.VehicleGroupID <= 0 || request.VehicleGroupVariantID <= 0 || request.ProductClassCode == "" {
		return nil, webapp.BadRequest("vehicle group, subgroup, and product class are required", nil)
	}

	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, fmt.Errorf("get primary connection for subgroup class removal: %w", err)
	}
	defer s.DB.Release(poolConn, connID)

	tx, err := poolConn.Conn().Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin subgroup class removal: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(
		ctx,
		"SELECT pg_advisory_xact_lock($1::integer, $2::integer)",
		vehicleGroupGlassAdvisoryLockNamespace,
		request.VehicleGroupID,
	); err != nil {
		return nil, fmt.Errorf("lock vehicle group %d subgroup removal: %w", request.VehicleGroupID, err)
	}

	if err := validateVehicleGroupSummaryVariant(
		ctx,
		tx,
		request.VehicleGroupID,
		request.VehicleGroupVariantID,
	); err != nil {
		return nil, err
	}

	var classExists bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM public.product_classes
			WHERE code = $1
		)
	`, request.ProductClassCode).Scan(&classExists); err != nil {
		return nil, fmt.Errorf("validate product class %s: %w", request.ProductClassCode, err)
	}
	if !classExists {
		return nil, webapp.NotFound(
			"product class not found",
			map[string]any{"code": request.ProductClassCode},
		)
	}

	rows, err := tx.Query(ctx, `
		SELECT
			binding.id,
			binding.product_id
		FROM public.product_vehicle_groups AS binding
		JOIN public.products AS product
			ON product.id = binding.product_id
		WHERE binding.vehicle_group_id = $1
			AND EXISTS (
				SELECT 1
				FROM jsonb_array_elements(
					CASE
						WHEN jsonb_typeof(product.product_class) = 'array' THEN product.product_class
						ELSE '[]'::jsonb
					END
				) AS class_item(value)
				WHERE class_item.value->>'code' = $3
					AND class_item.value->>'is_selected' = 'true'
			)
			AND (
				EXISTS (
					SELECT 1
					FROM public.product_vehicle_group_variants AS effective_variant
					WHERE effective_variant.product_vehicle_group_id = binding.id
						AND effective_variant.vehicle_group_variant_id = $2
				)
				OR EXISTS (
					SELECT 1
					FROM public.product_vehicle_group_bodies AS effective_body
					JOIN public.vehicle_group_bodies AS body
						ON body.id = effective_body.vehicle_group_body_id
					WHERE effective_body.product_vehicle_group_id = binding.id
						AND body.vehicle_group_variant_id = $2
				)
			)
		ORDER BY binding.id
		FOR UPDATE OF binding
	`, request.VehicleGroupID, request.VehicleGroupVariantID, request.ProductClassCode)
	if err != nil {
		return nil, fmt.Errorf("select subgroup class product bindings: %w", err)
	}

	bindingIDs := make([]int, 0)
	productIDs := make([]int, 0)
	for rows.Next() {
		var bindingID int
		var productID int
		if err := rows.Scan(&bindingID, &productID); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan subgroup class product binding: %w", err)
		}
		bindingIDs = append(bindingIDs, bindingID)
		productIDs = append(productIDs, productID)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("iterate subgroup class product bindings: %w", err)
	}
	rows.Close()

	if len(bindingIDs) == 0 {
		return nil, webapp.NotFound(
			"no distributed products of this class belong to the subgroup",
			map[string]any{
				"vehicle_group_variant_id": request.VehicleGroupVariantID,
				"product_class_code":       request.ProductClassCode,
			},
		)
	}

	if _, err := tx.Exec(ctx, `
		DELETE FROM public.product_vehicle_group_variants
		WHERE product_vehicle_group_id = ANY($1::integer[])
			AND vehicle_group_variant_id = $2
	`, bindingIDs, request.VehicleGroupVariantID); err != nil {
		return nil, fmt.Errorf("remove subgroup variant applicability: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		DELETE FROM public.product_vehicle_group_bodies AS effective_body
		USING public.vehicle_group_bodies AS body
		WHERE effective_body.product_vehicle_group_id = ANY($1::integer[])
			AND body.id = effective_body.vehicle_group_body_id
			AND body.vehicle_group_variant_id = $2
	`, bindingIDs, request.VehicleGroupVariantID); err != nil {
		return nil, fmt.Errorf("remove subgroup body applicability: %w", err)
	}

	unboundProductIDs := make([]int, 0)
	deletedRows, err := tx.Query(ctx, `
		DELETE FROM public.product_vehicle_groups AS binding
		WHERE binding.id = ANY($1::integer[])
			AND NOT EXISTS (
				SELECT 1
				FROM public.product_vehicle_group_variants AS effective_variant
				WHERE effective_variant.product_vehicle_group_id = binding.id
			)
			AND NOT EXISTS (
				SELECT 1
				FROM public.product_vehicle_group_bodies AS effective_body
				WHERE effective_body.product_vehicle_group_id = binding.id
			)
		RETURNING binding.product_id
	`, bindingIDs)
	if err != nil {
		return nil, fmt.Errorf("delete bindings without remaining applicability: %w", err)
	}
	for deletedRows.Next() {
		var productID int
		if err := deletedRows.Scan(&productID); err != nil {
			deletedRows.Close()
			return nil, fmt.Errorf("scan fully unbound product: %w", err)
		}
		unboundProductIDs = append(unboundProductIDs, productID)
	}
	if err := deletedRows.Err(); err != nil {
		deletedRows.Close()
		return nil, fmt.Errorf("iterate fully unbound products: %w", err)
	}
	deletedRows.Close()

	if err := syncProductOffersForBindingIDs(ctx, tx, bindingIDs); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit subgroup class removal: %w", err)
	}

	sort.Ints(bindingIDs)
	sort.Ints(productIDs)
	sort.Ints(unboundProductIDs)

	return &models.VehicleGroupGlassRemoveSummaryClassResult{
		VehicleGroupID:        request.VehicleGroupID,
		VehicleGroupVariantID: request.VehicleGroupVariantID,
		ProductClassCode:      request.ProductClassCode,
		AffectedBindingIDs:    bindingIDs,
		AffectedProductIDs:    productIDs,
		UnboundProductIDs:     unboundProductIDs,
	}, nil
}

func validateVehicleGroupSummaryVariant(
	ctx context.Context,
	queryer ds.Tx,
	vehicleGroupID int,
	variantID int,
) error {
	var exists bool
	if err := queryer.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM public.vehicle_group_variants
			WHERE id = $2
				AND vehicle_group_id = $1
		)
	`, vehicleGroupID, variantID).Scan(&exists); err != nil {
		return fmt.Errorf("validate vehicle group subgroup %d: %w", variantID, err)
	}
	if !exists {
		return webapp.NotFound(
			"vehicle group subgroup not found",
			map[string]any{
				"vehicle_group_id":         vehicleGroupID,
				"vehicle_group_variant_id": variantID,
			},
		)
	}
	return nil
}

func loadVehicleGroupGlassSummaryColumns(
	ctx context.Context,
	queryer ds.Tx,
) ([]models.VehicleGroupGlassSummaryColumn, error) {
	rows, err := queryer.Query(ctx, `
		SELECT code, label, sort_order, is_conditionable
		FROM public.vehicle_group_glass_summary_columns
		ORDER BY sort_order, code
	`)
	if err != nil {
		return nil, fmt.Errorf("select vehicle group glass summary columns: %w", err)
	}
	defer rows.Close()

	result := make([]models.VehicleGroupGlassSummaryColumn, 0)
	for rows.Next() {
		var column models.VehicleGroupGlassSummaryColumn
		if err := rows.Scan(
			&column.Code,
			&column.Label,
			&column.SortOrder,
			&column.IsConditionable,
		); err != nil {
			return nil, fmt.Errorf("scan vehicle group glass summary column: %w", err)
		}
		result = append(result, column)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate vehicle group glass summary columns: %w", err)
	}
	return result, nil
}

func loadConditionableVehicleGroupGlassSummaryColumns(
	ctx context.Context,
	queryer ds.Tx,
) (map[string]int, error) {
	rows, err := queryer.Query(ctx, `
		SELECT code, sort_order
		FROM public.vehicle_group_glass_summary_columns
		WHERE is_conditionable
		ORDER BY sort_order, code
	`)
	if err != nil {
		return nil, fmt.Errorf("select conditionable subgroup summary columns: %w", err)
	}
	defer rows.Close()

	result := make(map[string]int)
	for rows.Next() {
		var code string
		var sortOrder int
		if err := rows.Scan(&code, &sortOrder); err != nil {
			return nil, fmt.Errorf("scan conditionable subgroup summary column: %w", err)
		}
		result[code] = sortOrder
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate conditionable subgroup summary columns: %w", err)
	}
	return result, nil
}

func loadVehicleGroupGlassSummaryAnnotations(
	ctx context.Context,
	queryer ds.Tx,
	variantID int,
	columns []models.VehicleGroupGlassSummaryColumn,
) ([]models.VehicleGroupGlassSummaryAnnotation, error) {
	rows, err := queryer.Query(ctx, `
		SELECT
			annotation.column_code,
			COALESCE(annotation.condition_text, ''),
			COALESCE(annotation.differences_text, ''),
			COALESCE(annotation.features_text, '')
		FROM public.vehicle_group_variant_glass_summary_annotations AS annotation
		JOIN public.vehicle_group_glass_summary_columns AS summary_column
			ON summary_column.code = annotation.column_code
		WHERE annotation.vehicle_group_variant_id = $1
		ORDER BY summary_column.sort_order, summary_column.code
	`, variantID)
	if err != nil {
		return nil, fmt.Errorf("select subgroup summary annotations: %w", err)
	}
	defer rows.Close()

	labels := make(map[string]string, len(columns))
	for _, column := range columns {
		labels[column.Code] = column.Label
	}

	result := make([]models.VehicleGroupGlassSummaryAnnotation, 0)
	for rows.Next() {
		var annotation models.VehicleGroupGlassSummaryAnnotation
		if err := rows.Scan(
			&annotation.ColumnCode,
			&annotation.Condition,
			&annotation.Differences,
			&annotation.Features,
		); err != nil {
			return nil, fmt.Errorf("scan subgroup summary annotation: %w", err)
		}
		annotation.Label = labels[annotation.ColumnCode]
		result = append(result, annotation)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate subgroup summary annotations: %w", err)
	}
	return result, nil
}

func loadVehicleGroupGlassSummaryRows(
	ctx context.Context,
	queryer ds.Tx,
	vehicleGroupID int,
	variantID int,
) ([]models.VehicleGroupGlassSummaryRow, error) {
	rows, err := queryer.Query(ctx, `
		WITH applicable_binding AS (
			SELECT DISTINCT
				binding.id,
				binding.line_num,
				binding.product_id
			FROM public.product_vehicle_groups AS binding
			WHERE binding.vehicle_group_id = $1
				AND (
					EXISTS (
						SELECT 1
						FROM public.product_vehicle_group_variants AS effective_variant
						WHERE effective_variant.product_vehicle_group_id = binding.id
							AND effective_variant.vehicle_group_variant_id = $2
					)
					OR EXISTS (
						SELECT 1
						FROM public.product_vehicle_group_bodies AS effective_body
						JOIN public.vehicle_group_bodies AS body
							ON body.id = effective_body.vehicle_group_body_id
						WHERE effective_body.product_vehicle_group_id = binding.id
							AND body.vehicle_group_variant_id = $2
					)
				)
		)
		SELECT
			product_class.code,
			product_class.summary_sort_order,
			binding.id,
			binding.line_num,
			product.id,
			product.eurocode,
			'acoustic'::public.glass_property = ANY(product.glass_property),
			'athermal'::public.glass_property = ANY(product.glass_property),
			'solar_control'::public.glass_property = ANY(product.glass_property),
			'hud'::public.glass_property = ANY(product.glass_property),
			sun_strip.name_short,
			product.vehicle_steering_position_code,
			COALESCE(feature.rain_sensor, false),
			COALESCE(feature.light_sensor, false),
			COALESCE(feature.humidity_sensor, false),
			COALESCE(feature.adas_camera, false),
			camera_count.integer_value,
			COALESCE(feature.camera_heat, false),
			COALESCE(feature.wiper_heat, false),
			COALESCE(feature.full_heat_wire, false),
			COALESCE(feature.full_heat_film, false),
			COALESCE(feature.antenna, false),
			COALESCE(feature.era_glonass_antenna, false),
			COALESCE(feature.gps_antenna, false),
			COALESCE(feature.tv_antenna, false),
			COALESCE(NULLIF(btrim(product_brand.name), ''), '-'),
			product.article_num
		FROM applicable_binding AS binding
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
		LEFT JOIN public.product_brands AS product_brand
			ON product_brand.id = product.product_brand_id
		LEFT JOIN public.sun_strip_colors AS sun_strip
			ON sun_strip.id = product.sun_strip_color_id
		LEFT JOIN LATERAL (
			SELECT
				bool_or(feature_item.value->>'glass_feature_code' = 'rain_sensor') AS rain_sensor,
				bool_or(feature_item.value->>'glass_feature_code' = 'light_sensor') AS light_sensor,
				bool_or(feature_item.value->>'glass_feature_code' = 'humidity_sensor') AS humidity_sensor,
				bool_or(feature_item.value->>'glass_feature_code' = 'adas_camera') AS adas_camera,
				bool_or(feature_item.value->>'glass_feature_code' = 'camera_heat') AS camera_heat,
				bool_or(feature_item.value->>'glass_feature_code' = 'wiper_heat') AS wiper_heat,
				bool_or(feature_item.value->>'glass_feature_code' = 'full_heat_wire') AS full_heat_wire,
				bool_or(feature_item.value->>'glass_feature_code' = 'full_heat_film') AS full_heat_film,
				bool_or(feature_item.value->>'glass_feature_code' = 'antenna') AS antenna,
				bool_or(feature_item.value->>'glass_feature_code' = 'era_glonass_antenna') AS era_glonass_antenna,
				bool_or(feature_item.value->>'glass_feature_code' = 'gps_antenna') AS gps_antenna,
				bool_or(feature_item.value->>'glass_feature_code' = 'tv_antenna') AS tv_antenna
			FROM jsonb_array_elements(
				CASE
					WHEN jsonb_typeof(product.features) = 'array' THEN product.features
					ELSE '[]'::jsonb
				END
			) AS feature_item(value)
			WHERE COALESCE(feature_item.value->'value', 'true'::jsonb) <> 'false'::jsonb
		) AS feature ON true
		LEFT JOIN LATERAL (
			SELECT parameter_value.integer_value
			FROM public.product_feature_parameter_values AS parameter_value
			WHERE parameter_value.product_id = product.id
				AND parameter_value.parameter_code = 'camera_count'
				AND parameter_value.integer_value IS NOT NULL
			ORDER BY parameter_value.line_num, parameter_value.id
			LIMIT 1
		) AS camera_count ON true
		WHERE class_item.value->>'is_selected' = 'true'
		ORDER BY
			product_class.summary_sort_order,
			product_class.code,
			binding.line_num,
			product.id
	`, vehicleGroupID, variantID)
	if err != nil {
		return nil, fmt.Errorf("select subgroup distributed-product summary: %w", err)
	}
	defer rows.Close()

	builders := make([]*vehicleGroupGlassSummaryRowBuilder, 0)
	builderByClass := make(map[string]*vehicleGroupGlassSummaryRowBuilder)
	for rows.Next() {
		var item vehicleGroupGlassSummaryProductRow
		if err := rows.Scan(
			&item.ProductClassCode,
			&item.ClassSortOrder,
			&item.BindingID,
			&item.LineNum,
			&item.ProductID,
			&item.Eurocode,
			&item.Acoustic,
			&item.Athermal,
			&item.SolarControl,
			&item.Projection,
			&item.SunStrip,
			&item.Steering,
			&item.RainSensor,
			&item.LightSensor,
			&item.HumiditySensor,
			&item.Camera,
			&item.CameraCount,
			&item.CameraHeat,
			&item.WiperHeat,
			&item.FullHeatWire,
			&item.FullHeatFilm,
			&item.Antenna,
			&item.EraAntenna,
			&item.GPSAntenna,
			&item.TVAntenna,
			&item.Brand,
			&item.ArticleNum,
		); err != nil {
			return nil, fmt.Errorf("scan subgroup distributed-product summary: %w", err)
		}

		builder, exists := builderByClass[item.ProductClassCode]
		if !exists {
			builder = newVehicleGroupGlassSummaryRowBuilder(item)
			builderByClass[item.ProductClassCode] = builder
			builders = append(builders, builder)
		}
		builder.add(item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate subgroup distributed-product summary: %w", err)
	}

	result := make([]models.VehicleGroupGlassSummaryRow, 0, len(builders))
	for _, builder := range builders {
		builder.row.Cells["eurocode"] = strings.Join(builder.eurocodes, ", ")
		if builder.row.Cells["eurocode"] == "" {
			builder.row.Cells["eurocode"] = "-"
		}
		result = append(result, builder.row)
	}
	return result, nil
}

func newVehicleGroupGlassSummaryRowBuilder(
	item vehicleGroupGlassSummaryProductRow,
) *vehicleGroupGlassSummaryRowBuilder {
	return &vehicleGroupGlassSummaryRowBuilder{
		row: models.VehicleGroupGlassSummaryRow{
			ProductClassCode:        item.ProductClassCode,
			ProductIDs:              make([]int, 0),
			BindingIDs:              make([]int, 0),
			RepresentativeProductID: item.ProductID,
			Cells:                   summaryCells(item),
		},
		eurocodes:    make([]string, 0),
		eurocodeSeen: make(map[string]struct{}),
		productSeen:  make(map[int]struct{}),
		bindingSeen:  make(map[int]struct{}),
	}
}

func (b *vehicleGroupGlassSummaryRowBuilder) add(item vehicleGroupGlassSummaryProductRow) {
	if _, exists := b.productSeen[item.ProductID]; !exists {
		b.productSeen[item.ProductID] = struct{}{}
		b.row.ProductIDs = append(b.row.ProductIDs, item.ProductID)
	}
	if _, exists := b.bindingSeen[item.BindingID]; !exists {
		b.bindingSeen[item.BindingID] = struct{}{}
		b.row.BindingIDs = append(b.row.BindingIDs, item.BindingID)
	}
	if item.Eurocode == nil {
		return
	}
	eurocode := strings.TrimSpace(*item.Eurocode)
	if eurocode == "" {
		return
	}
	key := strings.ToUpper(eurocode)
	if _, exists := b.eurocodeSeen[key]; exists {
		return
	}
	b.eurocodeSeen[key] = struct{}{}
	b.eurocodes = append(b.eurocodes, eurocode)
}

func summaryCells(item vehicleGroupGlassSummaryProductRow) map[string]string {
	return map[string]string{
		"product_class":     item.ProductClassCode,
		"eurocode":          "-",
		"acoustic":          plusMinus(item.Acoustic),
		"protection":        protectionSummary(item.Athermal, item.SolarControl),
		"projection":        plusMinus(item.Projection),
		"sun_strip":         pointerSummary(item.SunStrip),
		"steering":          steeringSummary(item.Steering),
		"rain_light_sensor": rainLightSensorSummary(item.RainSensor, item.LightSensor),
		"humidity_sensor":   plusMinus(item.HumiditySensor),
		"camera_count":      cameraCountSummary(item.Camera, item.CameraCount),
		"camera_heat":       plusMinus(item.CameraHeat),
		"wiper_heat":        plusMinus(item.WiperHeat),
		"full_heat":         fullHeatSummary(item.FullHeatFilm, item.FullHeatWire),
		"antennas":          antennaSummary(item),
		"brand":             nonEmptySummary(item.Brand),
		"article_num":       nonEmptySummary(item.ArticleNum),
	}
}

func plusMinus(value bool) string {
	if value {
		return "+"
	}
	return "-"
}

func protectionSummary(athermal bool, solarControl bool) string {
	values := make([]string, 0, 2)
	if athermal {
		values = append(values, "атерм.")
	}
	if solarControl {
		values = append(values, "детерм.")
	}
	if len(values) == 0 {
		return "-"
	}
	return strings.Join(values, ", ")
}

func pointerSummary(value *string) string {
	if value == nil {
		return "-"
	}
	return nonEmptySummary(*value)
}

func nonEmptySummary(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "-"
	}
	return value
}

func steeringSummary(value *string) string {
	if value == nil {
		return "-"
	}
	switch strings.ToUpper(strings.TrimSpace(*value)) {
	case "L":
		return "LHD"
	case "R":
		return "RHD"
	default:
		return "-"
	}
}

func rainLightSensorSummary(rainSensor bool, lightSensor bool) string {
	switch {
	case rainSensor && lightSensor:
		return "+ ДС"
	case rainSensor:
		return "+"
	case lightSensor:
		return "ДС"
	default:
		return "-"
	}
}

func cameraCountSummary(camera bool, count *int) string {
	if !camera {
		return "-"
	}
	if count == nil {
		return "?"
	}
	return strconv.Itoa(*count)
}

func fullHeatSummary(film bool, wire bool) string {
	values := make([]string, 0, 2)
	if film {
		values = append(values, "покрытие")
	}
	if wire {
		values = append(values, "нити")
	}
	if len(values) == 0 {
		return "-"
	}
	return strings.Join(values, ", ")
}

func antennaSummary(item vehicleGroupGlassSummaryProductRow) string {
	values := make([]string, 0, 4)
	if item.Antenna {
		values = append(values, "антенна")
	}
	if item.EraAntenna {
		values = append(values, "ЭРА")
	}
	if item.GPSAntenna {
		values = append(values, "GPS")
	}
	if item.TVAntenna {
		values = append(values, "TV")
	}
	if len(values) == 0 {
		return "-"
	}
	return strings.Join(values, ", ")
}
