// Package httpapi
package httpapi

import (
	"net/http"

	"github.com/dronm/webapp"
)

func BuildRoutes() []webapp.Route {
	routes := make([]webapp.Route, 0)
	api := webapp.NewGroup("/api", &routes)
	registerGeneratedRoutes(&api)

	api.GET(
		"/health",
		webapp.WithHandler(func(w http.ResponseWriter, r *http.Request) {
			_ = webapp.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
		}),
	)
	publicSiteCardRoutes(&api)
	siteCardPublicationRoutes(&api)

	mainMenuRoutes(&api)
	applicationRouteRoutes(&api)

	progAboutRoutes(&api)

	marketPlaceRoutes(&api)
	marketPlaceTemplateRoutes(&api)
	catalogueGroupRoutes(&api)
	catalogueItemRoutes(&api)
	workScheduleRoutes(&api)
	textBlockRoutes(&api)
	cardTemplateRoutes(&api)
	cardBlockRoutes(&api)
	cardTemplateBlockRoutes(&api)
	cardBlockLineRoutes(&api)

	popularityTypeRoutes(&api)
	vehicleTypeRoutes(&api)
	vehicleBrandRoutes(&api)
	vehicleBrandOriginalNumberFormatRuleRoutes(&api)
	vehicleModelRoutes(&api)
	vehicleBodyTypeRoutes(&api)
	vehicleRegionRoutes(&api)
	vehicleBodyNameRoutes(&api)
	vehiclePriceCategoryRoutes(&api)
	vehicleModelGenerationRoutes(&api)
	vehicleRoutes(&api)
	vehicleGroupRoutes(&api)
	vehicleGroupVariantRoutes(&api)
	vehicleGroupBodyRoutes(&api)
	vehicleGroupVariantTwinRoutes(&api)
	vehicleGroupGlassRoutes(&api)
	vehicleGroupPhotoRoutes(&api)
	vehicleGroupAGCCarouselRoutes(&api)
	vehicleGroupProductDistributionRoutes(&api)

	productBrandRoutes(&api)
	productBrandGlassPhotoRoutes(&api)
	productBrandGroupRoutes(&api)
	cameraCalibrationResolutionRuleRoutes(&api)
	productClassRoutes(&api)
	productKindRoutes(&api)
	supplierRoutes(&api)
	countryRoutes(&api)
	glassManufacturingTypeRoutes(&api)
	eurocodeGlassTypeRoutes(&api)
	glassMountTypeRoutes(&api)
	vehicleSteeringPositionRoutes(&api)
	sunStripColorRoutes(&api)
	glassColorRoutes(&api)
	glassChangeRoutes(&api)
	glassFeatureRoutes(&api)
	glassFeaturePanelItemRoutes(&api)
	vehicleGroupGlassSummaryColumnRoutes(&api)
	glassFeatureParameterRoutes(&api)
	glassFeatureParameterFeatureRoutes(&api)
	glassFeatureParameterValueRoutes(&api)
	originalManufactureRoutes(&api)
	productBrandArticleRoutes(&api)
	productOriginalNumberRoutes(&api)
	productFieldOverrideRoutes(&api)
	productFeatureOverrideRoutes(&api)
	productFeatureParameterRoutes(&api)
	productRoutes(&api)
	productOfferRoutes(&api)
	mediaAssetRoutes(&api)
	mediaBankEntryRoutes(&api)
	mediaBankEntryCategoryRoutes(&api)
	mediaSetRoutes(&api)
	mediaSetItemRoutes(&api)
	productVehicleGroupRoutes(&api)
	productParserRoutes(&api)
	productParserStatRoutes(&api)
	productAgcRoutes(&api)
	productParseResultRoutes(&api)
	productParseIssueRoutes(&api)
	productParseCurrentRoutes(&api)

	proxyAIRoutes(&api)

	userRoutes(&api)

	return routes
}
