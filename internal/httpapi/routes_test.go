package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dronm/webapp"
)

func TestBuildRoutesConstructsApplicationRouter(t *testing.T) {
	// Use the same constructor as main.run so ambiguous ServeMux patterns fail
	// here, before startup. Constructing handlers needs no database or services.
	webapp.MustBuildRouter(&webapp.AppContext{
		PermissionChecker: func(_ *http.Request, _ string) error { return nil },
	}, BuildRoutes())
}

func TestSiteCardRoutesDispatchWithoutPatternConflicts(t *testing.T) {
	routes := BuildRoutes()
	for index := range routes {
		name := routes[index].Name
		routes[index].Handler = func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Test-Route", name)
			w.Header().Set("Test-ID", r.PathValue("id"))
			w.Header().Set("Test-Slug", r.PathValue("slug"))
			w.Header().Set("Test-Group", r.PathValue("vehicleGroupID"))
			w.WriteHeader(http.StatusNoContent)
		}
	}
	permission := ""
	router := webapp.MustBuildRouter(&webapp.AppContext{
		PermissionChecker: func(_ *http.Request, value string) error {
			permission = value
			return nil
		},
	}, routes)
	for _, test := range []struct {
		method     string
		path       string
		name       string
		permission string
		id         string
		slug       string
		group      string
	}{
		{http.MethodGet, "/api/site-cards", "siteCard.list", "siteCard.list", "", "", ""},
		{http.MethodGet, "/api/site-cards/42", "siteCard.detail", "siteCard.detail", "42", "", ""},
		{http.MethodGet, "/api/site-card-slugs/revisions", "siteCard.bySlug", "siteCard.detail", "", "revisions", ""},
		{http.MethodGet, "/api/site-card-slugs/42", "siteCard.bySlug", "siteCard.detail", "", "42", ""},
		{http.MethodGet, "/api/site-card-slugs/lobovoe-steklo-toiota-kamri-2017-24-xv70", "siteCard.bySlug", "siteCard.detail", "", "lobovoe-steklo-toiota-kamri-2017-24-xv70", ""},
		{http.MethodHead, "/api/site-card-slugs/revisions", "siteCard.bySlug", "siteCard.detail", "", "revisions", ""},
		{http.MethodPost, "/api/vehicle-groups/42/site-cards/save?glass_kind=windshield", "siteCard.save", "siteCard.save", "", "", "42"},
		{http.MethodPost, "/api/vehicle-groups/42/site-cards/check?glass_kind=windshield", "siteCard.check", "siteCard.check", "", "", "42"},
		{http.MethodPost, "/api/site-cards/42/publish", "siteCard.publish", "siteCard.publish", "42", "", ""},
		{http.MethodPost, "/api/site-cards/42/unpublish", "siteCard.unpublish", "siteCard.unpublish", "42", "", ""},
		{http.MethodGet, "/api/site/cards", "siteCard.publicList", "", "", "", ""},
		{http.MethodHead, "/api/site/cards", "siteCard.publicList", "", "", "", ""},
		{http.MethodGet, "/api/site/cards/revisions", "siteCard.publicDetail", "", "", "revisions", ""},
		{http.MethodGet, "/api/site/cards/toyota-camry", "siteCard.publicDetail", "", "", "toyota-camry", ""},
		{http.MethodHead, "/api/site/cards/toyota-camry", "siteCard.publicDetail", "", "", "toyota-camry", ""},
	} {
		t.Run(test.method+" "+test.path, func(t *testing.T) {
			permission = ""
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequest(test.method, test.path, nil))
			if response.Code != http.StatusNoContent {
				t.Fatalf("unexpected status: %d", response.Code)
			}
			for header, want := range map[string]string{
				"Test-Route": test.name, "Test-ID": test.id, "Test-Slug": test.slug,
				"Test-Group": test.group,
			} {
				if got := response.Header().Get(header); got != want {
					t.Errorf("%s = %q; want %q", header, got, want)
				}
			}
			if permission != test.permission {
				t.Errorf("permission = %q; want %q", permission, test.permission)
			}
		})
	}
}

func TestSiteCardPublicationRoutesUseExpectedServicesAndPermissions(t *testing.T) {
	expected := map[string]struct {
		method     string
		pattern    string
		service    string
		permission string
	}{
		"siteCard.publish":      {http.MethodPost, "/api/site-cards/{id}/publish", "PublishSiteCard", "siteCard.publish"},
		"siteCard.unpublish":    {http.MethodPost, "/api/site-cards/{id}/unpublish", "UnpublishSiteCard", "siteCard.unpublish"},
		"siteCard.check":        {http.MethodPost, "/api/vehicle-groups/{vehicleGroupID}/site-cards/check", "CheckSiteCards", "siteCard.check"},
		"siteCard.publicList":   {http.MethodGet, "/api/site/cards", "PublicSiteCards", ""},
		"siteCard.publicDetail": {http.MethodGet, "/api/site/cards/{slug}", "PublicSiteCard", ""},
	}
	for _, route := range BuildRoutes() {
		want, found := expected[route.Name]
		if !found {
			continue
		}
		if route.Method != want.method || route.Pattern != want.pattern || route.ServiceName != "VehicleGroupPhoto" || route.ServiceFunc != want.service || route.Permission != want.permission || route.Binder == nil {
			t.Errorf("unexpected route declaration: %#v", route)
		}
		delete(expected, route.Name)
	}
	for name := range expected {
		t.Errorf("missing route %s", name)
	}
}

func TestSiteCardHistoryRoutesAreRemoved(t *testing.T) {
	routes := BuildRoutes()
	for index := range routes {
		if routes[index].Name == "siteCard.revisions" || routes[index].Name == "siteCard.revision" {
			t.Fatalf("obsolete revision route remains: %s", routes[index].Pattern)
		}
		routes[index].Handler = func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		}
	}
	router := webapp.MustBuildRouter(&webapp.AppContext{
		PermissionChecker: func(_ *http.Request, _ string) error { return nil },
	}, routes)
	for _, method := range []string{http.MethodGet, http.MethodHead} {
		for _, path := range []string{"/api/site-cards/42/revisions", "/api/site-cards/42/revisions/3"} {
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequest(method, path, nil))
			if response.Code != http.StatusNotFound {
				t.Errorf("%s %s: got %d; want 404", method, path, response.Code)
			}
		}
	}
}
