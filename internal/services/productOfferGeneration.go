package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/dronm/ds/v4"
	"github.com/dronm/steklomarket/internal/cardgen"
)

type productOfferTemplateRevision struct {
	templateID      int
	revision        int64
	marketplaceCode string
	snapshot        cardgen.TemplateSnapshot
}

type productOfferVehicleApplicability struct {
	Compact    []string
	Details    []string
	VariantIDs []int
	BrandNames []string
}

func generateProductOfferDraftsForBindingIDs(
	ctx context.Context,
	tx ds.Tx,
	bindingIDs []int,
) (int, error) {
	if len(bindingIDs) == 0 {
		return 0, nil
	}

	rows, err := tx.Query(ctx, `
		SELECT offer.id
		FROM public.product_offers AS offer
		WHERE offer.product_vehicle_group_id = ANY($1::integer[])
		ORDER BY offer.id
		FOR UPDATE
	`, bindingIDs)
	if err != nil {
		return 0, fmt.Errorf("select product offers for marketplace generation: %w", err)
	}

	offerIDs := make([]int, 0, len(bindingIDs))
	for rows.Next() {
		var offerID int
		if err := rows.Scan(&offerID); err != nil {
			rows.Close()
			return 0, fmt.Errorf("scan product offer for marketplace generation: %w", err)
		}
		offerIDs = append(offerIDs, offerID)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return 0, fmt.Errorf("iterate product offers for marketplace generation: %w", err)
	}
	rows.Close()

	draftCount := 0
	for _, offerID := range offerIDs {
		generated, err := generateProductOfferDrafts(ctx, tx, offerID)
		if err != nil {
			return draftCount, fmt.Errorf("generate marketplace drafts for product offer %d: %w", offerID, err)
		}
		draftCount += generated
	}

	return draftCount, nil
}

func generateProductOfferDrafts(
	ctx context.Context,
	tx ds.Tx,
	offerID int,
) (int, error) {
	if _, err := tx.Exec(ctx, `
		UPDATE public.product_offers
		SET
			generation_state = 'processing',
			generation_error = NULL,
			generation_attempts = generation_attempts + 1
		WHERE id = $1
	`, offerID); err != nil {
		return 0, fmt.Errorf("mark product offer as processing: %w", err)
	}

	input, err := loadProductOfferGenerationInput(ctx, tx, offerID)
	if err != nil {
		return 0, err
	}
	templates, err := loadProductOfferTemplateRevisions(ctx, tx, input.ProductKindID)
	if err != nil {
		return 0, err
	}

	if _, err := tx.Exec(ctx, `
		UPDATE public.product_offer_marketplace_drafts
		SET is_current = false
		WHERE product_offer_id = $1
			AND is_current
	`, offerID); err != nil {
		return 0, fmt.Errorf("retire previous marketplace drafts: %w", err)
	}

	engine := cardgen.NewEngine()
	for _, template := range templates {
		output, err := engine.Render(template.snapshot, input)
		if err != nil {
			return 0, fmt.Errorf(
				"render template %d revision %d: %w",
				template.templateID,
				template.revision,
				err,
			)
		}

		if _, err := tx.Exec(ctx, `
			INSERT INTO public.product_offer_marketplace_drafts (
				product_offer_id,
				card_template_id,
				card_template_revision,
				marketplace_code,
				title,
				description,
				is_current
			)
			VALUES ($1, $2, $3, $4, $5, $6, true)
			ON CONFLICT (
				product_offer_id,
				card_template_id,
				card_template_revision
			) DO UPDATE
			SET
				marketplace_code = EXCLUDED.marketplace_code,
				title = EXCLUDED.title,
				description = EXCLUDED.description,
				is_current = true,
				updated_at = now()
		`,
			offerID,
			template.templateID,
			template.revision,
			template.marketplaceCode,
			output.Title,
			output.Description,
		); err != nil {
			return 0, fmt.Errorf("store marketplace draft: %w", err)
		}
	}

	if _, err := tx.Exec(ctx, `
		UPDATE public.product_offers
		SET
			generation_state = 'ready',
			generation_error = NULL,
			generated_at = now()
		WHERE id = $1
	`, offerID); err != nil {
		return 0, fmt.Errorf("mark product offer as generated: %w", err)
	}

	return len(templates), nil
}

func loadProductOfferTemplateRevisions(
	ctx context.Context,
	tx ds.Tx,
	productKindID int,
) ([]productOfferTemplateRevision, error) {
	rows, err := tx.Query(ctx, `
		SELECT
			template.id,
			template.revision,
			template.marketplace_code,
			revision.snapshot
		FROM public.card_templates AS template
		JOIN public.card_template_revisions AS revision
			ON revision.card_template_id = template.id
			AND revision.revision = template.revision
		WHERE template.is_active
			AND template.marketplace_code IS NOT NULL
			AND (
				template.product_kind_id IS NULL
				OR template.product_kind_id = $1
			)
		ORDER BY template.marketplace_code, template.id
	`, productKindID)
	if err != nil {
		return nil, fmt.Errorf("select active card template revisions: %w", err)
	}
	defer rows.Close()

	result := make([]productOfferTemplateRevision, 0)
	for rows.Next() {
		var item productOfferTemplateRevision
		var snapshotJSON []byte
		if err := rows.Scan(
			&item.templateID,
			&item.revision,
			&item.marketplaceCode,
			&snapshotJSON,
		); err != nil {
			return nil, fmt.Errorf("scan active card template revision: %w", err)
		}
		if err := json.Unmarshal(snapshotJSON, &item.snapshot); err != nil {
			return nil, fmt.Errorf(
				"decode card template %d revision %d: %w",
				item.templateID,
				item.revision,
				err,
			)
		}
		result = append(result, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate active card template revisions: %w", err)
	}

	return result, nil
}

func loadProductOfferGenerationInput(
	ctx context.Context,
	tx ds.Tx,
	offerID int,
) (cardgen.Input, error) {
	input, err := loadProductOfferGenerationBaseInput(ctx, tx, offerID)
	if err != nil {
		return input, err
	}
	applicability, err := loadProductOfferVehicleApplicability(ctx, tx, offerID)
	if err != nil {
		return input, err
	}
	input.VehicleApplicability = applicability.Compact
	input.VehicleApplicabilityDetails = applicability.Details
	input.VehicleBrandNames = applicability.BrandNames
	input.ApplicabilityAnnotations, err = loadProductOfferApplicabilityAnnotations(ctx, tx, applicability.VariantIDs)
	if err != nil {
		return input, err
	}
	return input, nil
}

// Site previews reuse product normalization without the older marketplace
// applicability expansion. Their fitment is supplied by exact Photos targets.
func loadProductOfferGenerationBaseInput(
	ctx context.Context,
	tx ds.Tx,
	offerID int,
) (cardgen.Input, error) {
	var input cardgen.Input
	var featuresJSON []byte
	var propertiesJSON []byte
	var productClassesJSON []byte

	err := tx.QueryRow(ctx, `
		SELECT
			offer.id,
			product.id,
			product.product_kind_id,
			offer.seller_article_num,
			product.article_num,
			COALESCE(product.eurocode, ''),
			COALESCE(product.eurocode_glass_type_code, ''),
			brand.code,
			brand.name,
			COALESCE(producer.marketplace_label, ''),
			COALESCE(country.name, ''),
			COALESCE(producer.description, brand.production_company, ''),
			COALESCE(brand.brand_group_id, 0),
			CASE
				WHEN jsonb_typeof(COALESCE(product.product_class, '[]'::jsonb)) = 'array'
					THEN product.product_class
				ELSE '[]'::jsonb
			END,
			CASE
				WHEN jsonb_typeof(COALESCE(product.features, '[]'::jsonb)) = 'array'
					THEN product.features
				ELSE '[]'::jsonb
			END,
			to_jsonb(product.glass_property),
			COALESCE(product.glass_manufacturing_type_code, ''),
			COALESCE(manufacturing.name, ''),
			COALESCE(product.glass_mount_type_code, ''),
			COALESCE(mount.name, ''),
			product.product_width,
			product.product_height,
			product.product_weight,
			COALESCE(product.vehicle_steering_position_code, ''),
			COALESCE(color.code, ''),
			COALESCE(color.name, ''),
			COALESCE(sun_strip.name, ''),
			COALESCE(sun_strip.marketplace_name, ''),
			COALESCE(glass_change.name, ''),
			COALESCE(product.source_tech_data, ''),
			product.is_active
		FROM public.product_offers AS offer
		JOIN public.product_vehicle_groups AS binding
			ON binding.id = offer.product_vehicle_group_id
		JOIN public.products AS product
			ON product.id = binding.product_id
		JOIN public.product_brands AS brand
			ON brand.id = product.product_brand_id
		LEFT JOIN public.countries AS country
			ON country.id = brand.country_id
		LEFT JOIN LATERAL (
			SELECT item.marketplace_label, item.description
			FROM public.catalogue_items AS item
			WHERE item.group_code = 'producer'
				AND lower(btrim(item.item_code)) = lower(btrim(brand.code))
			ORDER BY item.sort_order, item.item_code
			LIMIT 1
		) AS producer ON true
		LEFT JOIN public.glass_manufacturing_types AS manufacturing
			ON manufacturing.code = product.glass_manufacturing_type_code
		LEFT JOIN public.glass_mount_types AS mount
			ON mount.code = product.glass_mount_type_code
		LEFT JOIN public.glass_colors AS color
			ON color.id = product.glass_color_id
		LEFT JOIN public.sun_strip_colors AS sun_strip
			ON sun_strip.id = product.sun_strip_color_id
		LEFT JOIN public.glass_changes AS glass_change
			ON glass_change.code = product.glass_change_code
		WHERE offer.id = $1
	`, offerID).Scan(
		&input.ProductOfferID,
		&input.ProductID,
		&input.ProductKindID,
		&input.SellerArticleNum,
		&input.ProductArticleNum,
		&input.Eurocode,
		&input.EurocodeGlassTypeCode,
		&input.Brand.Code,
		&input.Brand.Name,
		&input.Brand.DisplayName,
		&input.Brand.CountryName,
		&input.Brand.ProductionCompany,
		&input.Brand.BrandGroupID,
		&productClassesJSON,
		&featuresJSON,
		&propertiesJSON,
		&input.GlassManufacturingCode,
		&input.GlassManufacturingName,
		&input.GlassMountCode,
		&input.GlassMountName,
		&input.Width,
		&input.Height,
		&input.Weight,
		&input.SteeringPositionCode,
		&input.GlassColorCode,
		&input.GlassColorName,
		&input.SunStripColorName,
		&input.SunStripMarketplaceName,
		&input.GlassChangeName,
		&input.SourceTechData,
		&input.IsActive,
	)
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return input, fmt.Errorf("product offer %d does not exist", offerID)
		}
		return input, fmt.Errorf("load product offer generation input: %w", err)
	}

	input.Features, err = decodeProductOfferFeatures(featuresJSON)
	if err != nil {
		return input, fmt.Errorf("decode product features: %w", err)
	}

	input.Properties = make(map[string]bool)
	var properties []string
	if err := json.Unmarshal(propertiesJSON, &properties); err != nil {
		return input, fmt.Errorf("decode product glass properties: %w", err)
	}
	for _, property := range properties {
		input.Properties[property] = true
	}

	var productClasses []struct {
		Code       string `json:"code"`
		IsSelected bool   `json:"is_selected"`
	}
	if err := json.Unmarshal(productClassesJSON, &productClasses); err != nil {
		return input, fmt.Errorf("decode product classes: %w", err)
	}
	for _, productClass := range productClasses {
		if productClass.IsSelected {
			input.ProductClassCodes = append(input.ProductClassCodes, productClass.Code)
		}
	}

	input.Parameters, err = loadProductOfferParameters(ctx, tx, input.ProductID)
	if err != nil {
		return input, err
	}
	input.OriginalNumbers, err = loadProductOfferOriginalNumbers(ctx, tx, input.ProductID)
	if err != nil {
		return input, err
	}
	input.BrandArticles, err = loadProductOfferBrandArticles(ctx, tx, input.ProductID)
	if err != nil {
		return input, err
	}

	return input, nil
}

func decodeProductOfferFeatures(raw []byte) (map[string]bool, error) {
	var features []struct {
		Code  string          `json:"glass_feature_code"`
		Value json.RawMessage `json:"value"`
	}
	if err := json.Unmarshal(raw, &features); err != nil {
		return nil, err
	}

	result := make(map[string]bool)
	for _, feature := range features {
		code := strings.TrimSpace(feature.Code)
		if code == "" || strings.TrimSpace(string(feature.Value)) == "false" {
			continue
		}
		result[code] = true
	}
	return result, nil
}

func loadProductOfferParameters(
	ctx context.Context,
	tx ds.Tx,
	productID int,
) (map[string]cardgen.Parameter, error) {
	rows, err := tx.Query(ctx, `
		SELECT
			value.parameter_code,
			catalogue.code,
			catalogue.name_short,
			catalogue.name,
			catalogue.description,
			value.integer_value,
			value.boolean_value,
			value.text_value
		FROM public.product_feature_parameter_values AS value
		LEFT JOIN public.glass_feature_parameter_values AS catalogue
			ON catalogue.id = value.catalogue_value_id
		WHERE value.product_id = $1
		ORDER BY value.parameter_code, value.line_num, value.id
	`, productID)
	if err != nil {
		return nil, fmt.Errorf("select product feature parameters: %w", err)
	}
	defer rows.Close()

	result := make(map[string]cardgen.Parameter)
	for rows.Next() {
		var code string
		var catalogueCode *string
		var shortName *string
		var name *string
		var description *string
		var integerValue *int
		var booleanValue *bool
		var textValue *string
		if err := rows.Scan(
			&code,
			&catalogueCode,
			&shortName,
			&name,
			&description,
			&integerValue,
			&booleanValue,
			&textValue,
		); err != nil {
			return nil, fmt.Errorf("scan product feature parameter: %w", err)
		}

		parameter := result[code]
		if catalogueCode != nil {
			parameter.Codes = append(parameter.Codes, *catalogueCode)
		}
		if shortName != nil {
			parameter.ShortNames = append(parameter.ShortNames, *shortName)
		}
		if name != nil {
			parameter.Names = append(parameter.Names, *name)
		}
		if description != nil {
			parameter.Descriptions = append(parameter.Descriptions, *description)
		}
		parameter.Integer = integerValue
		parameter.Boolean = booleanValue
		parameter.Text = textValue
		result[code] = parameter
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate product feature parameters: %w", err)
	}

	return result, nil
}

func loadProductOfferVehicleApplicability(
	ctx context.Context,
	tx ds.Tx,
	offerID int,
) (productOfferVehicleApplicability, error) {
	var result productOfferVehicleApplicability
	rows, err := tx.Query(ctx, `
		WITH RECURSIVE
		full_scope_variants(variant_id) AS (
			SELECT effective_variant.vehicle_group_variant_id
			FROM public.product_offers AS offer
			JOIN public.product_vehicle_group_variants AS effective_variant
				ON effective_variant.product_vehicle_group_id = offer.product_vehicle_group_id
			WHERE offer.id = $1
		),
		selected_scope_bodies(body_id) AS (
			SELECT effective_body.vehicle_group_body_id
			FROM public.product_offers AS offer
			JOIN public.product_vehicle_group_bodies AS effective_body
				ON effective_body.product_vehicle_group_id = offer.product_vehicle_group_id
			WHERE offer.id = $1
		),
		seed_variants(variant_id) AS (
			SELECT variant_id
			FROM full_scope_variants

			UNION

			SELECT body.vehicle_group_variant_id
			FROM public.product_offers AS offer
			JOIN public.product_vehicle_group_bodies AS effective_body
				ON effective_body.product_vehicle_group_id = offer.product_vehicle_group_id
			JOIN public.vehicle_group_bodies AS body
				ON body.id = effective_body.vehicle_group_body_id
			WHERE offer.id = $1
		),
		connected_variants(variant_id) AS (
			SELECT variant_id
			FROM seed_variants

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
		current_group AS (
			SELECT
				binding.vehicle_group_id,
				current_vehicle_group.vehicle_model_id,
				current_model.vehicle_brand_id
			FROM public.product_offers AS offer
			JOIN public.product_vehicle_groups AS binding
				ON binding.id = offer.product_vehicle_group_id
			JOIN public.vehicle_groups AS current_vehicle_group
				ON current_vehicle_group.id = binding.vehicle_group_id
			JOIN public.vehicle_models AS current_model
				ON current_model.id = current_vehicle_group.vehicle_model_id
			WHERE offer.id = $1
		),
		applicable_variants AS (
			SELECT
				variant.*,
				CASE
					WHEN variant.vehicle_group_id = current_group.vehicle_group_id THEN 0
					ELSE 1
				END AS group_order,
				CASE
					WHEN vehicle_model.vehicle_brand_id = current_group.vehicle_brand_id THEN 0
					ELSE 1
				END AS brand_order,
				CASE
					WHEN vehicle_group.vehicle_model_id = current_group.vehicle_model_id THEN 0
					ELSE 1
				END AS model_order
			FROM connected_variants AS connected
			JOIN public.vehicle_group_variants AS variant
				ON variant.id = connected.variant_id
			JOIN public.vehicle_groups AS vehicle_group
				ON vehicle_group.id = variant.vehicle_group_id
			JOIN public.vehicle_models AS vehicle_model
				ON vehicle_model.id = vehicle_group.vehicle_model_id
			CROSS JOIN current_group
			WHERE variant.is_active
		),
		region_counts AS (
			SELECT
				variant.vehicle_group_id,
				variant.restyling_num,
				count(DISTINCT upper(btrim(variant.region_code))) FILTER (
					WHERE variant.region_code IS NOT NULL
						AND upper(btrim(variant.region_code)) NOT IN ('WD', 'WORLD', 'GLOBAL')
				)::integer AS non_world_region_count
			FROM applicable_variants AS variant
			GROUP BY variant.vehicle_group_id, variant.restyling_num
		)
		SELECT
			variant.id,
			vehicle_group.id,
			brand.name,
			COALESCE(brand.name_rus, ''),
			model.name,
			COALESCE(model.name_rus, ''),
			vehicle_group.generation_num,
			vehicle_group.generation_num_roman,
			vehicle_group.generation_code,
			variant.year_from,
			variant.year_to,
			variant.region_code,
			COALESCE(region.name, region_item.name),
			COALESCE(region.description, region_item.description, region_item.short_name),
			COALESCE(region_counts.non_world_region_count, 0),
			variant.restyling_num,
			body.id,
			COALESCE(array_to_string(body.series_codes, chr(31)), ''),
			COALESCE(array_to_string(body.index_codes, chr(31)), ''),
			body.year_from,
			body.year_to,
			body.name,
			body.vehicle_body_type_id,
			body_type.name,
			body_type.title,
			body_type.description
		FROM applicable_variants AS variant
		JOIN public.vehicle_groups AS vehicle_group
			ON vehicle_group.id = variant.vehicle_group_id
		JOIN public.vehicle_models AS model
			ON model.id = vehicle_group.vehicle_model_id
		JOIN public.vehicle_brands AS brand
			ON brand.id = model.vehicle_brand_id
		LEFT JOIN public.vehicle_regions AS region
			ON lower(btrim(region.code)) = lower(btrim(variant.region_code))
		LEFT JOIN public.catalogue_items AS region_item
			ON region_item.group_code = 'vehicle_region'
			AND lower(btrim(region_item.item_code)) = lower(btrim(variant.region_code))
		LEFT JOIN region_counts
			ON region_counts.vehicle_group_id = variant.vehicle_group_id
			AND region_counts.restyling_num = variant.restyling_num
		LEFT JOIN public.vehicle_group_bodies AS body
			ON body.vehicle_group_variant_id = variant.id
			AND body.is_active
			AND (
				variant.id NOT IN (SELECT variant_id FROM seed_variants)
				OR variant.id IN (SELECT variant_id FROM full_scope_variants)
				OR body.id IN (SELECT body_id FROM selected_scope_bodies)
			)
		LEFT JOIN public.vehicle_body_types AS body_type
			ON body_type.id = body.vehicle_body_type_id
		ORDER BY
			variant.group_order,
			variant.brand_order,
			variant.model_order,
			brand.name,
			model.name,
			vehicle_group.id,
			CASE
				WHEN variant.region_code IS NULL
					OR upper(btrim(variant.region_code)) IN ('WD', 'WORLD', 'GLOBAL')
					THEN 0
				ELSE 1
			END,
			variant.restyling_num,
			variant.year_from,
			variant.id,
			body.id NULLS LAST
	`, offerID)
	if err != nil {
		return result, fmt.Errorf("select product offer vehicle applicability: %w", err)
	}
	defer rows.Close()

	sources := make(map[int]*vehicleGroupBodyAnalogueSource)
	sourceOrder := make([]int, 0)
	for rows.Next() {
		var row vehicleGroupBodyAnalogueDBRow
		if err := rows.Scan(
			&row.SourceVariantID,
			&row.SourceVehicleGroupID,
			&row.BrandName,
			&row.BrandNameRus,
			&row.ModelName,
			&row.ModelNameRus,
			&row.GenerationNum,
			&row.GenerationNumRoman,
			&row.GenerationCode,
			&row.YearFrom,
			&row.YearTo,
			&row.RegionCode,
			&row.RegionName,
			&row.RegionDescription,
			&row.NonWorldRegionCount,
			&row.RestylingNum,
			&row.BodyID,
			&row.BodySeriesCodes,
			&row.BodyIndexCodes,
			&row.BodyYearFrom,
			&row.BodyYearTo,
			&row.BodyName,
			&row.BodyTypeID,
			&row.BodyTypeName,
			&row.BodyTypeTitle,
			&row.BodyTypeDescription,
		); err != nil {
			return result, fmt.Errorf("scan product offer vehicle applicability: %w", err)
		}

		source, exists := sources[row.SourceVariantID]
		if !exists {
			source = newVehicleGroupBodyAnalogueSource(row)
			sources[row.SourceVariantID] = source
			sourceOrder = append(sourceOrder, row.SourceVariantID)
		}
		if row.BodyID != nil && row.BodyYearFrom != nil {
			source.Bodies = append(source.Bodies, vehicleGroupBodyAnalogueBody{
				ID:                  *row.BodyID,
				SeriesCodes:         splitVehicleGroupBodyAnalogueCodes(row.BodySeriesCodes),
				IndexCodes:          splitVehicleGroupBodyAnalogueCodes(row.BodyIndexCodes),
				YearFrom:            *row.BodyYearFrom,
				YearTo:              row.BodyYearTo,
				Name:                stringValue(row.BodyName),
				BodyTypeID:          row.BodyTypeID,
				BodyTypeName:        stringValue(row.BodyTypeName),
				BodyTypeTitle:       stringValue(row.BodyTypeTitle),
				BodyTypeDescription: stringValue(row.BodyTypeDescription),
			})
		}
	}
	if err := rows.Err(); err != nil {
		return result, fmt.Errorf("iterate product offer vehicle applicability: %w", err)
	}

	orderedSources := make([]*vehicleGroupBodyAnalogueSource, 0, len(sourceOrder))
	for _, sourceID := range sourceOrder {
		orderedSources = append(orderedSources, sources[sourceID])
	}

	return buildProductOfferVehicleApplicability(orderedSources), nil
}

func buildProductOfferVehicleApplicability(
	sources []*vehicleGroupBodyAnalogueSource,
) productOfferVehicleApplicability {
	result := productOfferVehicleApplicability{
		Compact: formatProductOfferVehicleApplicability(sources),
		Details: formatProductOfferVehicleApplicabilityDetails(sources),
	}
	seenVariants := make(map[int]struct{}, len(sources))
	for _, source := range sources {
		if source == nil || source.ID <= 0 {
			continue
		}
		if _, exists := seenVariants[source.ID]; exists {
			continue
		}
		seenVariants[source.ID] = struct{}{}
		result.VariantIDs = append(result.VariantIDs, source.ID)
		result.BrandNames = append(result.BrandNames, source.BrandName)
	}
	result.BrandNames = uniqueTrimmedStrings(result.BrandNames)
	return result
}

func formatProductOfferVehicleApplicabilityDetails(
	sources []*vehicleGroupBodyAnalogueSource,
) []string {
	result := make([]string, 0)
	for _, source := range sources {
		if source == nil {
			continue
		}
		for _, body := range source.Bodies {
			result = append(result, formatVehicleGroupBodyAnalogueVehicle(source, body))
		}
	}
	return uniqueTrimmedStrings(result)
}

func loadProductOfferApplicabilityAnnotations(
	ctx context.Context,
	tx ds.Tx,
	variantIDs []int,
) ([]cardgen.ApplicabilityAnnotation, error) {
	if len(variantIDs) == 0 {
		return nil, nil
	}

	rows, err := tx.Query(ctx, `
		SELECT
			annotation.column_code,
			COALESCE(annotation.condition_text, ''),
			COALESCE(annotation.differences_text, ''),
			COALESCE(annotation.features_text, '')
		FROM public.vehicle_group_variant_glass_summary_annotations AS annotation
		JOIN public.vehicle_group_glass_summary_columns AS summary_column
			ON summary_column.code = annotation.column_code
		WHERE annotation.vehicle_group_variant_id = ANY($1::integer[])
			AND (
				NULLIF(btrim(annotation.condition_text), '') IS NOT NULL
				OR NULLIF(btrim(annotation.differences_text), '') IS NOT NULL
				OR NULLIF(btrim(annotation.features_text), '') IS NOT NULL
			)
		ORDER BY
			array_position($1::integer[], annotation.vehicle_group_variant_id),
			summary_column.sort_order,
			annotation.column_code
	`, variantIDs)
	if err != nil {
		return nil, fmt.Errorf("select product offer applicability annotations: %w", err)
	}
	defer rows.Close()

	result := make([]cardgen.ApplicabilityAnnotation, 0)
	for rows.Next() {
		var annotation cardgen.ApplicabilityAnnotation
		if err := rows.Scan(
			&annotation.ColumnCode,
			&annotation.Condition,
			&annotation.Differences,
			&annotation.Features,
		); err != nil {
			return nil, fmt.Errorf("scan product offer applicability annotation: %w", err)
		}
		result = append(result, annotation)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate product offer applicability annotations: %w", err)
	}

	return result, nil
}

type productOfferApplicabilityBaseKey struct {
	vehicleGroupID int
	restylingNum   int
}

func formatProductOfferVehicleApplicability(
	sources []*vehicleGroupBodyAnalogueSource,
) []string {
	baseOrder := make([]productOfferApplicabilityBaseKey, 0)
	baseSources := make(map[productOfferApplicabilityBaseKey][]*vehicleGroupBodyAnalogueSource)
	for _, source := range sources {
		key := productOfferApplicabilityBaseKey{
			vehicleGroupID: source.VehicleGroupID,
			restylingNum:   source.RestylingNum,
		}
		if _, exists := baseSources[key]; !exists {
			baseOrder = append(baseOrder, key)
		}
		baseSources[key] = append(baseSources[key], source)
	}

	result := make([]string, 0, len(baseOrder))
	for _, key := range baseOrder {
		groupSources := baseSources[key]
		worldSources := make([]*vehicleGroupBodyAnalogueSource, 0)
		regionOrder := make([]string, 0)
		regionSources := make(map[string][]*vehicleGroupBodyAnalogueSource)
		for _, source := range groupSources {
			if isWorldRegion(source.RegionCode) {
				worldSources = append(worldSources, source)
				continue
			}
			regionKey := strings.ToUpper(strings.TrimSpace(source.RegionCode))
			if regionKey == "" {
				regionKey = strings.ToUpper(strings.TrimSpace(source.RegionName))
			}
			if _, exists := regionSources[regionKey]; !exists {
				regionOrder = append(regionOrder, regionKey)
			}
			regionSources[regionKey] = append(regionSources[regionKey], source)
		}

		if len(regionOrder) <= 1 {
			if text := formatMergedProductOfferApplicability(groupSources, len(regionOrder)); text != "" {
				result = append(result, text)
			}
			continue
		}

		for _, regionKey := range regionOrder {
			mergedSources := append(
				append([]*vehicleGroupBodyAnalogueSource(nil), regionSources[regionKey]...),
				worldSources...,
			)
			if text := formatMergedProductOfferApplicability(mergedSources, len(regionOrder)); text != "" {
				result = append(result, text)
			}
		}
	}

	return uniqueTrimmedStrings(result)
}

func formatMergedProductOfferApplicability(
	sources []*vehicleGroupBodyAnalogueSource,
	nonWorldRegionCount int,
) string {
	if len(sources) == 0 {
		return ""
	}

	merged := *sources[0]
	merged.NonWorldRegionCount = nonWorldRegionCount
	merged.Bodies = nil
	merged.YearFrom = sources[0].YearFrom
	merged.YearTo = sources[0].YearTo

	codes := make([]string, 0, len(sources)*2)
	openEnded := merged.YearTo == nil
	maxYearTo := merged.YearFrom
	if merged.YearTo != nil {
		maxYearTo = *merged.YearTo
	}
	for _, source := range sources {
		if source.YearFrom < merged.YearFrom {
			merged.YearFrom = source.YearFrom
		}
		if source.YearTo == nil {
			openEnded = true
		} else if *source.YearTo > maxYearTo {
			maxYearTo = *source.YearTo
		}

		codes = append(codes, source.GenerationCode)
		for _, body := range source.Bodies {
			codes = append(codes, body.SeriesCodes...)
		}
	}
	if openEnded {
		merged.YearTo = nil
	} else {
		merged.YearTo = &maxYearTo
	}
	merged.GenerationCode = normalizeSlashCode(codes)

	return formatVehicleGroupBodyAnalogueCompact(&merged)
}

func loadProductOfferOriginalNumbers(
	ctx context.Context,
	tx ds.Tx,
	productID int,
) ([]cardgen.OriginalNumber, error) {
	rows, err := tx.Query(ctx, `
		SELECT
			brand.name,
			number.article_num,
			number.article_num_formatted,
			number.is_primary,
			number.sort_order
		FROM public.product_original_numbers AS number
		JOIN public.vehicle_brands AS brand
			ON brand.id = number.vehicle_brand_id
		WHERE number.product_id = $1
		ORDER BY number.is_primary DESC, number.sort_order, number.id
	`, productID)
	if err != nil {
		return nil, fmt.Errorf("select product original numbers: %w", err)
	}
	defer rows.Close()

	result := make([]cardgen.OriginalNumber, 0)
	for rows.Next() {
		var item cardgen.OriginalNumber
		if err := rows.Scan(
			&item.VehicleBrandName,
			&item.ArticleNum,
			&item.Formatted,
			&item.IsPrimary,
			&item.SortOrder,
		); err != nil {
			return nil, fmt.Errorf("scan product original number: %w", err)
		}
		result = append(result, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate product original numbers: %w", err)
	}

	return result, nil
}

func loadProductOfferBrandArticles(
	ctx context.Context,
	tx ds.Tx,
	productID int,
) ([]cardgen.BrandArticle, error) {
	rows, err := tx.Query(ctx, `
		SELECT brand.code, article.article_num
		FROM public.product_brand_articles AS article
		JOIN public.product_brands AS brand
			ON brand.id = article.product_brand_id
		WHERE article.product_id = $1
			AND NULLIF(btrim(article.article_num), '') IS NOT NULL
		ORDER BY brand.code, article.id
	`, productID)
	if err != nil {
		return nil, fmt.Errorf("select product brand articles: %w", err)
	}
	defer rows.Close()

	result := make([]cardgen.BrandArticle, 0)
	for rows.Next() {
		var item cardgen.BrandArticle
		if err := rows.Scan(&item.BrandCode, &item.Article); err != nil {
			return nil, fmt.Errorf("scan product brand article: %w", err)
		}
		result = append(result, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate product brand articles: %w", err)
	}

	return result, nil
}
