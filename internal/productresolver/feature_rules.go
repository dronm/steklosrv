package productresolver

import (
	"strings"

	"github.com/dronm/steklomarket/internal/eurocode"
	"github.com/dronm/steklomarket/internal/productsource"
)

// eurocodeFeatureRule is a version-controlled parser rule. Parser semantics
// belong in Go code so every change is reviewed, tested, and deployed together
// with the parser version that produced the result.
type eurocodeFeatureRule struct {
	FeatureCode  string
	OptionCodes  []string
	ProductKinds []eurocode.ProductKind
	EvidenceAny  []string
	Rule         string
}

var eurocodeFeatureRules = []eurocodeFeatureRule{
	{
		FeatureCode:  "silkscreen_windows",
		OptionCodes:  []string{"P"},
		ProductKinds: []eurocode.ProductKind{eurocode.ProductKindWindshield},
		Rule:         "option P on a windshield",
	},
	{
		FeatureCode: "rain_sensor",
		OptionCodes: []string{"M", "P"},
		EvidenceAny: []string{"дд", "датчик дожд"},
		Rule:        "option M or P combined with rain-sensor evidence",
	},
	{
		FeatureCode: "humidity_sensor",
		OptionCodes: []string{"O"},
		EvidenceAny: []string{"влаж", "запотев"},
		Rule:        "option O combined with humidity-sensor evidence",
	},
	{
		FeatureCode: "vin_window",
		OptionCodes: []string{"V"},
		EvidenceAny: []string{"vin"},
		Rule:        "option V combined with VIN evidence",
	},
	{
		FeatureCode: "universal_mount",
		OptionCodes: []string{"I"},
		Rule:        "option I",
	},
	{
		FeatureCode: "additional_equipment",
		OptionCodes: []string{"W"},
		EvidenceAny: []string{"оборуд", "обор-ие"},
		Rule:        "option W combined with equipment evidence",
	},
	{
		FeatureCode: "encapsulation",
		OptionCodes: []string{"Z"},
		EvidenceAny: []string{"инкапс", "молд"},
		Rule:        "option Z combined with encapsulation or moulding evidence",
	},
	{
		FeatureCode: "adas_camera",
		OptionCodes: []string{"C", "P"},
		EvidenceAny: []string{"камера", "камеры", "кам "},
		Rule:        "option C or P combined with camera evidence",
	},
	{
		FeatureCode: "wiper_heat",
		OptionCodes: []string{"H"},
		EvidenceAny: []string{"двор", "щеток", "щёток"},
		Rule:        "option H combined with wiper-heating evidence",
	},
	{
		FeatureCode: "full_heat_wire",
		OptionCodes: []string{"H"},
		EvidenceAny: []string{"полн", "full heat"},
		Rule:        "option H combined with full-heating evidence",
	},
	{
		FeatureCode: "full_heat_film",
		OptionCodes: []string{"K"},
		EvidenceAny: []string{"покрыт", "пленоч", "плёноч", "film"},
		Rule:        "option K combined with conductive-coating evidence",
	},
	{
		FeatureCode: "antenna",
		OptionCodes: []string{"A"},
		EvidenceAny: []string{"антенн", "antenna"},
		Rule:        "option A combined with antenna evidence",
	},
	{
		FeatureCode: "era_glonass_antenna",
		OptionCodes: []string{"E"},
		EvidenceAny: []string{"экстр", "эра-глонасс", "era-glonass"},
		Rule:        "option E combined with emergency-system evidence",
	},
	{
		FeatureCode: "gps_antenna",
		OptionCodes: []string{"G"},
		EvidenceAny: []string{"gps"},
		Rule:        "option G combined with GPS evidence",
	},
	{
		FeatureCode: "tv_antenna",
		OptionCodes: []string{"J"},
		EvidenceAny: []string{"tv", "тв-антенн", "телевиз"},
		Rule:        "option J combined with television-antenna evidence",
	},
}

func deriveEurocodeFeatures(
	source productsource.Product,
	facts eurocode.Facts,
) []Feature {
	text := sourceEvidenceText(source)
	result := make([]Feature, 0, len(eurocodeFeatureRules))

	for _, rule := range eurocodeFeatureRules {
		optionCodes := matchingOptionCodes(facts, rule.OptionCodes...)
		if len(optionCodes) == 0 {
			continue
		}
		if !featureRuleMatchesProductKind(rule, facts.ProductKind) {
			continue
		}
		if len(rule.EvidenceAny) > 0 && !containsAny(text, rule.EvidenceAny...) {
			continue
		}

		sourceType := DecisionSourceEurocode
		if len(rule.EvidenceAny) > 0 {
			sourceType = DecisionSourceCombinedRule
		}

		result = append(result, Feature{
			GlassFeatureCode:    rule.FeatureCode,
			Value:               true,
			EurocodeOptionCodes: optionCodes,
			Source:              sourceType,
			Rule:                rule.Rule,
		})
	}

	return result
}

func featureRuleMatchesProductKind(
	rule eurocodeFeatureRule,
	productKind eurocode.ProductKind,
) bool {
	if len(rule.ProductKinds) == 0 {
		return true
	}

	for _, allowed := range rule.ProductKinds {
		if productKind == allowed {
			return true
		}
	}

	return false
}

func matchingOptionCodes(facts eurocode.Facts, allowed ...string) []string {
	allowedSet := make(map[string]struct{}, len(allowed))
	for _, code := range allowed {
		code = strings.ToUpper(strings.TrimSpace(code))
		if code != "" {
			allowedSet[code] = struct{}{}
		}
	}

	result := make([]string, 0, len(allowedSet))
	seen := make(map[string]struct{}, len(allowedSet))
	for _, token := range facts.Tokens {
		if token.Type != eurocode.TokenTypeOption {
			continue
		}

		code := strings.ToUpper(strings.TrimSpace(token.Value))
		if _, ok := allowedSet[code]; !ok {
			continue
		}
		if _, exists := seen[code]; exists {
			continue
		}

		seen[code] = struct{}{}
		result = append(result, code)
	}

	// Synthetic callers and older tests may construct Facts with Options only.
	if len(result) == 0 {
		for _, symbol := range strings.ToUpper(facts.Options) {
			code := string(symbol)
			if _, ok := allowedSet[code]; !ok {
				continue
			}
			if _, exists := seen[code]; exists {
				continue
			}
			seen[code] = struct{}{}
			result = append(result, code)
		}
	}

	return result
}

func optionCodeEvidence(optionCodes []string) []string {
	if len(optionCodes) == 0 {
		return nil
	}

	result := make([]string, len(optionCodes))
	for index, code := range optionCodes {
		result[index] = string(eurocode.TokenTypeOption) + ":" + code
	}
	return result
}
