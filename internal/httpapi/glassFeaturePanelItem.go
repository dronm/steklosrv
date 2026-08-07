package httpapi

import "github.com/dronm/webapp"

func glassFeaturePanelItemRoutes(api *webapp.Group) {
	api.GET(
		"/glass-feature-panel-items",
		webapp.WithName("glassFeaturePanelItem.list"),
		webapp.WithPermission("glassFeaturePanelItem.list"),
		webapp.WithService("GlassFeaturePanelItem", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)
}
