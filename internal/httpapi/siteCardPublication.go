package httpapi

import (
	"io"
	"net/http"
	"strings"

	"github.com/dronm/steklomarket/internal/services"
	"github.com/dronm/webapp"
)

func siteCardPublicationRoutes(api *webapp.Group) {
	api.POST(
		"/site-cards/{id}/publish",
		webapp.WithName("siteCard.publish"),
		webapp.WithPermission("siteCard.publish"),
		webapp.WithService("VehicleGroupPhoto", "PublishSiteCard"),
		webapp.WithBinder(siteCardPublishBinder()),
	)
	api.POST(
		"/site-cards/{id}/unpublish",
		webapp.WithName("siteCard.unpublish"),
		webapp.WithPermission("siteCard.unpublish"),
		webapp.WithService("VehicleGroupPhoto", "UnpublishSiteCard"),
		webapp.WithBinder(siteCardUnpublishBinder()),
	)
	api.POST(
		"/vehicle-groups/{vehicleGroupID}/site-cards/check",
		webapp.WithName("siteCard.check"),
		webapp.WithPermission("siteCard.check"),
		webapp.WithService("VehicleGroupPhoto", "CheckSiteCards"),
		webapp.WithBinder(siteCardCheckBinder()),
	)
}

func publicSiteCardRoutes(api *webapp.Group) {
	api.GET(
		"/site/cards",
		webapp.WithName("siteCard.publicList"),
		webapp.WithService("VehicleGroupPhoto", "PublicSiteCards"),
		webapp.WithBinder(publicSiteCardListBinder()),
		webapp.WithMiddleware(publicSiteCardCacheMiddleware()),
	)
	api.GET(
		"/site/cards/{slug}",
		webapp.WithName("siteCard.publicDetail"),
		webapp.WithService("VehicleGroupPhoto", "PublicSiteCard"),
		webapp.WithBinder(savedSiteCardSlugBinder()),
		webapp.WithMiddleware(publicSiteCardCacheMiddleware()),
	)
}

func siteCardPublishBinder() webapp.Binder {
	return func(r *http.Request) (any, error) {
		if err := validateSiteCardQuery(r); err != nil {
			return nil, err
		}
		id, err := positiveSiteCardInt(r.PathValue("id"), "id")
		if err != nil {
			return nil, err
		}
		if err := emptySiteCardRequestBody(r); err != nil {
			return nil, err
		}
		return services.SiteCardPublishInput{CardID: id}, nil
	}
}

func siteCardUnpublishBinder() webapp.Binder {
	bindID := savedSiteCardIDBinder()
	return func(r *http.Request) (any, error) {
		if err := emptySiteCardRequestBody(r); err != nil {
			return nil, err
		}
		return bindID(r)
	}
}

func siteCardCheckBinder() webapp.Binder {
	return func(r *http.Request) (any, error) {
		if err := validateSiteCardQuery(r, "glass_kind"); err != nil {
			return nil, err
		}
		kind := r.URL.Query().Get("glass_kind")
		if !validSiteCardGlassKind(kind) {
			return nil, webapp.BadRequest("an explicit glass_kind is required", nil)
		}
		id, err := positiveSiteCardInt(r.PathValue("vehicleGroupID"), "vehicleGroupID")
		if err != nil {
			return nil, err
		}
		if err := emptySiteCardRequestBody(r); err != nil {
			return nil, err
		}
		return services.VehicleGroupPhotoScopeInput{GroupID: id, GlassKind: kind}, nil
	}
}

func publicSiteCardListBinder() webapp.Binder {
	return func(r *http.Request) (any, error) {
		if err := validateSiteCardQuery(r, "glass_kind", "limit", "offset"); err != nil {
			return nil, err
		}
		limit, offset, err := siteCardPagination(r)
		if err != nil {
			return nil, err
		}
		input := services.PublicSiteCardListInput{Limit: limit, Offset: offset}
		if values, supplied := r.URL.Query()["glass_kind"]; supplied {
			input.GlassKind = values[0]
			if !validSiteCardGlassKind(input.GlassKind) {
				return nil, webapp.BadRequest("unknown glass_kind", nil)
			}
		}
		return input, nil
	}
}

func siteCardRequestBody(r *http.Request) ([]byte, error) {
	if r.Body == nil {
		return nil, nil
	}
	data, err := io.ReadAll(io.LimitReader(r.Body, 1025))
	if err != nil || len(data) > 1024 {
		return nil, webapp.BadRequest("invalid site card request body", nil)
	}
	return data, nil
}

func emptySiteCardRequestBody(r *http.Request) error {
	data, err := siteCardRequestBody(r)
	if err != nil {
		return err
	}
	text := strings.TrimSpace(string(data))
	var body struct{}
	if text != "" && (!strings.HasPrefix(text, "{") || strictPhotoJSON(strings.NewReader(text), &body) != nil) {
		return webapp.BadRequest("this action accepts no editable content; omit the body or send an empty object", nil)
	}
	return nil
}

func publicSiteCardCacheMiddleware() webapp.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Unpublishing must take effect immediately, including error responses.
			w.Header().Set("Cache-Control", "no-store")
			next.ServeHTTP(w, r)
		})
	}
}
