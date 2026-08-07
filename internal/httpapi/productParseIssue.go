package httpapi

import (
	"github.com/dronm/webapp"
)

func productParseIssueRoutes(api *webapp.Group) {
	api.GET(
		"/product-parse-issues",
		webapp.WithName("productParseIssue.list"),
		webapp.WithPermission("productParseIssue.list"),
		webapp.WithService("ProductParseIssue", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/product-parse-issues/{id}",
		webapp.WithName("productParseIssue.detail"),
		webapp.WithPermission("productParseIssue.detail"),
		webapp.WithService("ProductParseIssue", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[int64]("id")),
	)

}
