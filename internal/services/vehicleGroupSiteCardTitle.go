package services

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/dronm/steklomarket/internal/models"
)

type siteCardTitleContent struct {
	Text        string
	Status      string
	Messages    []string
	Diagnostics []models.SiteCardDiagnostic
}

type siteCardTitleVehicleMetadata struct {
	BrandName              string
	BrandNameRus           string
	ModelName              string
	ModelNameRus           string
	BrandDefaultName       string
	ModelDefaultName       string
	GenerationDescrType    string
	GenerationNumDescrType string
	GenerationNum          *int
	GenerationNumRoman     string
	GenerationCode         string
	ActiveRestylings       []int
}

type siteCardTitleRegionMetadata struct {
	Code        string
	Name        string
	Description string
}

type siteCardTitleMetadata struct {
	Vehicles   map[int]siteCardTitleVehicleMetadata
	Regions    map[string]siteCardTitleRegionMetadata
	BodyTitles map[int]string
}

// Titles belong to the merged Photos variant, not to an individual offer. The
// catalogue supplies naming preferences, while only distributed sources decide
// whether body types need to distinguish the resulting cards.
func loadSiteCardTitles(
	ctx context.Context,
	conn vehicleGroupAnalogueQueryer,
	caption string,
	vehicles []models.VehicleGroupPhotoVehicle,
	sources []photoVariantSource,
	currentYear int,
) (map[int]*siteCardTitleContent, error) {
	metadata := siteCardTitleMetadata{
		Vehicles: make(map[int]siteCardTitleVehicleMetadata),
		Regions:  make(map[string]siteCardTitleRegionMetadata), BodyTitles: make(map[int]string),
	}
	groupIDs, bodyTypeIDs := make([]int, 0), make([]int, 0)
	for _, vehicle := range vehicles {
		groupIDs = append(groupIDs, vehicle.SourceVehicleGroupID)
	}
	for _, source := range sources {
		if source.BodyID > 0 && source.BodyTypeID > 0 {
			bodyTypeIDs = append(bodyTypeIDs, source.BodyTypeID)
		}
	}
	groupIDs, bodyTypeIDs = uniquePhotoVariantInts(groupIDs), uniquePhotoVariantInts(bodyTypeIDs)
	rows, err := conn.Query(ctx, `
		SELECT vehicle_group.id, brand.name, COALESCE(brand.name_rus, ''),
			model.name, COALESCE(model.name_rus, ''),
			vehicle_group.brand_default_name::text, vehicle_group.model_default_name::text,
			vehicle_group.generation_descr_type::text, vehicle_group.generation_num_descr_type::text,
			vehicle_group.generation_num, COALESCE(vehicle_group.generation_num_roman, ''),
			COALESCE(vehicle_group.generation_code, ''),
			ARRAY(SELECT DISTINCT variant.restyling_num
				FROM public.vehicle_group_variants AS variant
				WHERE variant.vehicle_group_id = vehicle_group.id AND variant.is_active
					AND variant.restyling_num > 0 ORDER BY variant.restyling_num)
		FROM public.vehicle_groups AS vehicle_group
		JOIN public.vehicle_models AS model ON model.id = vehicle_group.vehicle_model_id
		JOIN public.vehicle_brands AS brand ON brand.id = model.vehicle_brand_id
		WHERE vehicle_group.id = ANY($1::integer[]) AND vehicle_group.is_active
		ORDER BY vehicle_group.id
	`, groupIDs)
	if err != nil {
		return nil, fmt.Errorf("select site card title vehicle metadata: %w", err)
	}
	for rows.Next() {
		var id int
		var vehicle siteCardTitleVehicleMetadata
		if err := rows.Scan(&id, &vehicle.BrandName, &vehicle.BrandNameRus,
			&vehicle.ModelName, &vehicle.ModelNameRus, &vehicle.BrandDefaultName, &vehicle.ModelDefaultName,
			&vehicle.GenerationDescrType, &vehicle.GenerationNumDescrType,
			&vehicle.GenerationNum, &vehicle.GenerationNumRoman, &vehicle.GenerationCode,
			&vehicle.ActiveRestylings); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan site card title vehicle metadata: %w", err)
		}
		metadata.Vehicles[id] = vehicle
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, fmt.Errorf("iterate site card title vehicle metadata: %w", err)
	}
	// Legacy catalogue rows remain a supported fallback for custom regions. The
	// dedicated vehicle region wins when both contain the same code.
	rows, err = conn.Query(ctx, `
		SELECT code, name, COALESCE(description, '') FROM public.vehicle_regions
		UNION ALL
		SELECT item.item_code, item.name, COALESCE(item.description, item.short_name, '')
		FROM public.catalogue_items AS item
		WHERE item.group_code = 'vehicle_region'
			AND NOT EXISTS (SELECT 1 FROM public.vehicle_regions AS region
				WHERE lower(btrim(region.code)) = lower(btrim(item.item_code)))
	`)
	if err != nil {
		return nil, fmt.Errorf("select site card title region metadata: %w", err)
	}
	for rows.Next() {
		var region siteCardTitleRegionMetadata
		if err := rows.Scan(&region.Code, &region.Name, &region.Description); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan site card title region metadata: %w", err)
		}
		metadata.Regions[canonicalPhotoVariantRegion(region.Code)] = region
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, fmt.Errorf("iterate site card title region metadata: %w", err)
	}
	rows, err = conn.Query(ctx, `
		SELECT id, COALESCE(title, '') FROM public.vehicle_body_types
		WHERE id = ANY($1::integer[]) ORDER BY id
	`, bodyTypeIDs)
	if err != nil {
		return nil, fmt.Errorf("select site card title body types: %w", err)
	}
	for rows.Next() {
		var id int
		var title string
		if err := rows.Scan(&id, &title); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan site card title body type: %w", err)
		}
		metadata.BodyTitles[id] = title
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, fmt.Errorf("iterate site card title body types: %w", err)
	}
	result := make(map[int]*siteCardTitleContent, len(vehicles))
	for _, vehicle := range vehicles {
		result[vehicle.ID] = buildSiteCardTitle(caption, vehicle, sources, metadata, currentYear)
	}
	return result, nil
}

func buildSiteCardTitle(
	caption string,
	vehicle models.VehicleGroupPhotoVehicle,
	sources []photoVariantSource,
	metadata siteCardTitleMetadata,
	currentYear int,
) *siteCardTitleContent {
	result := &siteCardTitleContent{Status: "ready", Messages: []string{}, Diagnostics: []models.SiteCardDiagnostic{}}
	issue := func(code, message string, required bool) {
		result.Messages = append(result.Messages, message)
		result.Diagnostics = append(result.Diagnostics, models.SiteCardDiagnostic{Code: code, Message: message})
		if required {
			result.Status = "missing_source"
		} else if result.Status == "ready" {
			result.Status = "needs_review"
		}
	}
	field := func(label, value string, required bool) string {
		value = compactWhitespace(value)
		if strings.ContainsAny(value, "?？") {
			issue("site_title_incomplete", fmt.Sprintf("Заголовок: «%s» содержит незаполненный образец.", label), required)
			return ""
		}
		if value == "" && required {
			issue("site_title_metadata_missing", fmt.Sprintf("Заголовок: не заполнено «%s».", label), true)
		}
		return value
	}
	caption = field("Подпись типа стекла", caption, true)
	if caption != "" {
		runeValue, size := utf8.DecodeRuneInString(caption)
		caption = string(unicode.ToUpper(runeValue)) + caption[size:]
	}
	naming, exists := metadata.Vehicles[vehicle.SourceVehicleGroupID]
	if !exists {
		issue("site_title_vehicle_missing", "Заголовок: не найдены настройки исходного автомобиля.", true)
		return result
	}
	selectedName := func(label, preference, latin, russian string) string {
		switch preference {
		case "lat":
			return field(label+" (латиница)", latin, true)
		case "rus":
			return field(label+" (русский)", russian, true)
		default:
			issue("site_title_name_selection_missing", fmt.Sprintf("Заголовок: не выбран русский или латинский вариант для «%s».", label), true)
			return ""
		}
	}
	brand := selectedName("Марка", naming.BrandDefaultName, naming.BrandName, naming.BrandNameRus)
	model := selectedName("Модель", naming.ModelDefaultName, naming.ModelName, naming.ModelNameRus)
	generation := ""
	switch naming.GenerationDescrType {
	case "num":
		if naming.GenerationNum == nil || *naming.GenerationNum <= 0 {
			issue("site_title_generation_missing", "Заголовок: для отображения номера поколения требуется положительный номер.", true)
		} else {
			switch naming.GenerationNumDescrType {
			case "arab":
				generation = strconv.Itoa(*naming.GenerationNum)
			case "rome":
				generation = romanNumeral(*naming.GenerationNum)
			default:
				issue("site_title_generation_selection_missing", "Заголовок: не выбран арабский или римский формат номера поколения.", true)
			}
		}
	case "code":
		generation = field("Код поколения", naming.GenerationCode, true)
	default:
		issue("site_title_generation_selection_missing", "Заголовок: не выбран номер или код поколения.", true)
	}
	yearTo := currentYear
	if vehicle.YearTo != nil {
		yearTo = *vehicle.YearTo
	}
	if vehicle.YearFrom < 1000 || vehicle.YearFrom > 9999 || yearTo < vehicle.YearFrom || yearTo > 9999 {
		issue("site_title_years_invalid", "Заголовок: требуется корректный диапазон годов выпуска.", true)
	}
	if result.Status == "missing_source" {
		return result
	}
	parts := []string{caption, brand, model}
	if naming.GenerationDescrType == "num" {
		parts = append(parts, generation)
	}
	parts = append(parts, fmt.Sprintf("(%04d-%02d)", vehicle.YearFrom, yearTo%100))
	if naming.GenerationDescrType == "code" {
		parts = append(parts, generation)
	}
	if restyling := siteCardTitleRestyling(vehicle.RestylingNums, naming.ActiveRestylings); restyling != "" {
		parts = append(parts, restyling)
	}
	region, known := siteCardTitleRegion(vehicle.RegionCode, metadata.Regions)
	if !known {
		issue("site_title_region_missing", fmt.Sprintf("Заголовок: для региона «%s» не задана русская подпись «для …».", vehicle.RegionCode), false)
	}
	if region != "" {
		parts = append(parts, region)
	}
	result.Text = strings.Join(parts, " ")
	// A windshield variant may merge several types. Rear and side glass cards
	// retain a single type, but still need that suffix when the scope has others.
	allTypes, selectedTypes := make(map[int]bool), make(map[int]bool)
	for _, source := range sources {
		if source.SourceVehicleGroupID != vehicle.SourceVehicleGroupID || source.BodyID <= 0 || source.BodyTypeID <= 0 {
			continue
		}
		allTypes[source.BodyTypeID] = true
		if vehicle.GlassKind == "windshield" || (vehicle.BodyTypeID != nil && *vehicle.BodyTypeID == source.BodyTypeID) {
			if isWorldRegion(vehicle.RegionCode) || canonicalPhotoVariantRegion(source.RegionCode) == canonicalPhotoVariantRegion(vehicle.RegionCode) {
				selectedTypes[source.BodyTypeID] = true
			}
		}
	}
	if len(allTypes) > 1 {
		if len(selectedTypes) == 0 {
			issue("site_title_body_type_missing", "Заголовок: у варианта не определён тип кузова среди распределённых кузовов.", false)
		}
		ids := make([]int, 0, len(selectedTypes))
		for id := range selectedTypes {
			ids = append(ids, id)
		}
		sort.Ints(ids)
		titles, seen := make([]string, 0, len(ids)), make(map[string]bool)
		for _, id := range ids {
			title := field("Название типа кузова", metadata.BodyTitles[id], false)
			if title == "" {
				issue("site_title_body_type_missing", fmt.Sprintf("Заголовок: у типа кузова %d не заполнено поле title.", id), false)
			} else if !seen[title] {
				seen[title] = true
				titles = append(titles, title)
			}
		}
		if len(titles) > 0 {
			result.Text += ", " + strings.Join(titles, " / ")
		}
	}
	return result
}

func siteCardTitleRestyling(covered, active []int) string {
	positive, catalogue := make(map[int]bool), make(map[int]bool)
	for _, number := range covered {
		if number == 0 {
			return ""
		}
		if number > 0 {
			positive[number] = true
		}
	}
	if len(positive) == 0 {
		return ""
	}
	for _, number := range active {
		if number > 0 {
			catalogue[number] = true
		}
	}
	if len(positive) == 1 && len(catalogue) <= 1 {
		return "рест."
	}
	numbers := make([]int, 0, len(positive))
	for number := range positive {
		numbers = append(numbers, number)
	}
	sort.Ints(numbers)
	labels := make([]string, 0, len(numbers))
	for _, number := range numbers {
		labels = append(labels, strconv.Itoa(number))
	}
	return "рест. " + strings.Join(labels, "+")
}

func siteCardTitleRegion(code string, regions map[string]siteCardTitleRegionMetadata) (string, bool) {
	if isWorldRegion(code) {
		return "", true
	}
	code = canonicalPhotoVariantRegion(code)
	switch code {
	case "RU":
		return "для России", true
	case "CN":
		return "для Китая", true
	case "JP":
		return "для Японии", true
	case "EU":
		return "для Европы", true
	case "NA":
		return "для Северной Америки", true
	}
	region := regions[code]
	for _, value := range []string{region.Description, region.Name} {
		value = compactWhitespace(strings.Trim(value, "() "))
		if strings.ContainsAny(value, "?？") {
			continue
		}
		lower := strings.ToLower(value)
		if index := strings.Index(lower, "для рынка "); index >= 0 {
			return "для " + strings.TrimSpace(value[index+len("для рынка "):]), true
		}
		if index := strings.Index(lower, "для "); index >= 0 {
			return "для " + strings.TrimSpace(value[index+len("для "):]), true
		}
	}
	return "", false
}
