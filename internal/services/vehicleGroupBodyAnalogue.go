package services

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/dronm/ds/v4"
	"github.com/dronm/steklomarket/internal/apperrors"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

const vehicleGroupBodyAnalogueCodeSeparator = "\x1f"

type vehicleGroupBodyAnalogueDBRow struct {
	TargetVariantID      int
	SourceVariantID      int
	SourceVehicleGroupID int
	BrandName            string
	BrandNameRus         string
	ModelName            string
	ModelNameRus         string
	GenerationNum        *int
	GenerationNumRoman   *string
	GenerationCode       *string
	YearFrom             int
	YearTo               *int
	RegionCode           *string
	RegionName           *string
	RegionDescription    *string
	NonWorldRegionCount  int
	RestylingNum         int
	BodyID               *int
	BodySeriesCodes      string
	BodyIndexCodes       string
	BodyYearFrom         *int
	BodyYearTo           *int
	BodyName             *string
	BodyTypeID           *int
	BodyTypeName         *string
	BodyTypeTitle        *string
	BodyTypeDescription  *string
}

type vehicleGroupBodyAnalogueBody struct {
	ID                  int
	SeriesCodes         []string
	IndexCodes          []string
	YearFrom            int
	YearTo              *int
	Name                string
	BodyTypeID          *int
	BodyTypeName        string
	BodyTypeTitle       string
	BodyTypeDescription string
}

type vehicleGroupBodyAnalogueSource struct {
	ID                  int
	VehicleGroupID      int
	BrandName           string
	BrandNameRus        string
	ModelName           string
	ModelNameRus        string
	GenerationNum       *int
	GenerationNumRoman  string
	GenerationCode      string
	YearFrom            int
	YearTo              *int
	RegionCode          string
	RegionName          string
	RegionDescription   string
	NonWorldRegionCount int
	RestylingNum        int
	Bodies              []vehicleGroupBodyAnalogueBody
}

type vehicleGroupBodyAnalogueTarget struct {
	VariantID   int
	SourceOrder []int
	Sources     map[int]*vehicleGroupBodyAnalogueSource
}

// AnalogueList calculates the compact analogue footer and expanded vehicle
// descriptions for every subgroup in a vehicle group. The values are derived
// from the current subgroup twin graph and active body rows; they are not
// persisted as display caches.
func (s *VehicleGroupBodyService) AnalogueList(
	ctx context.Context,
	request models.VehicleGroupBodyAnalogueListRequest,
) ([]models.VehicleGroupBodyAnalogue, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if request.VehicleGroupID <= 0 {
		return nil, webapp.BadRequest("vehicle group id is required", nil)
	}

	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, fmt.Errorf("get primary connection for vehicle group body analogues: %w", err)
	}
	defer s.DB.Release(poolConn, connID)

	return loadVehicleGroupBodyAnalogues(ctx, poolConn.Conn(), request.VehicleGroupID)
}

// Both Bodies and Photo use this query and formatter, including recursive analogues.
type vehicleGroupAnalogueQueryer interface {
	Query(context.Context, string, ...any) (ds.Rows, error)
	QueryRow(context.Context, string, ...any) ds.Row
}

func loadVehicleGroupBodyAnalogues(ctx context.Context, conn vehicleGroupAnalogueQueryer, groupID int) ([]models.VehicleGroupBodyAnalogue, error) {

	var groupExists bool
	if err := conn.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM public.vehicle_groups
			WHERE id = $1
		)
	`, groupID).Scan(&groupExists); err != nil {
		return nil, fmt.Errorf("validate vehicle group %d for body analogues: %w", groupID, err)
	}
	if !groupExists {
		return nil, webapp.NotFound(
			"vehicle group not found",
			map[string]any{"id": groupID},
		)
	}

	rows, err := conn.Query(ctx, `
		WITH RECURSIVE target_variants AS (
			SELECT
				v.id,
				v.is_base,
				v.year_from,
				v.restyling_num
			FROM public.vehicle_group_variants AS v
			WHERE v.vehicle_group_id = $1
		), connected_variants (target_variant_id, source_variant_id) AS (
			SELECT id, id
			FROM target_variants

			UNION

			SELECT
				connected.target_variant_id,
				CASE
					WHEN twin.variant_id_a = connected.source_variant_id THEN twin.variant_id_b
					ELSE twin.variant_id_a
				END
			FROM connected_variants AS connected
			JOIN public.vehicle_group_variant_twins AS twin
				ON twin.variant_id_a = connected.source_variant_id
				OR twin.variant_id_b = connected.source_variant_id
		), region_counts AS (
			SELECT
				v.vehicle_group_id,
				count(DISTINCT upper(btrim(v.region_code))) FILTER (
					WHERE v.region_code IS NOT NULL
						AND upper(btrim(v.region_code)) NOT IN ('WD', 'WORLD', 'GLOBAL')
				)::int AS non_world_region_count
			FROM public.vehicle_group_variants AS v
			WHERE v.is_active
			GROUP BY v.vehicle_group_id
		)
		SELECT
			connected.target_variant_id,
			source_variant.id AS source_variant_id,
			source_group.id AS source_vehicle_group_id,
			brand.name AS brand_name,
			brand.name_rus AS brand_name_rus,
			model.name AS model_name,
			model.name_rus AS model_name_rus,
			source_group.generation_num,
			source_group.generation_num_roman,
			source_group.generation_code,
			source_variant.year_from,
			source_variant.year_to,
			source_variant.region_code,
			COALESCE(region.name, region_item.name) AS region_name,
			COALESCE(region.description, region_item.description, region_item.short_name) AS region_description,
			COALESCE(region_counts.non_world_region_count, 0) AS non_world_region_count,
			source_variant.restyling_num,
			body.id AS body_id,
			COALESCE(array_to_string(body.series_codes, chr(31)), '') AS body_series_codes,
			COALESCE(array_to_string(body.index_codes, chr(31)), '') AS body_index_codes,
			body.year_from AS body_year_from,
			body.year_to AS body_year_to,
			body.name AS body_name,
			body.vehicle_body_type_id,
			body_type.name AS body_type_name,
			body_type.title AS body_type_title,
			body_type.description AS body_type_description
		FROM connected_variants AS connected
		JOIN target_variants AS target
			ON target.id = connected.target_variant_id
		JOIN public.vehicle_group_variants AS source_variant
			ON source_variant.id = connected.source_variant_id
		JOIN public.vehicle_groups AS source_group
			ON source_group.id = source_variant.vehicle_group_id
		JOIN public.vehicle_models AS model
			ON model.id = source_group.vehicle_model_id
		JOIN public.vehicle_brands AS brand
			ON brand.id = model.vehicle_brand_id
		LEFT JOIN public.vehicle_regions AS region
			ON lower(btrim(region.code)) = lower(btrim(source_variant.region_code))
		LEFT JOIN public.catalogue_items AS region_item
			ON region_item.group_code = 'vehicle_region'
			AND lower(btrim(region_item.item_code)) = lower(btrim(source_variant.region_code))
		LEFT JOIN region_counts
			ON region_counts.vehicle_group_id = source_group.id
		LEFT JOIN public.vehicle_group_bodies AS body
			ON body.vehicle_group_variant_id = source_variant.id
			AND body.is_active
		LEFT JOIN public.vehicle_body_types AS body_type
			ON body_type.id = body.vehicle_body_type_id
		WHERE source_variant.is_active
		ORDER BY
			target.is_base DESC,
			target.year_from,
			target.restyling_num,
			target.id,
			CASE WHEN source_variant.id = connected.target_variant_id THEN 0 ELSE 1 END,
			brand.name,
			model.name,
			source_variant.year_from,
			source_variant.id,
			body.id NULLS LAST
	`, groupID)
	if err != nil {
		return nil, fmt.Errorf("query vehicle group %d body analogues: %w", groupID, err)
	}
	defer rows.Close()

	targets := make(map[int]*vehicleGroupBodyAnalogueTarget)
	targetOrder := make([]int, 0)

	for rows.Next() {
		var row vehicleGroupBodyAnalogueDBRow
		if err := rows.Scan(
			&row.TargetVariantID,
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
			return nil, fmt.Errorf("scan vehicle group body analogue row: %w", err)
		}

		target, ok := targets[row.TargetVariantID]
		if !ok {
			target = &vehicleGroupBodyAnalogueTarget{
				VariantID: row.TargetVariantID,
				Sources:   make(map[int]*vehicleGroupBodyAnalogueSource),
			}
			targets[row.TargetVariantID] = target
			targetOrder = append(targetOrder, row.TargetVariantID)
		}

		source, ok := target.Sources[row.SourceVariantID]
		if !ok {
			source = newVehicleGroupBodyAnalogueSource(row)
			target.Sources[row.SourceVariantID] = source
			target.SourceOrder = append(target.SourceOrder, row.SourceVariantID)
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
		return nil, fmt.Errorf("iterate vehicle group body analogue rows: %w", err)
	}

	result := make([]models.VehicleGroupBodyAnalogue, 0, len(targetOrder))
	for _, targetVariantID := range targetOrder {
		target := targets[targetVariantID]
		compactParts := make([]string, 0, len(target.SourceOrder))
		vehicles := make([]string, 0)
		photoVehicles := make([]models.VehicleGroupPhotoVehicle, 0)
		vehicleSeen := make(map[string]struct{})

		for _, sourceVariantID := range target.SourceOrder {
			source := target.Sources[sourceVariantID]
			if compact := formatVehicleGroupBodyAnalogueCompact(source); compact != "" {
				compactParts = append(compactParts, compact)
			}
			for _, body := range source.Bodies {
				description := formatVehicleGroupBodyAnalogueVehicle(source, body)
				if description == "" {
					continue
				}
				photoVehicles = append(photoVehicles, models.VehicleGroupPhotoVehicle{
					ID: body.ID, SourceVariantID: source.ID, SourceVehicleGroupID: source.VehicleGroupID,
					Name: description, CarName: compactWhitespace(source.BrandName + " " + source.ModelName),
					RussianName: compactWhitespace(source.BrandNameRus + " " + source.ModelNameRus),
					YearFrom:    body.YearFrom, YearTo: body.YearTo,
				})
				key := strings.ToLower(description)
				if _, exists := vehicleSeen[key]; exists {
					continue
				}
				vehicleSeen[key] = struct{}{}
				vehicles = append(vehicles, description)
			}
		}

		result = append(result, models.VehicleGroupBodyAnalogue{
			VehicleGroupVariantID: targetVariantID,
			Analogue:              strings.Join(compactParts, " / "),
			Vehicles:              vehicles,
			PhotoVehicles:         photoVehicles,
		})
	}

	return result, nil
}

func newVehicleGroupBodyAnalogueSource(
	row vehicleGroupBodyAnalogueDBRow,
) *vehicleGroupBodyAnalogueSource {
	generationRoman := strings.TrimSpace(stringValue(row.GenerationNumRoman))
	if generationRoman == "" && row.GenerationNum != nil {
		generationRoman = romanNumeral(*row.GenerationNum)
	}

	return &vehicleGroupBodyAnalogueSource{
		ID:                  row.SourceVariantID,
		VehicleGroupID:      row.SourceVehicleGroupID,
		BrandName:           strings.TrimSpace(row.BrandName),
		BrandNameRus:        strings.TrimSpace(row.BrandNameRus),
		ModelName:           strings.TrimSpace(row.ModelName),
		ModelNameRus:        strings.TrimSpace(row.ModelNameRus),
		GenerationNum:       row.GenerationNum,
		GenerationNumRoman:  generationRoman,
		GenerationCode:      strings.TrimSpace(stringValue(row.GenerationCode)),
		YearFrom:            row.YearFrom,
		YearTo:              row.YearTo,
		RegionCode:          strings.TrimSpace(stringValue(row.RegionCode)),
		RegionName:          strings.TrimSpace(stringValue(row.RegionName)),
		RegionDescription:   strings.TrimSpace(stringValue(row.RegionDescription)),
		NonWorldRegionCount: row.NonWorldRegionCount,
		RestylingNum:        row.RestylingNum,
	}
}

func splitVehicleGroupBodyAnalogueCodes(value string) []string {
	if value == "" {
		return nil
	}
	parts := strings.Split(value, vehicleGroupBodyAnalogueCodeSeparator)
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			result = append(result, part)
		}
	}
	return result
}

func formatVehicleGroupBodyAnalogueCompact(
	source *vehicleGroupBodyAnalogueSource,
) string {
	parts := []string{
		compactWhitespace(strings.Join([]string{source.BrandName, source.ModelName}, " ")),
	}
	if code := chooseVehicleGroupBodyAnalogueCompactCode(source); code != "" {
		parts = append(parts, "("+code+")")
	}
	if source.GenerationNumRoman != "" {
		parts = append(parts, source.GenerationNumRoman)
	}
	if restyling := compactRestylingText(source.RestylingNum); restyling != "" {
		parts = append(parts, restyling)
	}
	parts = append(parts, formatCompactYearRange(source.YearFrom, source.YearTo))
	if region := compactRegionMarket(source); region != "" {
		parts = append(parts, region)
	}
	return compactWhitespace(strings.Join(nonEmptyStrings(parts), " "))
}

func chooseVehicleGroupBodyAnalogueCompactCode(
	source *vehicleGroupBodyAnalogueSource,
) string {
	candidates := []string{normalizeSlashCode([]string{source.GenerationCode})}
	for _, body := range source.Bodies {
		candidates = append(candidates, normalizeSlashCode(body.SeriesCodes))
	}

	best := ""
	bestScore := -1
	for _, candidate := range candidates {
		if candidate == "" {
			continue
		}
		score := slashCodeScore(candidate)
		if score > bestScore || (score == bestScore && len(candidate) > len(best)) {
			best = candidate
			bestScore = score
		}
	}
	return best
}

func chooseVehicleGroupBodyAnalogueVehicleCode(
	source *vehicleGroupBodyAnalogueSource,
	body vehicleGroupBodyAnalogueBody,
) string {
	generationCode := normalizeSlashCode([]string{source.GenerationCode})
	seriesCode := normalizeSlashCode(body.SeriesCodes)

	if generationCode == "" {
		return seriesCode
	}
	if seriesCode == "" {
		return generationCode
	}
	if slashCodeScore(seriesCode) < slashCodeScore(generationCode) {
		return seriesCode
	}
	return generationCode
}

func normalizeSlashCode(values []string) string {
	parts := make([]string, 0)
	seen := make(map[string]struct{})
	for _, value := range values {
		for _, part := range strings.Split(value, "/") {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			key := strings.ToLower(part)
			if _, exists := seen[key]; exists {
				continue
			}
			seen[key] = struct{}{}
			parts = append(parts, part)
		}
	}
	return strings.Join(parts, "/")
}

func slashCodeScore(value string) int {
	if strings.TrimSpace(value) == "" {
		return 0
	}
	return len(strings.Split(value, "/"))
}

func compactRestylingText(restylingNum int) string {
	switch restylingNum {
	case 0:
		return ""
	case 1:
		return "рестайлинг"
	default:
		return fmt.Sprintf("рестайлинг %d", restylingNum)
	}
}

func expandedRestylingText(restylingNum int) string {
	switch restylingNum {
	case 0:
		return ""
	case 1:
		return "рестайлинг"
	case 2:
		return "второй рестайлинг"
	case 3:
		return "третий рестайлинг"
	case 4:
		return "четвёртый рестайлинг"
	default:
		return fmt.Sprintf("рестайлинг %d", restylingNum)
	}
}

func formatCompactYearRange(yearFrom int, yearTo *int) string {
	to := "н.в."
	if yearTo != nil {
		to = strconv.Itoa(*yearTo)
	}
	return fmt.Sprintf("(%d-%s г.)", yearFrom, to)
}

func compactRegionMarket(source *vehicleGroupBodyAnalogueSource) string {
	if source.NonWorldRegionCount <= 1 || isWorldRegion(source.RegionCode) {
		return ""
	}
	region := canonicalRegionEnglish(source.RegionCode, source.RegionName)
	if region == "" {
		return ""
	}
	return region + " Market"
}

func expandedRegionMarket(source *vehicleGroupBodyAnalogueSource) string {
	if source.NonWorldRegionCount <= 1 || isWorldRegion(source.RegionCode) {
		return ""
	}

	switch strings.ToUpper(strings.TrimSpace(source.RegionCode)) {
	case "RUSSIA", "RUSSIAN", "RU":
		return "для рынка России"
	case "CHINA", "CN":
		return "для рынка Китая"
	case "JAPAN", "JP":
		return "для рынка Японии"
	case "EUROPE", "EU":
		return "для рынка Европы"
	case "NORTH AMERICA", "NORTH_AMERICA", "NA":
		return "для рынка Северной Америки"
	}

	for _, value := range []string{source.RegionDescription, source.RegionName} {
		value = strings.TrimSpace(value)
		value = strings.TrimPrefix(value, "(")
		value = strings.TrimSuffix(value, ")")
		value = strings.TrimSpace(value)
		value = strings.TrimPrefix(value, "произведена ")
		value = strings.TrimPrefix(value, "произведен ")
		if index := strings.Index(strings.ToLower(value), "для рынка "); index >= 0 {
			return value[index:]
		}
		if strings.HasPrefix(strings.ToLower(value), "из ") {
			return "для рынка " + strings.TrimSpace(value[len("из "):])
		}
	}

	region := canonicalRegionEnglish(source.RegionCode, source.RegionName)
	if region == "" {
		return ""
	}
	return "для рынка " + region
}

func canonicalRegionEnglish(code string, name string) string {
	switch strings.ToUpper(strings.TrimSpace(code)) {
	case "WD", "WORLD", "GLOBAL":
		return ""
	case "RUSSIA", "RUSSIAN", "RU":
		return "Russia"
	case "CHINA", "CN":
		return "China"
	case "JAPAN", "JP":
		return "Japan"
	case "EUROPE", "EU":
		return "Europe"
	case "NORTH AMERICA", "NORTH_AMERICA", "NA":
		return "North America"
	}

	code = strings.TrimSpace(strings.ReplaceAll(code, "_", " "))
	if code != "" {
		return code
	}
	name = strings.TrimSpace(name)
	name = strings.Trim(name, "()")
	return name
}

func isWorldRegion(code string) bool {
	switch strings.ToUpper(strings.TrimSpace(code)) {
	case "", "WD", "WORLD", "GLOBAL":
		return true
	default:
		return false
	}
}

func formatVehicleGroupBodyAnalogueVehicle(
	source *vehicleGroupBodyAnalogueSource,
	body vehicleGroupBodyAnalogueBody,
) string {
	latinName := compactWhitespace(strings.Join([]string{source.BrandName, source.ModelName}, " "))
	russianName := compactWhitespace(strings.Join([]string{source.BrandNameRus, source.ModelNameRus}, " "))
	vehicleName := latinName
	if russianName != "" && !strings.EqualFold(latinName, russianName) {
		vehicleName = compactWhitespace(latinName + " / " + russianName)
	}

	parts := []string{vehicleName}
	if source.GenerationNum != nil {
		parts = append(parts, fmt.Sprintf("%d поколение", *source.GenerationNum))
	}
	if restyling := expandedRestylingText(source.RestylingNum); restyling != "" {
		parts = append(parts, restyling)
	}
	parts = append(parts, expandedProductionYears(body.YearFrom, body.YearTo))
	if region := expandedRegionMarket(source); region != "" {
		parts = append(parts, region)
	}
	if bodyText := formatVehicleGroupBodyAnalogueBody(source, body); bodyText != "" {
		parts = append(parts, "в кузове "+bodyText)
	}
	if bodyType := formatVehicleGroupBodyAnalogueBodyType(body); bodyType != "" {
		parts = append(parts, bodyType)
	}

	return compactWhitespace(strings.Join(nonEmptyStrings(parts), " "))
}

func expandedProductionYears(yearFrom int, yearTo *int) string {
	if yearTo == nil {
		return fmt.Sprintf("(с %d года выпуска)", yearFrom)
	}
	if *yearTo <= yearFrom {
		return fmt.Sprintf("(%d год выпуска)", yearFrom)
	}

	years := make([]string, 0, *yearTo-yearFrom+1)
	for year := yearFrom; year <= *yearTo; year++ {
		years = append(years, strconv.Itoa(year))
	}
	return "(" + strings.Join(years, ", ") + " годы выпуска)"
}

func formatVehicleGroupBodyAnalogueBody(
	source *vehicleGroupBodyAnalogueSource,
	body vehicleGroupBodyAnalogueBody,
) string {
	name := strings.TrimSpace(body.Name)
	if name == "-" {
		name = ""
	}
	code := chooseVehicleGroupBodyAnalogueVehicleCode(source, body)
	indexes := uniqueTrimmedStrings(body.IndexCodes)

	if len(indexes) > 0 {
		return compactWhitespace(strings.Join(nonEmptyStrings([]string{
			name,
			code,
			"(" + strings.Join(indexes, ", ") + ")",
		}), " "))
	}
	if code != "" {
		code = "(" + code + ")"
	}
	return compactWhitespace(strings.Join(nonEmptyStrings([]string{name, code}), " "))
}

// Expanded applicability uses explanatory text; compact catalogue names remain
// the reference labels. The article fragment is independent of both displays.
func formatVehicleGroupBodyAnalogueBodyType(body vehicleGroupBodyAnalogueBody) string {
	description := strings.TrimSpace(body.BodyTypeDescription)
	if description == "" {
		if name := compactWhitespace(body.BodyTypeName); name != "" {
			return name
		}
		return compactWhitespace(body.BodyTypeTitle)
	}

	if strings.HasPrefix(description, "(") {
		if closing := strings.Index(description, ")"); closing > 1 {
			russian := strings.TrimSpace(description[1:closing])
			latin := strings.TrimSpace(description[closing+1:])
			if latin != "" && russian != "" {
				return compactWhitespace(latin + " (" + russian + ")")
			}
		}
	}
	return compactWhitespace(description)
}

func uniqueTrimmedStrings(values []string) []string {
	result := make([]string, 0, len(values))
	seen := make(map[string]struct{})
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		key := strings.ToLower(value)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, value)
	}
	return result
}

func nonEmptyStrings(values []string) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		if value = strings.TrimSpace(value); value != "" {
			result = append(result, value)
		}
	}
	return result
}

func compactWhitespace(value string) string {
	return strings.Join(strings.Fields(value), " ")
}

func romanNumeral(value int) string {
	if value <= 0 {
		return ""
	}
	type romanPart struct {
		value int
		text  string
	}
	parts := []romanPart{
		{1000, "M"}, {900, "CM"}, {500, "D"}, {400, "CD"},
		{100, "C"}, {90, "XC"}, {50, "L"}, {40, "XL"},
		{10, "X"}, {9, "IX"}, {5, "V"}, {4, "IV"}, {1, "I"},
	}
	var builder strings.Builder
	for _, part := range parts {
		for value >= part.value {
			builder.WriteString(part.text)
			value -= part.value
		}
	}
	return builder.String()
}
