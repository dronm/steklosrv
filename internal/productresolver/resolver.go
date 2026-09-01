package productresolver

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/dronm/steklomarket/internal/eurocode"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/steklomarket/internal/productsource"
)

var (
	ErrDecoderRequired    = errors.New("Eurocode decoder is required")
	ErrRepositoryRequired = errors.New("product resolver repository is required")
)

// Decoder is implemented by eurocode.Decoder.
type Decoder interface {
	Decode(raw string) (eurocode.Facts, error)
}

// Repository resolves canonical references and validates feature-parameter values.
type Repository interface {
	FindProductBrand(
		ctx context.Context,
		value string,
		glassManufacturingTypeCode *string,
	) (ProductBrandReference, error)
	FindOriginalProductBrandID(ctx context.Context, articleNum string) (*int, error)
	FindSupplier(ctx context.Context, value string) (SupplierReference, error)
	FindProductKind(ctx context.Context, code eurocode.ProductKind) (ProductKindReference, error)
	FindGlassColorID(ctx context.Context, code string, productGroupID int, glassType eurocode.GlassType) (*int, error)
	FindSunStripColorID(
		ctx context.Context,
		code string,
		productBrandGroupID int,
		glassType eurocode.GlassType,
	) (*int, error)
	GlassChangeExists(ctx context.Context, code string) (bool, error)
	ResolveCameraCalibration(
		ctx context.Context,
		rawCalibration string,
		eurocode string,
	) (*CameraCalibrationResolution, error)
	ValidateFeatureParameterValues(
		ctx context.Context,
		featureCodes []string,
		values []models.ProductFeatureParameterResolvedValue,
	) error
}

type Resolver struct {
	decoder    Decoder
	repository Repository
}

func New(decoder Decoder, repository Repository) (*Resolver, error) {
	if decoder == nil {
		return nil, ErrDecoderRequired
	}
	if repository == nil {
		return nil, ErrRepositoryRequired
	}

	return &Resolver{
		decoder:    decoder,
		repository: repository,
	}, nil
}

func (r *Resolver) Resolve(
	ctx context.Context,
	source productsource.Product,
) (Result, error) {
	result := Result{
		Decisions: make([]Decision, 0),
		Issues:    make([]Issue, 0),
	}

	if err := source.Validate(); err != nil {
		return result, fmt.Errorf("validate source product: %w", err)
	}

	facts, err := r.decoder.Decode(source.Eurocode)
	if err != nil {
		return result, fmt.Errorf("decode Eurocode %q: %w", source.Eurocode, err)
	}
	result.Facts = facts

	kindCode, kindDecision, kindIssues := resolveProductKind(source.ProductType, facts)
	result.Decisions = append(result.Decisions, kindDecision)
	result.Issues = append(result.Issues, kindIssues...)

	kind, err := r.repository.FindProductKind(ctx, kindCode)
	if err != nil {
		return result, fmt.Errorf("resolve product kind %q: %w", kindCode, err)
	}

	manufacturingResolution := Result{}
	resolveManufacturingType(&manufacturingResolution, source, facts, kind.Code)

	brand, err := r.repository.FindProductBrand(
		ctx,
		source.Brand,
		manufacturingResolution.Product.GlassManufacturingTypeCode,
	)
	if err != nil {
		return result, fmt.Errorf("resolve product brand %q: %w", source.Brand, err)
	}

	originalProductBrandID, originalBrandDecision, err := r.resolveOriginalProductBrand(
		ctx,
		source,
		brand,
	)
	if err != nil {
		return result, err
	}

	supplier, err := r.repository.FindSupplier(ctx, source.Supplier)
	if err != nil {
		return result, fmt.Errorf("resolve supplier %q: %w", source.Supplier, err)
	}

	result.Product = newCandidate(
		source,
		facts,
		brand,
		originalProductBrandID,
		supplier,
		kind,
	)
	result.Product.GlassManufacturingTypeCode = manufacturingResolution.Product.GlassManufacturingTypeCode
	if originalBrandDecision != nil {
		result.Decisions = append(result.Decisions, *originalBrandDecision)
	}
	result.Decisions = append(result.Decisions,
		Decision{
			Field:      "product_brand_id",
			Source:     DecisionSourceReference,
			Rule:       "match source brand by code or name and manufacturing type when available",
			Value:      brand.ID,
			Evidence:   []string{source.Brand, brand.Code},
			Confidence: ConfidenceHigh,
		},
		Decision{
			Field:      "supplier_id",
			Source:     DecisionSourceReference,
			Rule:       "match source supplier by name",
			Value:      supplier.ID,
			Evidence:   []string{source.Supplier},
			Confidence: ConfidenceHigh,
		},
		Decision{
			Field:      "product_kind_id",
			Source:     DecisionSourceReference,
			Rule:       "resolve canonical product kind reference",
			Value:      kind.ID,
			Evidence:   []string{string(kind.Code)},
			Confidence: ConfidenceHigh,
		},
	)

	result.Decisions = append(result.Decisions, manufacturingResolution.Decisions...)
	resolveMountType(&result, kind.Code)
	resolveSteeringPosition(&result, source, facts, kind.Code)
	resolveProperties(&result, source, facts)
	validateEurocodeConsistency(&result, source, facts)

	if err := r.resolveReferences(ctx, &result, facts, brand.BrandGroupID); err != nil {
		return result, err
	}
	resolveFeatures(&result, source, facts)
	if err := r.resolveCameraCalibration(ctx, &result, source, facts); err != nil {
		return result, err
	}
	featureCodes := make([]string, 0, len(result.Product.Features))
	for _, feature := range result.Product.Features {
		featureCodes = append(featureCodes, feature.GlassFeatureCode)
	}
	if err := r.repository.ValidateFeatureParameterValues(
		ctx,
		featureCodes,
		result.Product.FeatureParameterValues,
	); err != nil {
		return result, fmt.Errorf("validate feature parameter values: %w", err)
	}

	return result, nil
}

func (r *Resolver) resolveOriginalProductBrand(
	ctx context.Context,
	source productsource.Product,
	brand ProductBrandReference,
) (*int, *Decision, error) {
	originalBrandID, err := r.repository.FindOriginalProductBrandID(ctx, source.ArticleNum)
	if err != nil {
		return nil, nil, fmt.Errorf(
			"resolve original product brand for article %q: %w",
			source.ArticleNum,
			err,
		)
	}
	if originalBrandID != nil {
		return originalBrandID, &Decision{
			Field:      "original_product_brand_id",
			Source:     DecisionSourceReference,
			Rule:       "match article_num in original_manufactures",
			Value:      *originalBrandID,
			Evidence:   []string{source.ArticleNum},
			Confidence: ConfidenceHigh,
		}, nil
	}

	if source.Source == models.ProductSourceAgcCatalogue {
		// TODO: Add other AGC original-manufacturer detection conditions here.
		if strings.Contains(strings.ToUpper(source.Description), "OEM") {
			originalBrandID := brand.ID
			return &originalBrandID, &Decision{
				Field:      "original_product_brand_id",
				Source:     DecisionSourceSourceData,
				Rule:       "AGC product name contains OEM",
				Value:      brand.ID,
				Evidence:   []string{source.Description, brand.Code},
				Confidence: ConfidenceMedium,
			}, nil
		}
	}

	return nil, nil, nil
}

func newCandidate(
	source productsource.Product,
	facts eurocode.Facts,
	brand ProductBrandReference,
	originalProductBrandID *int,
	supplier SupplierReference,
	kind ProductKindReference,
) Candidate {
	candidate := Candidate{
		ProductSource:          source.Source,
		ProductSourceCode:      source.SourceCode,
		ArticleNum:             source.ArticleNum,
		ProductBrandID:         brand.ID,
		ProductBrandCode:       brand.Code,
		OriginalProductBrandID: cloneIntPointer(originalProductBrandID),
		ProductClass:           productClasses(brand),
		SupplierID:             supplier.ID,
		ProductKindID:          kind.ID,
		ProductKindCode:        kind.Code,
		ProductWidthMM:         cloneFloat64Pointer(source.WidthMM),
		ProductHeightMM:        cloneFloat64Pointer(source.HeightMM),
		ProductWeightKG:        cloneFloat64Pointer(source.WeightKG),
		IsActive:               true,
	}

	if facts.Present {
		candidate.Eurocode = stringPointer(facts.Normalized)
		glassType := facts.GlassType
		candidate.EurocodeGlassType = &glassType
	}
	candidate.Description = optionalString(source.Description)
	candidate.SourceTechData = optionalString(source.TechnicalData)
	candidate.SourceFeatures = optionalString(source.OptionsText())
	candidate.EurocodeFeatures = optionalString(facts.Options)

	return candidate
}

func productClasses(brand ProductBrandReference) []ProductClass {
	result := make([]ProductClass, 0, 2)
	if code := strings.TrimSpace(brand.ProductClassCodeMain); code != "" {
		result = append(result, ProductClass{
			IsSelected: true,
			Code:       code,
		})
	}

	if brand.ProductClassCodeAlt != nil {
		code := strings.TrimSpace(*brand.ProductClassCodeAlt)
		if code != "" && !productClassExists(result, code) {
			result = append(result, ProductClass{Code: code})
		}
	}

	return result
}

func productClassExists(values []ProductClass, code string) bool {
	for _, value := range values {
		if value.Code == code {
			return true
		}
	}

	return false
}

func resolveProductKind(
	sourceProductType string,
	facts eurocode.Facts,
) (eurocode.ProductKind, Decision, []Issue) {
	sourceKind, sourceKindKnown := productKindFromSource(sourceProductType)
	issues := make([]Issue, 0, 1)

	if facts.Present {
		if sourceKindKnown && sourceKind != facts.ProductKind {
			issues = append(issues, Issue{
				Key:           "product_type_conflict",
				Severity:      IssueSeverityWarning,
				Code:          IssueCodeProductTypeConflict,
				Field:         "product_kind_id",
				RelatedFields: []string{"eurocode", "source_product_type"},
				Message: fmt.Sprintf(
					"Тип товара по еврокоду (%s) не совпадает с типом из источника «%s» (%s).",
					facts.ProductKind,
					sourceProductType,
					sourceKind,
				),
				Details: map[string]any{
					"eurocode_glass_type":   facts.GlassType,
					"eurocode_product_kind": facts.ProductKind,
					"source_product_type":   sourceProductType,
					"source_product_kind":   sourceKind,
				},
			})
		}

		return facts.ProductKind, Decision{
			Field:      "product_kind_code",
			Source:     DecisionSourceEurocode,
			Rule:       "the fifth Eurocode character determines glass type and product kind",
			Value:      facts.ProductKind,
			Evidence:   []string{string(facts.GlassType), facts.Normalized},
			Confidence: ConfidenceHigh,
		}, issues
	}

	if sourceKindKnown {
		return sourceKind, Decision{
			Field:      "product_kind_code",
			Source:     DecisionSourceSourceData,
			Rule:       "Eurocode is absent; use normalized source product type",
			Value:      sourceKind,
			Evidence:   []string{sourceProductType},
			Confidence: ConfidenceMedium,
		}, issues
	}

	issues = append(issues, Issue{
		Key:      "unknown_source_product_type",
		Severity: IssueSeverityWarning,
		Code:     IssueCodeUnknownSourceProductType,
		Field:    "product_kind_id",
		Message:  fmt.Sprintf("Не удалось определить тип товара по значению источника «%s». Использован тип «прочее».", sourceProductType),
		Details: map[string]any{
			"source_product_type": sourceProductType,
			"fallback_kind":       eurocode.ProductKindOther,
		},
	})

	return eurocode.ProductKindOther, Decision{
		Field:      "product_kind_code",
		Source:     DecisionSourceDefault,
		Rule:       "Eurocode is absent and source product type is unknown",
		Value:      eurocode.ProductKindOther,
		Evidence:   []string{sourceProductType},
		Confidence: ConfidenceLow,
	}, issues
}

func productKindFromSource(value string) (eurocode.ProductKind, bool) {
	normalized := strings.ToLower(strings.TrimSpace(value))
	if normalized == "" {
		return "", false
	}

	switch {
	case containsAny(normalized, "ветров", "лобов", "windshield"):
		return eurocode.ProductKindWindshield, true
	case containsAny(normalized, "задн", "rear"):
		return eurocode.ProductKindRearGlass, true
	case containsAny(normalized, "боков", "side"):
		return eurocode.ProductKindSideGlass, true
	case containsAny(normalized, "молдинг", "moulding", "molding"):
		return eurocode.ProductKindMoulding, true
	case containsAny(normalized, "проч", "other"):
		return eurocode.ProductKindOther, true
	default:
		return "", false
	}
}

func resolveManufacturingType(
	result *Result,
	source productsource.Product,
	facts eurocode.Facts,
	kind eurocode.ProductKind,
) {
	var code *string
	var rule string
	var evidence []string
	confidence := ConfidenceHigh

	switch kind {
	case eurocode.ProductKindMoulding, eurocode.ProductKindOther:
		rule = "manufacturing type is not applicable to mouldings and other products"
	case eurocode.ProductKindWindshield:
		code = stringPointer("laminated")
		rule = "windshields default to laminated glass"
	case eurocode.ProductKindRearGlass, eurocode.ProductKindSideGlass:
		text := sourceEvidenceText(source)
		if facts.HasOption("K") || containsAny(text, "трипл", "laminated") {
			code = stringPointer("laminated")
			rule = "option K or source description identifies laminated glass"
			evidence = matchingEvidence(facts, text, "K", "трипл", "laminated")
			confidence = ConfidenceMedium
		} else {
			code = stringPointer("tempered")
			rule = "rear and side glass default to tempered when laminated evidence is absent"
			confidence = ConfidenceMedium
		}
	}

	result.Product.GlassManufacturingTypeCode = code
	result.Decisions = append(result.Decisions, Decision{
		Field:      "glass_manufacturing_type_code",
		Source:     DecisionSourceCombinedRule,
		Rule:       rule,
		Value:      code,
		Evidence:   evidence,
		Confidence: confidence,
	})
}

func resolveMountType(result *Result, kind eurocode.ProductKind) {
	var code *string
	var rule string

	switch kind {
	case eurocode.ProductKindWindshield,
		eurocode.ProductKindRearGlass,
		eurocode.ProductKindSideGlass:
		code = stringPointer("bonded")
		rule = "windshield, rear, and side glass default to bonded mounting"
	default:
		rule = "mount type is not applicable by default"
	}

	result.Product.GlassMountTypeCode = code
	result.Decisions = append(result.Decisions, Decision{
		Field:      "glass_mount_type_code",
		Source:     DecisionSourceDefault,
		Rule:       rule,
		Value:      code,
		Confidence: ConfidenceMedium,
	})
}

func resolveSteeringPosition(
	result *Result,
	source productsource.Product,
	facts eurocode.Facts,
	kind eurocode.ProductKind,
) {
	if kind != eurocode.ProductKindWindshield || !facts.Present {
		return
	}

	hasRHDOption := facts.HasOption("R")
	descriptionHasRHD := strings.Contains(strings.ToUpper(source.Description), "RHD")

	switch {
	case hasRHDOption && descriptionHasRHD:
		result.Product.VehicleSteeringPositionCode = stringPointer("R")
		result.Decisions = append(result.Decisions, Decision{
			Field:      "vehicle_steering_position_code",
			Source:     DecisionSourceCombinedRule,
			Rule:       "option R confirmed by RHD in source description",
			Value:      "R",
			Evidence:   []string{"Eurocode option R", "source description contains RHD"},
			Confidence: ConfidenceHigh,
		})
	case hasRHDOption != descriptionHasRHD:
		result.Issues = append(result.Issues, Issue{
			Key:           "steering_evidence_conflict",
			Severity:      IssueSeverityWarning,
			Code:          IssueCodeSteeringEvidenceConflict,
			Field:         "vehicle_steering_position_code",
			RelatedFields: []string{"eurocode_features", "description"},
			Message:       "Опция R в еврокоде и обозначение RHD в описании не подтверждают друг друга.",
			Details: map[string]any{
				"has_r_option":        hasRHDOption,
				"description_has_rhd": descriptionHasRHD,
			},
		})
	default:
		result.Product.VehicleSteeringPositionCode = stringPointer("L")
		result.Decisions = append(result.Decisions, Decision{
			Field:      "vehicle_steering_position_code",
			Source:     DecisionSourceDefault,
			Rule:       "left-hand drive is the default when no right-hand-drive evidence is present",
			Value:      "L",
			Evidence:   []string{"Eurocode has no option R", "source description does not contain RHD"},
			Confidence: ConfidenceHigh,
		})
	}
}

func resolveProperties(
	result *Result,
	source productsource.Product,
	facts eurocode.Facts,
) {
	text := sourceEvidenceText(source)
	propertyText := strings.ToLower(source.OptionsText())
	properties := make([]models.GlassProperty, 0, 5)

	if strings.Contains(propertyText, "атерм") {
		properties = append(properties, models.GlassPropertyAthermal)
		result.Decisions = append(result.Decisions, propertyDecision(
			models.GlassPropertyAthermal,
			"source properties contain атерм",
			ConfidenceHigh,
		))
	}
	if strings.Contains(propertyText, "детерм") {
		properties = append(properties, models.GlassPropertySolarControl)
		result.Decisions = append(result.Decisions, propertyDecision(
			models.GlassPropertySolarControl,
			"source properties contain детерм",
			ConfidenceHigh,
		))
	}
	if containsAny(text, "акустик", "шумоизоляц") {
		properties = append(properties, models.GlassPropertyAcoustic)
		result.Decisions = append(result.Decisions, propertyDecision(
			models.GlassPropertyAcoustic,
			"source data contains acoustic or sound-insulation terminology",
			ConfidenceMedium,
		))
	}
	if facts.HasOption("U") {
		properties = append(properties, models.GlassPropertyHUD)
		result.Decisions = append(result.Decisions, propertyDecision(
			models.GlassPropertyHUD,
			"Eurocode option U",
			ConfidenceHigh,
		))
	}
	if facts.HasOption("N") {
		properties = append(properties, models.GlassPropertyHydrophobic)
		result.Decisions = append(result.Decisions, propertyDecision(
			models.GlassPropertyHydrophobic,
			"Eurocode option N",
			ConfidenceHigh,
		))
	}

	result.Product.GlassProperty = properties
}

func propertyDecision(
	property models.GlassProperty,
	rule string,
	confidence Confidence,
) Decision {
	return Decision{
		Field:      "glass_property",
		Source:     DecisionSourceCombinedRule,
		Rule:       rule,
		Value:      property,
		Confidence: confidence,
	}
}

func (r *Resolver) resolveReferences(
	ctx context.Context,
	result *Result,
	facts eurocode.Facts,
	productGroupID int,
) error {
	if facts.ColorCode != nil {
		glassColorID, err := r.repository.FindGlassColorID(
			ctx,
			*facts.ColorCode,
			productGroupID,
			facts.GlassType,
		)
		if err != nil {
			return fmt.Errorf("resolve glass color %q: %w", *facts.ColorCode, err)
		}
		if glassColorID != nil {
			result.Product.GlassColorID = glassColorID
			result.Decisions = append(result.Decisions, referenceDecision(
				"glass_color_id",
				*glassColorID,
				"parsed Eurocode color resolved in glass_colors",
			))
		} else {
			result.Issues = append(result.Issues, unknownReferenceIssue(
				IssueCodeUnknownGlassColor,
				"glass_color_id",
				*facts.ColorCode,
			))
		}
	}

	if facts.SunStripColorCode != nil {
		sunStripColorID, err := r.repository.FindSunStripColorID(
			ctx,
			*facts.SunStripColorCode,
			productGroupID,
			facts.GlassType,
		)
		if err != nil {
			return fmt.Errorf("resolve sun-strip color %q: %w", *facts.SunStripColorCode, err)
		}
		if sunStripColorID != nil {
			result.Product.SunStripColorID = sunStripColorID
			result.Decisions = append(result.Decisions, referenceDecision(
				"sun_strip_color_id",
				*sunStripColorID,
				"parsed Eurocode sun-strip color resolved in sun_strip_colors",
			))
		} else {
			result.Issues = append(result.Issues, unknownReferenceIssue(
				IssueCodeUnknownSunStripColor,
				"sun_strip_color_id",
				*facts.SunStripColorCode,
			))
		}
	}

	if facts.ChangeCode != nil {
		exists, err := r.repository.GlassChangeExists(ctx, *facts.ChangeCode)
		if err != nil {
			return fmt.Errorf("resolve glass change %q: %w", *facts.ChangeCode, err)
		}
		if exists {
			result.Product.GlassChangeCode = stringPointer(*facts.ChangeCode)
			result.Decisions = append(result.Decisions, referenceDecision(
				"glass_change_code",
				*facts.ChangeCode,
				"parsed Eurocode change exists in glass_changes",
			))
		} else {
			result.Issues = append(result.Issues, unknownReferenceIssue(
				IssueCodeUnknownGlassChange,
				"glass_change_code",
				*facts.ChangeCode,
			))
		}
	}

	return nil
}

func referenceDecision(field string, value any, rule string) Decision {
	return Decision{
		Field:      field,
		Source:     DecisionSourceReference,
		Rule:       rule,
		Value:      value,
		Evidence:   []string{fmt.Sprint(value)},
		Confidence: ConfidenceHigh,
	}
}

func unknownReferenceIssue(code IssueCode, field string, value string) Issue {
	message := fmt.Sprintf("Значение «%s» отсутствует в справочнике.", value)

	switch code {
	case IssueCodeUnknownGlassColor:
		message = fmt.Sprintf("Код цвета стекла «%s» отсутствует в справочнике.", value)
	case IssueCodeUnknownSunStripColor:
		message = fmt.Sprintf("Код цвета солнцезащитной полосы «%s» отсутствует в справочнике.", value)
	case IssueCodeUnknownGlassChange:
		message = fmt.Sprintf("Код изменения стекла «%s» отсутствует в справочнике.", value)
	}

	return Issue{
		Key:      string(code) + ":" + value,
		Severity: IssueSeverityWarning,
		Code:     code,
		Field:    field,
		Message:  message,
		Details: map[string]any{
			"value": value,
		},
	}
}

func (r *Resolver) resolveCameraCalibration(
	ctx context.Context,
	result *Result,
	source productsource.Product,
	facts eurocode.Facts,
) error {
	if !featureExists(result.Product.Features, "adas_camera") {
		return nil
	}

	rawCalibration := strings.TrimSpace(source.Calibration)
	if rawCalibration == "" {
		return nil
	}

	effectiveEurocode := strings.TrimSpace(source.Eurocode)
	if facts.Present {
		effectiveEurocode = facts.Normalized
	}

	resolution, err := r.repository.ResolveCameraCalibration(
		ctx,
		rawCalibration,
		effectiveEurocode,
	)
	if err != nil {
		return fmt.Errorf("resolve camera calibration: %w", err)
	}
	if resolution == nil {
		return nil
	}

	ruleCode := fmt.Sprintf("camera_calibration_resolution_rule:%d", resolution.RuleID)
	result.Product.FeatureParameterValues = append(
		result.Product.FeatureParameterValues,
		models.ProductFeatureParameterResolvedValue{
			ParameterCode:       "camera_calibration",
			CatalogueValueCodes: []string{resolution.ValueCode},
			Source:              models.ProductFeatureParameterValueSourceParsed,
			Rule:                ruleCode,
		},
	)

	evidence := []string{
		"agc_calibration:" + rawCalibration,
		"matched_substring:" + resolution.AGCCalibrationSubstring,
	}
	if resolution.VehicleBrandID != nil {
		evidence = append(
			evidence,
			fmt.Sprintf("vehicle_brand_id:%d", *resolution.VehicleBrandID),
		)
	}

	result.Decisions = append(result.Decisions, Decision{
		Field:      "camera_calibration",
		Source:     DecisionSourceCombinedRule,
		Rule:       ruleCode,
		Value:      resolution.ValueCode,
		Evidence:   evidence,
		Confidence: ConfidenceHigh,
	})

	return nil
}

func resolveFeatures(
	result *Result,
	source productsource.Product,
	facts eurocode.Facts,
) {
	features := make(map[string]Feature)
	for _, feature := range deriveEurocodeFeatures(source, facts) {
		features[feature.GlassFeatureCode] = feature

		confidence := ConfidenceMedium
		if feature.Source == DecisionSourceEurocode {
			confidence = ConfidenceHigh
		}
		result.Decisions = append(result.Decisions, Decision{
			Field:      "features." + feature.GlassFeatureCode,
			Source:     feature.Source,
			Rule:       feature.Rule,
			Value:      feature.Value,
			Evidence:   optionCodeEvidence(feature.EurocodeOptionCodes),
			Confidence: confidence,
		})
	}

	if result.Product.SunStripColorID != nil {
		features["sunstrip"] = Feature{
			GlassFeatureCode: "sunstrip",
			Value:            true,
			Source:           DecisionSourceEurocode,
			Rule:             "derived from resolved sun_strip_color_id",
		}
	}

	result.Product.Features = sortedFeatures(features)
	result.Product.SensCameraWindow = featureExists(result.Product.Features, "silkscreen_windows")
}

type featureEvidenceRule struct {
	FeatureCode     string
	FeatureName     string
	DescriptionKeys []string
	Options         []string
}

var featureEvidenceRules = []featureEvidenceRule{
	{
		FeatureCode:     "rain_sensor",
		FeatureName:     "датчик дождя",
		DescriptionKeys: []string{"дд"},
		Options:         []string{"P", "M"},
	},
	{
		FeatureCode:     "adas_camera",
		FeatureName:     "камера ассистентов",
		DescriptionKeys: []string{"кам"},
		Options:         []string{"P", "C"},
	},
	{
		FeatureCode:     "humidity_sensor",
		FeatureName:     "датчик влажности",
		DescriptionKeys: []string{"влаж"},
		Options:         []string{"O"},
	},
	{
		FeatureCode:     "vin_window",
		FeatureName:     "окно под VIN-номер",
		DescriptionKeys: []string{"vin"},
		Options:         []string{"V"},
	},
	{
		FeatureCode:     "additional_equipment",
		FeatureName:     "дополнительное оборудование",
		DescriptionKeys: []string{"обор"},
		Options:         []string{"W"},
	},
	{
		FeatureCode:     "encapsulation",
		FeatureName:     "капсулированный молдинг",
		DescriptionKeys: []string{"молд", "инкапс"},
		Options:         []string{"Z"},
	},
	{
		FeatureCode:     "glass_heat",
		FeatureName:     "обогрев зоны щёток или полный обогрев",
		DescriptionKeys: []string{"двор", "полн"},
		Options:         []string{"H"},
	},
	{
		FeatureCode:     "full_heat_film",
		FeatureName:     "плёночный обогрев",
		DescriptionKeys: []string{"покрыт"},
		Options:         []string{"K"},
	},
	{
		FeatureCode:     "antenna",
		FeatureName:     "антенна",
		DescriptionKeys: []string{"ант"},
		Options:         []string{"A"},
	},
	{
		FeatureCode:     "era_glonass_antenna",
		FeatureName:     "антенна системы экстренной помощи",
		DescriptionKeys: []string{"экстр"},
		Options:         []string{"E"},
	},
	{
		FeatureCode:     "gps_antenna",
		FeatureName:     "GPS-антенна",
		DescriptionKeys: []string{"gps"},
		Options:         []string{"G"},
	},
	{
		FeatureCode:     "tv_antenna",
		FeatureName:     "TV-антенна",
		DescriptionKeys: []string{"tv"},
		Options:         []string{"J"},
	},
}

func validateEurocodeConsistency(
	result *Result,
	source productsource.Product,
	facts eurocode.Facts,
) {
	if !facts.Present {
		return
	}

	validateOptionConflicts(result, facts)

	description := normalizeValidationDescription(source.Description)
	actualOptions := splitEurocodeOptions(facts.Options)
	for _, rule := range featureEvidenceRules {
		descriptionEvidence := matchingTerms(description, rule.DescriptionKeys)
		presentOptions := matchingOptions(facts, rule.Options)

		switch {
		case len(descriptionEvidence) > 0 && len(presentOptions) == 0:
			result.Issues = append(result.Issues, Issue{
				Key:           "feature_option_missing:" + rule.FeatureCode,
				Severity:      IssueSeverityError,
				Code:          IssueCodeFeatureOptionMissing,
				Blocking:      false,
				Field:         IssueFieldEurocodeFeatures,
				RelatedFields: []string{IssueFieldDescription},
				Message: fmt.Sprintf(
					"В описании найден признак «%s», но в опциях еврокода отсутствует %s.",
					rule.FeatureName,
					joinOptionsRussian(rule.Options),
				),
				Details: map[string]any{
					"rule_code":           rule.FeatureCode,
					"direction":           "description_to_eurocode",
					"feature_code":        rule.FeatureCode,
					"feature_name":        rule.FeatureName,
					"description_terms":   rule.DescriptionKeys,
					"description_matches": descriptionEvidence,
					"expected_options":    rule.Options,
					"present_options":     presentOptions,
					"actual_options":      actualOptions,
				},
			})

		case len(descriptionEvidence) == 0 && len(presentOptions) > 0:
			result.Issues = append(result.Issues, Issue{
				Key:           "feature_description_missing:" + rule.FeatureCode,
				Severity:      IssueSeverityError,
				Code:          IssueCodeFeatureDescriptionMissing,
				Blocking:      false,
				Field:         IssueFieldDescription,
				RelatedFields: []string{IssueFieldEurocodeFeatures},
				Message:       missingDescriptionMessage(presentOptions, rule.FeatureName),
				Details: map[string]any{
					"rule_code":           rule.FeatureCode,
					"direction":           "eurocode_to_description",
					"feature_code":        rule.FeatureCode,
					"feature_name":        rule.FeatureName,
					"description_terms":   rule.DescriptionKeys,
					"description_matches": descriptionEvidence,
					"expected_options":    rule.Options,
					"present_options":     presentOptions,
					"actual_options":      actualOptions,
				},
			})
		}
	}
}

func validateOptionConflicts(result *Result, facts eurocode.Facts) {
	conflicts := [][2]string{
		{"P", "M"},
		{"P", "C"},
	}

	for _, conflict := range conflicts {
		if !facts.HasOption(conflict[0]) || !facts.HasOption(conflict[1]) {
			continue
		}

		result.Issues = append(result.Issues, Issue{
			Key:           "eurocode_option_conflict:" + conflict[0] + ":" + conflict[1],
			Severity:      IssueSeverityError,
			Code:          IssueCodeEurocodeOptionConflict,
			Blocking:      false,
			Field:         IssueFieldEurocodeFeatures,
			RelatedFields: []string{"eurocode"},
			Message: fmt.Sprintf(
				"Опции еврокода %s и %s не могут использоваться одновременно.",
				conflict[0],
				conflict[1],
			),
			Details: map[string]any{
				"conflicting_options": []string{conflict[0], conflict[1]},
				"actual_options":      splitEurocodeOptions(facts.Options),
			},
		})
	}
}

func normalizeValidationDescription(value string) string {
	normalized := strings.ToLower(strings.TrimSpace(value))
	normalized = strings.ReplaceAll(normalized, "ё", "е")
	return strings.Join(strings.Fields(normalized), " ")
}

func splitEurocodeOptions(options string) []string {
	result := make([]string, 0, len(options))
	for _, option := range strings.ToUpper(strings.TrimSpace(options)) {
		result = append(result, string(option))
	}
	return result
}

func matchingTerms(value string, terms []string) []string {
	result := make([]string, 0, len(terms))
	for _, term := range terms {
		normalizedTerm := normalizeValidationDescription(term)
		if strings.Contains(value, normalizedTerm) {
			result = append(result, term)
		}
	}

	return result
}

func matchingOptions(facts eurocode.Facts, options []string) []string {
	result := make([]string, 0, len(options))
	for _, option := range options {
		if facts.HasOption(option) {
			result = append(result, option)
		}
	}

	return result
}

func missingDescriptionMessage(options []string, featureName string) string {
	if len(options) == 1 {
		return fmt.Sprintf(
			"Опция еврокода %s указывает на признак «%s», но описание его не подтверждает.",
			options[0],
			featureName,
		)
	}

	return fmt.Sprintf(
		"Опции еврокода %s указывают на признак «%s», но описание его не подтверждает.",
		strings.Join(options, ", "),
		featureName,
	)
}

func joinOptionsRussian(options []string) string {
	switch len(options) {
	case 0:
		return ""
	case 1:
		return "опция " + options[0]
	default:
		return "одна из опций: " + strings.Join(options, ", ")
	}
}

var featureSortOrder = map[string]int{
	"light_sensor":         10,
	"rain_sensor":          20,
	"humidity_sensor":      30,
	"emergency_sensor":     40,
	"adas_camera":          50,
	"camera_heat":          60,
	"wiper_heat":           70,
	"full_heat_wire":       80,
	"full_heat_film":       90,
	"era_glonass_antenna":  100,
	"antenna":              110,
	"gps_antenna":          120,
	"tv_antenna":           130,
	"vin_window":           140,
	"silkscreen_windows":   150,
	"universal_mount":      160,
	"additional_equipment": 170,
	"encapsulation":        180,
	"sunstrip":             190,
}

func sortedFeatures(values map[string]Feature) []Feature {
	result := make([]Feature, 0, len(values))
	for _, value := range values {
		result = append(result, value)
	}

	sort.Slice(result, func(i, j int) bool {
		leftOrder, leftExists := featureSortOrder[result[i].GlassFeatureCode]
		rightOrder, rightExists := featureSortOrder[result[j].GlassFeatureCode]
		if leftExists && rightExists && leftOrder != rightOrder {
			return leftOrder < rightOrder
		}
		if leftExists != rightExists {
			return leftExists
		}
		return result[i].GlassFeatureCode < result[j].GlassFeatureCode
	})

	return result
}

func featureExists(features []Feature, code string) bool {
	for _, feature := range features {
		if feature.GlassFeatureCode == code {
			return true
		}
	}

	return false
}

func sourceEvidenceText(source productsource.Product) string {
	parts := []string{
		source.Description,
		source.TechnicalData,
		source.OptionsText(),
		source.Color,
	}

	return strings.ToLower(strings.Join(parts, " "))
}

func matchingEvidence(
	facts eurocode.Facts,
	text string,
	option string,
	terms ...string,
) []string {
	result := make([]string, 0, len(terms)+1)
	if facts.HasOption(option) {
		result = append(result, "Eurocode option "+option)
	}
	for _, term := range terms {
		if strings.Contains(text, strings.ToLower(term)) {
			result = append(result, term)
		}
	}

	return result
}

func containsAny(value string, terms ...string) bool {
	for _, term := range terms {
		if strings.Contains(value, term) {
			return true
		}
	}

	return false
}

func optionalString(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}

	return &value
}

func stringPointer(value string) *string {
	return &value
}

func cloneIntPointer(value *int) *int {
	if value == nil {
		return nil
	}

	cloned := *value
	return &cloned
}

func cloneFloat64Pointer(value *float64) *float64 {
	if value == nil {
		return nil
	}

	cloned := *value
	return &cloned
}
