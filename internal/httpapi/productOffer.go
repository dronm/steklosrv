package httpapi

import (
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func productOfferRoutes(api *webapp.Group) {
	api.GET(
		"/product-offers",
		webapp.WithName("productOffer.list"),
		webapp.WithPermission("productOffer.list"),
		webapp.WithService("ProductOffer", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/product-offers/{id}",
		webapp.WithName("productOffer.detail"),
		webapp.WithPermission("productOffer.detail"),
		webapp.WithService("ProductOffer", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)

	api.PATCH(
		"/product-offers/{id}",
		webapp.WithName("productOffer.update"),
		webapp.WithPermission("productOffer.update"),
		webapp.WithService("ProductOffer", "Update"),
		webapp.WithBinder(
			webapp.UpdateByPathKeysBinder[*models.ProductOfferKey, *models.ProductOfferUpdate]("id"),
		),
	)

	api.POST(
		"/product-offers/{id}/generate",
		webapp.WithName("productOffer.generate"),
		webapp.WithPermission("productOffer.generate"),
		webapp.WithService("ProductOffer", "Generate"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)

	api.GET(
		"/product-offers/{id}/drafts",
		webapp.WithName("productOfferDraft.list"),
		webapp.WithPermission("productOfferDraft.list"),
		webapp.WithService("ProductOffer", "Drafts"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)
}
