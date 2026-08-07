package httpapi

import "github.com/dronm/webapp"

func productParseCurrentRoutes(api *webapp.Group) {
	api.GET(
		"/product-parse-current-summaries",
		webapp.WithName("productParseCurrentSummary.list"),
		webapp.WithPermission("productParseCurrentSummary.list"),
		webapp.WithService("ProductParseCurrentSummary", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/product-parse-current-summaries/{product_parse_result_id}",
		webapp.WithName("productParseCurrentSummary.detail"),
		webapp.WithPermission("productParseCurrentSummary.detail"),
		webapp.WithService("ProductParseCurrentSummary", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[int]("product_parse_result_id")),
	)

	api.GET(
		"/product-parse-current-issues",
		webapp.WithName("productParseCurrentIssue.list"),
		webapp.WithPermission("productParseCurrentIssue.list"),
		webapp.WithService("ProductParseCurrentIssue", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/product-parse-current-issues/{issue_id}",
		webapp.WithName("productParseCurrentIssue.detail"),
		webapp.WithPermission("productParseCurrentIssue.detail"),
		webapp.WithService("ProductParseCurrentIssue", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[int64]("issue_id")),
	)
}
