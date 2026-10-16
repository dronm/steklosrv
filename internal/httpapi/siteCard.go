package httpapi

import (
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/dronm/steklomarket/internal/services"
	"github.com/dronm/webapp"
)

func siteCardRoutes(api *webapp.Group) {
	api.POST(
		"/vehicle-groups/{vehicleGroupID}/site-cards/save",
		webapp.WithName("siteCard.save"),
		webapp.WithPermission("siteCard.save"),
		webapp.WithService("VehicleGroupPhoto", "SaveSiteCards"),
		webapp.WithBinder(siteCardSaveBinder()),
	)
	api.GET(
		"/site-cards",
		webapp.WithName("siteCard.list"),
		webapp.WithPermission("siteCard.list"),
		webapp.WithService("VehicleGroupPhoto", "SavedSiteCards"),
		webapp.WithBinder(savedSiteCardListBinder()),
	)
	api.GET(
		"/site-card-slugs/{slug}",
		webapp.WithName("siteCard.bySlug"),
		webapp.WithPermission("siteCard.detail"),
		webapp.WithService("VehicleGroupPhoto", "SavedSiteCardBySlug"),
		webapp.WithBinder(savedSiteCardSlugBinder()),
	)
	api.GET(
		"/site-cards/{id}",
		webapp.WithName("siteCard.detail"),
		webapp.WithPermission("siteCard.detail"),
		webapp.WithService("VehicleGroupPhoto", "SavedSiteCard"),
		webapp.WithBinder(savedSiteCardIDBinder()),
	)

}

func siteCardSaveBinder() webapp.Binder {
	scope := siteCardScopeBinder()
	return func(r *http.Request) (any, error) {
		if err := validateSiteCardQuery(r, "glass_kind"); err != nil {
			return nil, err
		}
		if !validSiteCardGlassKind(r.URL.Query().Get("glass_kind")) {
			return nil, webapp.BadRequest("an explicit glass_kind is required", nil)
		}
		if r.Body != nil {
			data, err := io.ReadAll(io.LimitReader(r.Body, 1025))
			if err != nil || len(data) > 1024 {
				return nil, webapp.BadRequest("invalid save request body", nil)
			}
			bodyText := strings.TrimSpace(string(data))
			var body struct{}
			if bodyText != "" && (!strings.HasPrefix(bodyText, "{") || strictPhotoJSON(strings.NewReader(bodyText), &body) != nil) {
				return nil, webapp.BadRequest("save accepts no editable card content; omit the body or send an empty object", nil)
			}
		}
		return scope(r)
	}
}

func savedSiteCardListBinder() webapp.Binder {
	return func(r *http.Request) (any, error) {
		if err := validateSiteCardQuery(r, "vehicle_group_id", "glass_kind", "limit", "offset"); err != nil {
			return nil, err
		}
		limit, offset, err := siteCardPagination(r)
		if err != nil {
			return nil, err
		}
		input := services.SiteCardListInput{Limit: limit, Offset: offset}
		if raw, supplied := r.URL.Query()["vehicle_group_id"]; supplied {
			input.VehicleGroupID, err = positiveSiteCardInt(raw[0], "vehicle_group_id")
			if err != nil {
				return nil, err
			}
		}
		if raw, supplied := r.URL.Query()["glass_kind"]; supplied {
			input.GlassKind = raw[0]
			if !validSiteCardGlassKind(input.GlassKind) {
				return nil, webapp.BadRequest("unknown glass_kind", nil)
			}
		}
		return input, nil
	}
}

func savedSiteCardIDBinder() webapp.Binder {
	return func(r *http.Request) (any, error) {
		if err := validateSiteCardQuery(r); err != nil {
			return nil, err
		}
		return positiveSiteCardInt(r.PathValue("id"), "id")
	}
}

func savedSiteCardSlugBinder() webapp.Binder {
	return func(r *http.Request) (any, error) {
		if err := validateSiteCardQuery(r); err != nil {
			return nil, err
		}
		slug := r.PathValue("slug")
		if len(slug) == 0 || len(slug) > 240 || strings.Trim(slug, "abcdefghijklmnopqrstuvwxyz0123456789-") != "" || strings.HasPrefix(slug, "-") || strings.HasSuffix(slug, "-") || strings.Contains(slug, "--") {
			return nil, webapp.BadRequest("invalid site card slug", nil)
		}
		return slug, nil
	}
}

func validateSiteCardQuery(r *http.Request, allowed ...string) error {
	// ParseQuery reports malformed escaping, which URL.Query would otherwise ignore.
	values, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		return webapp.BadRequest("invalid query string", nil)
	}
	for key, entries := range values {
		known := false
		for _, candidate := range allowed {
			if key == candidate {
				known = true
				break
			}
		}
		if !known || len(entries) != 1 {
			return webapp.BadRequest("unsupported or repeated query parameter", map[string]any{"parameter": key})
		}
	}
	return nil
}

func siteCardPagination(r *http.Request) (int, int, error) {
	limit, offset := 50, 0
	if values, supplied := r.URL.Query()["limit"]; supplied {
		var err error
		limit, err = positiveSiteCardInt(values[0], "limit")
		if err != nil || limit > 100 {
			return 0, 0, webapp.BadRequest("limit must be between 1 and 100", nil)
		}
	}
	if values, supplied := r.URL.Query()["offset"]; supplied {
		var err error
		offset, err = strconv.Atoi(values[0])
		if err != nil || offset < 0 {
			return 0, 0, webapp.BadRequest("offset must be a nonnegative integer", nil)
		}
	}
	return limit, offset, nil
}

func positiveSiteCardInt(raw, name string) (int, error) {
	parsed, err := strconv.ParseInt(raw, 10, 32)
	if err != nil || parsed <= 0 {
		return 0, webapp.BadRequest(name+" must be a positive integer", nil)
	}
	return int(parsed), nil
}

func validSiteCardGlassKind(kind string) bool {
	return kind == "windshield" || kind == "rear_glass" || kind == "side_glass" || kind == "other"
}
