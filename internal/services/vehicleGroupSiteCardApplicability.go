package services

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/dronm/steklomarket/internal/models"
)

// The target JSON is the already matched distribution coverage for one offer
// on one card. It deliberately supplies its own production intervals. Joining
// a body by its exact ID never includes catalogue siblings or subgroup twins.
const siteCardVehicleApplicabilitySQL = `
	WITH exact_targets AS (
		SELECT target.*
		FROM jsonb_to_recordset($2::jsonb) AS target(
			body_id integer, subgroup_id integer, year_from integer, year_to integer
		)
	), current_group AS (
		SELECT vehicle_group.id, vehicle_group.vehicle_model_id, model.vehicle_brand_id
		FROM public.vehicle_groups AS vehicle_group
		JOIN public.vehicle_models AS model ON model.id = vehicle_group.vehicle_model_id
		WHERE vehicle_group.id = $1
	)
	SELECT variant.id, vehicle_group.id,
		brand.name, COALESCE(brand.name_rus, ''), model.name, COALESCE(model.name_rus, ''),
		vehicle_group.generation_num, vehicle_group.generation_num_roman, vehicle_group.generation_code,
		target.year_from, target.year_to, variant.region_code,
		COALESCE(region.name, region_item.name),
		COALESCE(region.description, region_item.description, region_item.short_name),
		variant.restyling_num, body.id,
		COALESCE(array_to_string(body.series_codes, chr(31)), ''),
		COALESCE(array_to_string(body.index_codes, chr(31)), ''),
		body.name, body.vehicle_body_type_id, body_type.name, body_type.title, body_type.description
	FROM exact_targets AS target
	JOIN public.vehicle_group_variants AS variant ON variant.id = target.subgroup_id AND variant.is_active
	JOIN public.vehicle_groups AS vehicle_group ON vehicle_group.id = variant.vehicle_group_id AND vehicle_group.is_active
	JOIN public.vehicle_models AS model ON model.id = vehicle_group.vehicle_model_id
	JOIN public.vehicle_brands AS brand ON brand.id = model.vehicle_brand_id
	CROSS JOIN current_group
	LEFT JOIN public.vehicle_group_bodies AS body
		ON body.id = target.body_id AND body.vehicle_group_variant_id = variant.id AND body.is_active
	LEFT JOIN public.vehicle_body_types AS body_type ON body_type.id = body.vehicle_body_type_id
	LEFT JOIN public.vehicle_regions AS region ON lower(btrim(region.code)) = lower(btrim(variant.region_code))
	LEFT JOIN public.catalogue_items AS region_item ON region_item.group_code = 'vehicle_region'
		AND lower(btrim(region_item.item_code)) = lower(btrim(variant.region_code))
	WHERE target.body_id IS NULL OR body.id IS NOT NULL
	ORDER BY (vehicle_group.id = current_group.id) DESC,
		(model.vehicle_brand_id = current_group.vehicle_brand_id) DESC,
		(vehicle_group.vehicle_model_id = current_group.vehicle_model_id) DESC,
		brand.name, model.name, vehicle_group.id,
		CASE WHEN variant.region_code IS NULL OR upper(btrim(variant.region_code)) IN ('WD', 'WORLD', 'GLOBAL') THEN 0 ELSE 1 END,
		variant.restyling_num, variant.year_from, variant.id, body.id NULLS LAST
`

func loadSiteCardVehicleApplicability(
	ctx context.Context,
	conn vehicleGroupAnalogueQueryer,
	groupID int,
	coverage []models.SiteCardCoverageTarget,
) (productOfferVehicleApplicability, error) {
	result := productOfferVehicleApplicability{}
	if len(coverage) == 0 {
		return result, nil
	}
	targetJSON, err := json.Marshal(coverage)
	if err != nil {
		return result, fmt.Errorf("encode site card exact applicability targets: %w", err)
	}
	rows, err := conn.Query(ctx, siteCardVehicleApplicabilitySQL, groupID, targetJSON)
	if err != nil {
		return result, fmt.Errorf("select site card exact vehicle applicability: %w", err)
	}
	defer rows.Close()
	byVariant := make(map[int]*vehicleGroupBodyAnalogueSource)
	sources := make([]*vehicleGroupBodyAnalogueSource, 0)
	seenBodies := make(map[int]bool)
	for rows.Next() {
		var row vehicleGroupBodyAnalogueDBRow
		if err := rows.Scan(&row.SourceVariantID, &row.SourceVehicleGroupID,
			&row.BrandName, &row.BrandNameRus, &row.ModelName, &row.ModelNameRus,
			&row.GenerationNum, &row.GenerationNumRoman, &row.GenerationCode,
			&row.YearFrom, &row.YearTo, &row.RegionCode, &row.RegionName, &row.RegionDescription,
			&row.RestylingNum, &row.BodyID, &row.BodySeriesCodes, &row.BodyIndexCodes,
			&row.BodyName, &row.BodyTypeID, &row.BodyTypeName, &row.BodyTypeTitle, &row.BodyTypeDescription,
		); err != nil {
			return result, fmt.Errorf("scan site card exact vehicle applicability: %w", err)
		}
		source, exists := byVariant[row.SourceVariantID]
		if !exists {
			source = newVehicleGroupBodyAnalogueSource(row)
			byVariant[row.SourceVariantID] = source
			sources = append(sources, source)
		} else {
			mergeSiteCardApplicabilityYears(source, row.YearFrom, row.YearTo)
		}
		if row.BodyID != nil && !seenBodies[*row.BodyID] {
			seenBodies[*row.BodyID] = true
			source.Bodies = append(source.Bodies, vehicleGroupBodyAnalogueBody{
				ID: *row.BodyID, SeriesCodes: splitVehicleGroupBodyAnalogueCodes(row.BodySeriesCodes),
				IndexCodes: splitVehicleGroupBodyAnalogueCodes(row.BodyIndexCodes),
				YearFrom:   row.YearFrom, YearTo: row.YearTo, Name: stringValue(row.BodyName),
				BodyTypeID: row.BodyTypeID, BodyTypeName: stringValue(row.BodyTypeName),
				BodyTypeTitle: stringValue(row.BodyTypeTitle), BodyTypeDescription: stringValue(row.BodyTypeDescription),
			})
		}
	}
	if err := rows.Err(); err != nil {
		return result, fmt.Errorf("iterate site card exact vehicle applicability: %w", err)
	}
	return buildSiteCardVehicleApplicability(sources), nil
}

func buildSiteCardVehicleApplicability(sources []*vehicleGroupBodyAnalogueSource) productOfferVehicleApplicability {
	result := productOfferVehicleApplicability{}
	regions := make(map[int]map[string]bool)
	for _, source := range sources {
		if source == nil {
			continue
		}
		if regions[source.VehicleGroupID] == nil {
			regions[source.VehicleGroupID] = make(map[string]bool)
		}
		if region := canonicalPhotoVariantRegion(source.RegionCode); region != "WD" {
			regions[source.VehicleGroupID][region] = true
		}
	}
	seenVariants := make(map[int]bool)
	for _, source := range sources {
		if source == nil {
			continue
		}
		copySource := *source
		// Detailed lines retain each concrete body/restyling and its own years.
		copySource.NonWorldRegionCount = len(regions[source.VehicleGroupID])
		if copySource.NonWorldRegionCount < 2 && canonicalPhotoVariantRegion(source.RegionCode) != "WD" {
			copySource.NonWorldRegionCount = 2
		}
		if len(copySource.Bodies) == 0 {
			result.Details = append(result.Details, formatSiteCardSubgroupApplicability(&copySource))
		} else {
			for _, body := range copySource.Bodies {
				bodySource := copySource
				if series := normalizeSlashCode(body.SeriesCodes); series != "" {
					bodySource.GenerationCode = series
				}
				result.Details = append(result.Details, formatVehicleGroupBodyAnalogueVehicle(&bodySource, body))
			}
		}
		if source.ID > 0 && !seenVariants[source.ID] {
			seenVariants[source.ID] = true
			result.VariantIDs = append(result.VariantIDs, source.ID)
		}
		result.BrandNames = append(result.BrandNames, source.BrandName)
	}
	result.Compact = formatSiteCardCompactApplicability(sources)
	result.Details = uniqueTrimmedStrings(result.Details)
	result.BrandNames = uniqueTrimmedStrings(result.BrandNames)
	return result
}

func formatSiteCardSubgroupApplicability(source *vehicleGroupBodyAnalogueSource) string {
	latin := compactWhitespace(source.BrandName + " " + source.ModelName)
	russian := compactWhitespace(source.BrandNameRus + " " + source.ModelNameRus)
	if russian != "" && !strings.EqualFold(latin, russian) {
		latin += " / " + russian
	}
	parts := []string{latin}
	if source.GenerationNum != nil {
		parts = append(parts, fmt.Sprintf("%d поколение", *source.GenerationNum))
	}
	parts = append(parts, expandedRestylingText(source.RestylingNum),
		expandedProductionYears(source.YearFrom, source.YearTo), expandedRegionMarket(source))
	return compactWhitespace(strings.Join(nonEmptyStrings(parts), " "))
}

// Compact text follows the Photos merge rules while preserving each offer's
// own coverage: merge restylings within a vehicle/region, and let worldwide
// absorb other covered regions. Without worldwide, distinct regions remain.
// One invocation is scoped to one card, whose non-windshield body bucket has
// already been fixed by the Photos variant and exact coverage matching.
func formatSiteCardCompactApplicability(sources []*vehicleGroupBodyAnalogueSource) []string {
	groupOrder := make([]int, 0)
	groups := make(map[int][]*vehicleGroupBodyAnalogueSource)
	for _, source := range sources {
		if source == nil {
			continue
		}
		if _, exists := groups[source.VehicleGroupID]; !exists {
			groupOrder = append(groupOrder, source.VehicleGroupID)
		}
		groups[source.VehicleGroupID] = append(groups[source.VehicleGroupID], source)
	}
	result := make([]string, 0, len(groupOrder))
	for _, groupID := range groupOrder {
		group := groups[groupID]
		world := false
		regionOrder := make([]string, 0)
		regionSources := make(map[string][]*vehicleGroupBodyAnalogueSource)
		for _, source := range group {
			region := canonicalPhotoVariantRegion(source.RegionCode)
			world = world || region == "WD"
			if _, exists := regionSources[region]; !exists {
				regionOrder = append(regionOrder, region)
			}
			regionSources[region] = append(regionSources[region], source)
		}
		if world {
			result = append(result, formatMergedSiteCardApplicability(group, "WD"))
			continue
		}
		for _, region := range regionOrder {
			result = append(result, formatMergedSiteCardApplicability(regionSources[region], region))
		}
	}
	return uniqueTrimmedStrings(result)
}

func formatMergedSiteCardApplicability(sources []*vehicleGroupBodyAnalogueSource, region string) string {
	merged := *sources[0]
	merged.RegionCode = region
	merged.NonWorldRegionCount = 0
	merged.Bodies = nil
	codes := make([]string, 0)
	for _, source := range sources {
		mergeSiteCardApplicabilityYears(&merged, source.YearFrom, source.YearTo)
		if source.RestylingNum != sources[0].RestylingNum {
			merged.RestylingNum = 0
		}
		bodyCodes := make([]string, 0)
		for _, body := range source.Bodies {
			bodyCodes = append(bodyCodes, body.SeriesCodes...)
		}
		// A parent generation may list series belonging to unbound siblings.
		// Prefer known series of the exact covered bodies; parent metadata is
		// only a fallback for subgroup-only coverage or missing body series.
		if bodyCode := normalizeSlashCode(bodyCodes); bodyCode != "" {
			codes = append(codes, bodyCode)
		} else {
			codes = append(codes, source.GenerationCode)
		}
	}
	merged.GenerationCode = normalizeSlashCode(codes)
	text := formatVehicleGroupBodyAnalogueCompact(&merged)
	if region != "WD" {
		label := strings.TrimSpace(merged.RegionName)
		if label == "" {
			if name := canonicalRegionEnglish(region, ""); name != "" {
				label = name + " Market"
			}
		}
		if label != "" {
			text += " " + label
		}
	}
	return compactWhitespace(text)
}

func mergeSiteCardApplicabilityYears(source *vehicleGroupBodyAnalogueSource, from int, to *int) {
	if from < source.YearFrom {
		source.YearFrom = from
	}
	if source.YearTo == nil || to == nil {
		source.YearTo = nil
	} else if *to > *source.YearTo {
		value := *to
		source.YearTo = &value
	}
}
