package models

import (
	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const glassFeatureRelation = "public.glass_features"

type GlassFeatureSummarySection string

const (
	GlassFeatureSummarySectionOption   GlassFeatureSummarySection = "option"
	GlassFeatureSummarySectionCamera   GlassFeatureSummarySection = "camera"
	GlassFeatureSummarySectionHeating  GlassFeatureSummarySection = "heating"
	GlassFeatureSummarySectionSteering GlassFeatureSummarySection = "steering"
	GlassFeatureSummarySectionProperty GlassFeatureSummarySection = "property"
	GlassFeatureSummarySectionSunstrip GlassFeatureSummarySection = "sunstrip"
)

func GlassFeatureSummarySectionValues() []string {
	return []string{
		string(GlassFeatureSummarySectionOption),
		string(GlassFeatureSummarySectionCamera),
		string(GlassFeatureSummarySectionHeating),
		string(GlassFeatureSummarySectionSteering),
		string(GlassFeatureSummarySectionProperty),
		string(GlassFeatureSummarySectionSunstrip),
	}
}

func (v GlassFeatureSummarySection) IsValid() bool {
	switch v {
	case GlassFeatureSummarySectionOption,
		GlassFeatureSummarySectionCamera,
		GlassFeatureSummarySectionHeating,
		GlassFeatureSummarySectionSteering,
		GlassFeatureSummarySectionProperty,
		GlassFeatureSummarySectionSunstrip:
		return true
	default:
		return false
	}
}

func (v GlassFeatureSummarySection) String() string {
	return string(v)
}

// GlassFeature is an editable product feature reference entry.
type GlassFeature struct {
	Code             string                     `json:"code" primaryKey:"true" required:"true"`
	NameShort        string                     `json:"name_short" required:"true"`
	Name             string                     `json:"name" required:"true"`
	Description      string                     `json:"description" required:"true"`
	SummarySection   GlassFeatureSummarySection `json:"summary_section" required:"true" enum:"glass_feature_summary_section"`
	SummarySortOrder int                        `json:"summary_sort_order" required:"true"`
}

func (m GlassFeature) Relation() string {
	return glassFeatureRelation
}

func (m GlassFeature) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

type GlassFeatureKey struct {
	Code string `json:"code" primaryKey:"true" required:"true"`
}

func (m GlassFeatureKey) Relation() string {
	return glassFeatureRelation
}

type UpdateGlassFeatureRequest struct {
	Code  string
	Input modelbind.ModelInput[*GlassFeature]
}
