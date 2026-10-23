package services

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/dronm/steklomarket/internal/models"
)

// A historical binding with no live subgroup/body target is no longer a
// distributed product. The same product may have several distribution rows;
// count it once. Product activity does not remove an existing distribution.
const photoOptionProductsSQL = `
	WITH distributed_products AS (
		SELECT DISTINCT binding.product_id
		FROM public.product_vehicle_groups AS binding
		JOIN public.products AS scoped_product ON scoped_product.id = binding.product_id
		JOIN public.product_kinds AS scoped_kind ON scoped_kind.id = scoped_product.product_kind_id
		WHERE scoped_kind.code = $2 AND binding.vehicle_group_id = $1 AND (
			EXISTS (
				SELECT 1 FROM public.product_vehicle_group_variants AS effective_variant
				JOIN public.vehicle_group_variants AS variant
					ON variant.id = effective_variant.vehicle_group_variant_id
				WHERE effective_variant.product_vehicle_group_id = binding.id
					AND variant.vehicle_group_id = binding.vehicle_group_id
			) OR EXISTS (
				SELECT 1 FROM public.product_vehicle_group_bodies AS effective_body
				JOIN public.vehicle_group_bodies AS body ON body.id = effective_body.vehicle_group_body_id
				JOIN public.vehicle_group_variants AS variant ON variant.id = body.vehicle_group_variant_id
				WHERE effective_body.product_vehicle_group_id = binding.id
					AND variant.vehicle_group_id = binding.vehicle_group_id
			)
		)
	), feature_catalogue AS (
		SELECT COALESCE(jsonb_agg(jsonb_build_object(
			'code', code, 'label', name, 'sort_order', summary_sort_order
		) ORDER BY summary_sort_order, code), '[]'::jsonb) AS value
		FROM public.glass_features
	)
	SELECT product.id, product.features, to_jsonb(product.glass_property),
		COALESCE(brand.id, 0), COALESCE(brand.name, ''), COALESCE(brand.code, ''),
		COALESCE(color.code, ''), COALESCE(color.name, ''),
		COALESCE(parameters.value, '[]'::jsonb), feature_catalogue.value,
		to_jsonb(summary_product)
	FROM distributed_products AS distributed
	JOIN public.products AS product ON product.id = distributed.product_id
	LEFT JOIN public.product_brands AS brand ON brand.id = product.product_brand_id
	LEFT JOIN public.glass_colors AS color ON color.id = product.glass_color_id
	CROSS JOIN feature_catalogue
	LEFT JOIN LATERAL (
		SELECT jsonb_agg(jsonb_build_object(
			'code', parameter.code, 'label', parameter.name, 'sort_order', parameter.sort_order,
			'applicable_feature_codes', COALESCE((
				SELECT jsonb_agg(mapping.glass_feature_code ORDER BY mapping.glass_feature_code)
				FROM public.glass_feature_parameter_features AS mapping WHERE mapping.parameter_code = parameter.code
			), '[]'::jsonb),
			'catalogue_code', catalogue.code, 'catalogue_label', catalogue.name,
			'integer_value', value.integer_value, 'boolean_value', value.boolean_value,
			'text_value', value.text_value
		) ORDER BY parameter.sort_order, parameter.code, value.line_num, value.id) AS value
		FROM public.product_feature_parameter_values AS value
		JOIN public.glass_feature_parameters AS parameter ON parameter.code = value.parameter_code
		LEFT JOIN public.glass_feature_parameter_values AS catalogue ON catalogue.id = value.catalogue_value_id
		WHERE value.product_id = product.id
	) AS parameters ON true
	LEFT JOIN LATERAL (` + vehicleGroupGlassSummaryProductProjectionSQL + `
		WHERE product.id = (SELECT min(product_id) FROM distributed_products)
	) AS summary_product ON true
	ORDER BY product.id
`

type photoOptionDefinition struct {
	Code      string `json:"code"`
	Label     string `json:"label"`
	SortOrder int    `json:"sort_order"`
}

type photoOptionParameter struct {
	photoOptionDefinition
	ApplicableFeatureCodes []string `json:"applicable_feature_codes"`
	CatalogueCode          *string  `json:"catalogue_code"`
	CatalogueLabel         *string  `json:"catalogue_label"`
	IntegerValue           *int     `json:"integer_value"`
	BooleanValue           *bool    `json:"boolean_value"`
	TextValue              *string  `json:"text_value"`
}

type photoOptionProduct struct {
	ID         int
	Features   map[string]bool
	Properties []string
	BrandID    int
	BrandName  string
	BrandCode  string
	ColorCode  string
	ColorName  string
	Parameters []photoOptionParameter
	Summary    *vehicleGroupGlassSummaryProductRow
}

func loadPhotoOptionContext(ctx context.Context, queryer vehicleGroupAnalogueQueryer, groupID int, kind string) (*models.VehicleGroupPhotoOptionContext, error) {
	if err := ValidatePhotoGlassKind(kind); err != nil {
		return nil, err
	}
	rows, err := queryer.Query(ctx, photoOptionProductsSQL, groupID, kind)
	if err != nil {
		return nil, fmt.Errorf("load distributed photo options: %w", err)
	}
	defer rows.Close()
	products := make([]photoOptionProduct, 0)
	definitions := make([]photoOptionDefinition, 0)
	for rows.Next() {
		var product photoOptionProduct
		var features, properties, parameters, catalogue, summary []byte
		if err := rows.Scan(&product.ID, &features, &properties, &product.BrandID, &product.BrandName, &product.BrandCode,
			&product.ColorCode, &product.ColorName, &parameters, &catalogue, &summary); err != nil {
			return nil, fmt.Errorf("scan distributed photo options: %w", err)
		}
		product.Features, err = decodePhotoOptionFeatures(features)
		if err != nil {
			return nil, fmt.Errorf("decode product %d photo options: %w", product.ID, err)
		}
		for _, value := range []struct {
			raw  []byte
			dest any
		}{{properties, &product.Properties}, {parameters, &product.Parameters}, {catalogue, &definitions}, {summary, &product.Summary}} {
			if len(value.raw) > 0 && string(value.raw) != "null" {
				if err := json.Unmarshal(value.raw, value.dest); err != nil {
					return nil, fmt.Errorf("decode product %d photo option values: %w", product.ID, err)
				}
			}
		}
		products = append(products, product)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate distributed photo options: %w", err)
	}
	// Release the product result before asking for columns on the same connection.
	rows.Close()
	result := buildPhotoOptionContext(groupID, products, definitions)
	result.GlassKind = kind
	result.Signature = photoOptionContextSignature(result)
	if result.FirstProductID == nil {
		return result, nil
	}
	columns, err := loadVehicleGroupGlassSummaryColumns(ctx, queryer)
	if err != nil {
		return nil, err
	}
	for _, product := range products {
		if product.ID == *result.FirstProductID {
			if product.Summary == nil {
				return nil, fmt.Errorf("first distributed product %d has no glass summary projection", product.ID)
			}
			result.SummaryOptions = buildPhotoSummaryOptions(*product.Summary, columns)
			return result, nil
		}
	}
	return nil, fmt.Errorf("first distributed product %d was not loaded", *result.FirstProductID)
}

func buildPhotoSummaryOptions(
	product vehicleGroupGlassSummaryProductRow,
	columns []models.VehicleGroupGlassSummaryColumn,
) []models.VehicleGroupPhotoSummaryOption {
	result := make([]models.VehicleGroupPhotoSummaryOption, 0)
	cells := summaryCells(product)
	for _, column := range columns {
		switch column.Code {
		case "acoustic", "protection", "projection", "sun_strip", "steering", "rain_light_sensor",
			"humidity_sensor", "camera_count", "camera_heat", "wiper_heat", "full_heat", "antennas":
		default:
			continue
		}
		value := strings.TrimSpace(cells[column.Code])
		if value != "" && value != "-" {
			result = append(result, models.VehicleGroupPhotoSummaryOption{
				Code: column.Code, Label: column.Label, Value: value,
			})
		}
	}
	return result
}

func decodePhotoOptionFeatures(raw []byte) (map[string]bool, error) {
	result := make(map[string]bool)
	raw = []byte(strings.TrimSpace(string(raw)))
	if len(raw) == 0 || string(raw) == "null" {
		return result, nil
	}
	if raw[0] == '{' {
		var values map[string]json.RawMessage
		if err := json.Unmarshal(raw, &values); err != nil {
			return nil, err
		}
		for code, value := range values {
			if code = strings.TrimSpace(code); code != "" {
				result[code] = photoOptionFeaturePresent(value)
			}
		}
		return result, nil
	}
	var features []struct {
		Code  string          `json:"glass_feature_code"`
		Value json.RawMessage `json:"value"`
	}
	if err := json.Unmarshal(raw, &features); err != nil {
		return nil, err
	}
	for _, feature := range features {
		code := strings.TrimSpace(feature.Code)
		if code == "" {
			continue
		}
		present := photoOptionFeaturePresent(feature.Value)
		result[code] = result[code] || present
	}
	return result, nil
}

// Preserve the feature-presence rules used by existing photo-processing
// dependencies. The display-only summary uses the shared Glasses projection.
func photoOptionFeaturePresent(raw json.RawMessage) bool {
	value := strings.TrimSpace(string(raw))
	if value == "" || value == "null" || value == "false" {
		return false
	}
	if strings.HasPrefix(value, `"`) {
		var text string
		return json.Unmarshal(raw, &text) == nil && strings.TrimSpace(text) != ""
	}
	return true
}

func buildPhotoOptionContext(groupID int, products []photoOptionProduct, definitions []photoOptionDefinition) *models.VehicleGroupPhotoOptionContext {
	result := &models.VehicleGroupPhotoOptionContext{
		VehicleGroupID: groupID,
		Options:        make([]models.VehicleGroupPhotoOption, 0),
		SummaryOptions: make([]models.VehicleGroupPhotoSummaryOption, 0),
		BrandProfiles:  make([]models.VehicleGroupPhotoBrandProfile, 0),
	}
	catalogue := make(map[string]photoOptionDefinition)
	for _, definition := range definitions {
		catalogue[definition.Code] = definition
	}
	optionProducts := make(map[string]map[int]bool)
	profileProducts := make(map[models.VehicleGroupBrandPhotoSelection]map[int]bool)
	profiles := make(map[models.VehicleGroupBrandPhotoSelection]models.VehicleGroupPhotoBrandProfile)
	seenProducts := make(map[int]bool)
	features := make(map[string]bool)
	addOption := func(productID int, definition photoOptionDefinition) {
		if definition.Code == "" {
			return
		}
		if definition.Label == "" {
			definition.Label = definition.Code
		}
		catalogue[definition.Code] = definition
		if optionProducts[definition.Code] == nil {
			optionProducts[definition.Code] = make(map[int]bool)
		}
		optionProducts[definition.Code][productID] = true
	}
	for _, product := range products {
		if seenProducts[product.ID] {
			continue
		}
		seenProducts[product.ID] = true
		// The summary uses the first distributed product in the query's stable
		// ascending ID order, including a product with no effective options.
		if result.FirstProductID == nil || product.ID < *result.FirstProductID {
			id := product.ID
			result.FirstProductID = &id
		}
		productFeatures := make(map[string]bool)
		for code, present := range product.Features {
			productFeatures[code] = present
		}
		for _, property := range product.Properties {
			productFeatures[property] = true
		}
		for _, parameter := range product.Parameters {
			if parameter.Code != "moulding_type" && len(parameter.ApplicableFeatureCodes) > 0 {
				applicable := false
				for _, code := range parameter.ApplicableFeatureCodes {
					applicable = applicable || productFeatures[code]
				}
				if !applicable {
					continue
				}
			}
			value, label := photoOptionParameterValue(parameter)
			if value == "" {
				continue
			}
			if parameter.Code == "moulding_type" {
				productFeatures["moulding"] = true
			}
			addOption(product.ID, photoOptionDefinition{
				Code: "parameter:" + parameter.Code + ":" + value, Label: parameter.Label + ": " + label, SortOrder: 2000 + parameter.SortOrder,
			})
		}
		for code, present := range productFeatures {
			if !present {
				continue
			}
			features[code] = true
			definition, exists := catalogue[code]
			if !exists {
				definition = photoOptionDefinition{Code: code, Label: code, SortOrder: 1000}
				if code == "moulding" {
					definition.Label = "Молдинг"
				}
				if code == "hydrophobic" {
					definition.Label = "Гидрофобное покрытие"
				}
			}
			addOption(product.ID, definition)
		}
		if product.ColorCode != "" {
			colorName := product.ColorName
			if colorName == "" {
				colorName = product.ColorCode
			}
			addOption(product.ID, photoOptionDefinition{Code: "color:" + product.ColorCode, Label: "Цвет: " + colorName, SortOrder: 1800})
		}
		athermal := containsPhotoOption(product.Properties, "athermal")
		photoColor, knownColor := photoOptionBrandColor(product.ColorCode, athermal)
		if product.BrandID > 0 && knownColor {
			selection := models.VehicleGroupBrandPhotoSelection{
				ProductBrandID: product.BrandID, PhotoColor: photoColor,
				IsAcoustic: containsPhotoOption(product.Properties, "acoustic"), HasHUD: containsPhotoOption(product.Properties, "hud"),
				HasFullHeatWire: productFeatures["full_heat_wire"],
			}
			if profileProducts[selection] == nil {
				profileProducts[selection] = make(map[int]bool)
				profiles[selection] = models.VehicleGroupPhotoBrandProfile{Selection: selection, BrandName: product.BrandName, BrandCode: product.BrandCode}
			}
			profileProducts[selection][product.ID] = true
		}
	}
	result.ProductCount = len(seenProducts)
	for code, productIDs := range optionProducts {
		ids := sortedPhotoOptionProductIDs(productIDs)
		result.Options = append(result.Options, models.VehicleGroupPhotoOption{
			Code: code, Label: catalogue[code].Label, ProductIDs: ids, ProductCount: len(ids), AllProducts: len(ids) == result.ProductCount,
		})
	}
	sort.Slice(result.Options, func(i, j int) bool {
		left, right := catalogue[result.Options[i].Code], catalogue[result.Options[j].Code]
		if left.SortOrder != right.SortOrder {
			return left.SortOrder < right.SortOrder
		}
		return left.Code < right.Code
	})
	for selection, profile := range profiles {
		profile.ProductIDs = sortedPhotoOptionProductIDs(profileProducts[selection])
		profile.ProductCount = len(profile.ProductIDs)
		result.BrandProfiles = append(result.BrandProfiles, profile)
	}
	sort.Slice(result.BrandProfiles, func(i, j int) bool {
		return photoBrandSelectionKey(result.BrandProfiles[i].Selection) < photoBrandSelectionKey(result.BrandProfiles[j].Selection)
	})
	result.EquipmentLabels = equipmentLabels(features)
	result.Signature = photoOptionContextSignature(result)
	return result
}

// The historical bank-color mapper defaults to clear. A product profile must
// instead have an explicit recognized color or an actual athermal property.
func photoOptionBrandColor(code string, athermal bool) (models.PhotoColor, bool) {
	if athermal {
		return models.PhotoColorAthermal, true
	}
	code = strings.ToUpper(strings.TrimSpace(code))
	switch code {
	case "AB", "AS", "CL", "CS", "CLEAR",
		"BA", "BB", "BL", "BR", "BS", "BLUE",
		"GA", "GB", "GC", "GN", "GR", "GS", "LG", "GREEN",
		"GY", "YA", "YC", "YS", "GRAY",
		"BZ", "ZS", "BRONZE",
		"CB", "CC", "CD", "CK", "ATHERMAL":
		return brandPhotoColor(code, false), true
	default:
		return "", false
	}
}

func photoOptionParameterValue(parameter photoOptionParameter) (string, string) {
	if parameter.CatalogueCode != nil && *parameter.CatalogueCode != "" && *parameter.CatalogueCode != "unknown" {
		label := *parameter.CatalogueCode
		if parameter.CatalogueLabel != nil && *parameter.CatalogueLabel != "" {
			label = *parameter.CatalogueLabel
		}
		return *parameter.CatalogueCode, label
	}
	if parameter.IntegerValue != nil && *parameter.IntegerValue > 0 {
		value := strconv.Itoa(*parameter.IntegerValue)
		return value, value
	}
	if parameter.BooleanValue != nil && *parameter.BooleanValue {
		return "true", "Да"
	}
	if parameter.TextValue != nil && strings.TrimSpace(*parameter.TextValue) != "" {
		value := strings.TrimSpace(*parameter.TextValue)
		return value, value
	}
	return "", ""
}

func sortedPhotoOptionProductIDs(values map[int]bool) []int {
	result := make([]int, 0, len(values))
	for id := range values {
		result = append(result, id)
	}
	sort.Ints(result)
	return result
}

func containsPhotoOption(values []string, value string) bool {
	for _, current := range values {
		if current == value {
			return true
		}
	}
	return false
}

func photoBrandSelectionKey(selection models.VehicleGroupBrandPhotoSelection) string {
	value, _ := json.Marshal(selection)
	return string(value)
}

// Product identities, counts, display names and catalogue sorting are excluded:
// redistributing a product with the same semantics keeps processed photos valid.
func photoOptionContextSignature(optionContext *models.VehicleGroupPhotoOptionContext) string {
	semantics := make([]string, 0, len(optionContext.Options)+1)
	semantics = append(semantics, "glass_kind:"+optionContext.GlassKind, "has_products:"+strconv.FormatBool(optionContext.ProductCount > 0))
	for _, option := range optionContext.Options {
		semantics = append(semantics, "option:"+option.Code+":"+strconv.FormatBool(option.AllProducts))
	}
	sort.Strings(semantics)
	raw, _ := json.Marshal(semantics)
	digest := sha256.Sum256(raw)
	return hex.EncodeToString(digest[:])
}

func matchesPhotoBrandSelection(optionContext *models.VehicleGroupPhotoOptionContext, selection models.VehicleGroupBrandPhotoSelection) bool {
	if optionContext == nil {
		return false
	}
	for _, profile := range optionContext.BrandProfiles {
		if profile.Selection == selection {
			return true
		}
	}
	return false
}

func newPhotoOptionDependency(slot string, labels []string, brand *models.VehicleGroupBrandPhotoSelection, optionContext *models.VehicleGroupPhotoOptionContext) *models.PhotoOptionDependency {
	if slot == "brand_properties" {
		dependency := &models.PhotoOptionDependency{Mode: "brand"}
		if brand != nil {
			copy := *brand
			dependency.Brand = &copy
		}
		return dependency
	}
	if strings.HasPrefix(slot, "equipment_") && !strings.HasPrefix(slot, "equipment_collage_") {
		copy := append([]string(nil), labels...)
		sort.Strings(copy)
		return &models.PhotoOptionDependency{Mode: "labels", Labels: copy}
	}
	switch slot {
	case "main", "options_external", "options_inside", "glass_inside", "equipment_collage_1", "equipment_collage_2":
		dependency := &models.PhotoOptionDependency{Mode: "all"}
		if optionContext != nil {
			dependency.Signature = optionContext.Signature
		}
		return dependency
	default:
		return nil
	}
}

func photoOptionReview(slot string, settings json.RawMessage, optionContext *models.VehicleGroupPhotoOptionContext) (bool, []string) {
	expected := newPhotoOptionDependency(slot, nil, nil, optionContext)
	if expected == nil {
		return false, []string{}
	}
	if optionContext == nil || optionContext.ProductCount == 0 {
		return true, []string{"У группы нет распределённых товаров."}
	}
	var stored struct {
		Dependency       *models.PhotoOptionDependency           `json:"option_dependency"`
		Labels           []string                                `json:"labels"`
		Brand            *models.VehicleGroupBrandPhotoSelection `json:"brand"`
		EditableCaptions bool                                    `json:"editable_captions"`
		RenderingMode    string                                  `json:"rendering_mode"`
	}
	if len(settings) > 0 && json.Unmarshal(settings, &stored) != nil {
		return true, []string{"Не удалось определить опции обработанного фото."}
	}
	if slot == "options_external" && (stored.RenderingMode != "logo_only" || len(stored.Labels) != 0 || stored.EditableCaptions) {
		return true, []string{"Фото наружных опций обработано с прежними настройками. Повторите обработку без добавления текста."}
	}
	dependency := stored.Dependency
	if equipmentPhotoSlot(slot) && stored.EditableCaptions {
		expected = newPhotoOptionDependency("options_inside", nil, nil, optionContext)
	}
	if dependency == nil {
		dependency = newPhotoOptionDependency(slot, stored.Labels, stored.Brand, nil)
		if dependency.Mode == "all" {
			return true, []string{"Фото обработано до сохранения списка опций. Повторите обработку."}
		}
	}
	if dependency.Mode != expected.Mode {
		return true, []string{"Изменился состав опций обработанного фото."}
	}
	switch dependency.Mode {
	case "all":
		if dependency.Signature == "" || dependency.Signature != expected.Signature {
			return true, []string{"Изменился состав опций распределённых товаров."}
		}
	case "labels":
		missing := make([]string, 0)
		for _, label := range dependency.Labels {
			if !containsPhotoOption(optionContext.EquipmentLabels, label) {
				missing = append(missing, "Опция больше не представлена у товаров группы: "+label+".")
			}
		}
		if len(missing) > 0 {
			return true, missing
		}
	case "brand":
		if dependency.Brand == nil || !matchesPhotoBrandSelection(optionContext, *dependency.Brand) {
			return true, []string{"Комбинация бренда и свойств больше не представлена у товаров группы."}
		}
	}
	return false, []string{}
}
