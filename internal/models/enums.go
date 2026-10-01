package models

import "github.com/dronm/modelbind/metadata"

const (
	ModelbindEnumRoleID                             = "role_id"
	ModelbindEnumVehicleDefaultName                 = "vehicle_default_name"
	ModelbindEnumVehicleGenerationDescrType         = "vehicle_generation_descr_type"
	ModelbindEnumVehicleGenerationNumDescrType      = "vehicle_generation_num_descr_type"
	ModelbindEnumProductSource                      = "product_source"
	ModelbindEnumProductParseStatus                 = "product_parse_status"
	ModelbindEnumProductParseIssueSeverity          = "product_parse_issue_severity"
	ModelbindEnumProductParseIssueState             = "product_parse_issue_state"
	ModelbindEnumGlassFeatureSummarySection         = "glass_feature_summary_section"
	ModelbindEnumGlassFeatureParameterValueType     = "glass_feature_parameter_value_type"
	ModelbindEnumProductFeatureParameterValueSource = "product_feature_parameter_value_source"
	ModelbindEnumPhotoColor                         = "photo_color"
)

// RegisterModelbindEnums registers every application enum before model metadata
// is parsed and used concurrently.
func RegisterModelbindEnums() {
	if metadata.Enums == nil {
		metadata.Enums = make(map[string][]string, 10)
	}

	metadata.Enums[ModelbindEnumRoleID] = RoleIDValues()
	metadata.Enums[ModelbindEnumVehicleDefaultName] = VehicleDefaultNameValues()
	metadata.Enums[ModelbindEnumVehicleGenerationDescrType] = VehicleGenerationDescrTypeValues()
	metadata.Enums[ModelbindEnumVehicleGenerationNumDescrType] = VehicleGenerationNumDescrTypeValues()
	metadata.Enums[ModelbindEnumProductSource] = ProductSourceValues()
	metadata.Enums[ModelbindEnumProductParseStatus] = ProductParseStatusValues()
	metadata.Enums[ModelbindEnumProductParseIssueSeverity] = ProductParseIssueSeverityValues()
	metadata.Enums[ModelbindEnumProductParseIssueState] = ProductParseIssueStateValues()
	metadata.Enums[ModelbindEnumGlassFeatureSummarySection] = GlassFeatureSummarySectionValues()
	metadata.Enums[ModelbindEnumGlassFeatureParameterValueType] = GlassFeatureParameterValueTypeValues()
	metadata.Enums[ModelbindEnumProductFeatureParameterValueSource] = ProductFeatureParameterValueSourceValues()
	metadata.Enums[ModelbindEnumPhotoColor] = PhotoColorValues()
}
