package httpapi

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dronm/steklomarket/internal/services"
	"github.com/dronm/webapp"
)

func TestSavedSiteCardBindersRejectAmbiguousOrInvalidInput(t *testing.T) {
	for _, test := range []struct {
		name   string
		binder webapp.Binder
		query  string
		id     string
		slug   string
	}{
		{"repeated group", savedSiteCardListBinder(), "?vehicle_group_id=1&vehicle_group_id=2", "", ""},
		{"empty group", savedSiteCardListBinder(), "?vehicle_group_id=", "", ""},
		{"negative group", savedSiteCardListBinder(), "?vehicle_group_id=-1", "", ""},
		{"repeated kind", savedSiteCardListBinder(), "?glass_kind=windshield&glass_kind=windshield", "", ""},
		{"unknown kind", savedSiteCardListBinder(), "?glass_kind=unknown", "", ""},
		{"empty kind", savedSiteCardListBinder(), "?glass_kind=", "", ""},
		{"zero limit", savedSiteCardListBinder(), "?limit=0", "", ""},
		{"large limit", savedSiteCardListBinder(), "?limit=101", "", ""},
		{"negative offset", savedSiteCardListBinder(), "?offset=-1", "", ""},
		{"empty offset", savedSiteCardListBinder(), "?offset=", "", ""},
		{"repeated offset", savedSiteCardListBinder(), "?offset=0&offset=0", "", ""},
		{"unknown query", savedSiteCardListBinder(), "?include_deleted=1", "", ""},
		{"bad escaping", savedSiteCardListBinder(), "?glass_kind=%ZZ", "", ""},
		{"zero card", savedSiteCardIDBinder(), "", "0", ""},
		{"out of range card", savedSiteCardIDBinder(), "", "2147483648", ""},
		{"detail query", savedSiteCardIDBinder(), "?id=2", "1", ""},
		{"empty slug", savedSiteCardSlugBinder(), "", "", ""},
		{"uppercase slug", savedSiteCardSlugBinder(), "", "", "Toyota"},
		{"path slug", savedSiteCardSlugBinder(), "", "", "../card"},
		{"nonascii slug", savedSiteCardSlugBinder(), "", "", "тойота"},
		{"repeated separator slug", savedSiteCardSlugBinder(), "", "", "toyota--camry"},
		{"boundary separator slug", savedSiteCardSlugBinder(), "", "", "-toyota"},
		{"long slug", savedSiteCardSlugBinder(), "", "", strings.Repeat("a", 241)},
	} {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/api/site-cards"+test.query, nil)
			request.SetPathValue("id", test.id)
			request.SetPathValue("slug", test.slug)
			if _, err := test.binder(request); err == nil {
				t.Fatal("invalid input accepted")
			}
		})
	}
}

func TestSavedSiteCardListBinding(t *testing.T) {
	for _, test := range []struct {
		query string
		want  services.SiteCardListInput
	}{
		{"", services.SiteCardListInput{Limit: 50}},
		{"?vehicle_group_id=42&glass_kind=rear_glass&limit=100&offset=200", services.SiteCardListInput{VehicleGroupID: 42, GlassKind: "rear_glass", Limit: 100, Offset: 200}},
	} {
		t.Run(test.query, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/api/site-cards"+test.query, nil)
			result, err := savedSiteCardListBinder()(request)
			if err != nil {
				t.Fatal(err)
			}
			if got := result.(services.SiteCardListInput); got != test.want {
				t.Fatalf("got %#v; want %#v", got, test.want)
			}
		})
	}
}

func TestSavedSiteCardSaveBindsOnlyScope(t *testing.T) {
	for _, body := range []string{"", "{}", `{"title":"client replacement"}`, `{"cards":[]}`, "{} {}", "[]", "null", strings.Repeat(" ", 1025)} {
		t.Run(fmt.Sprintf("body=%s", body), func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/api/vehicle-groups/42/site-cards/save?glass_kind=windshield", strings.NewReader(body))
			request.SetPathValue("vehicleGroupID", "42")
			result, err := siteCardSaveBinder()(request)
			if body != "" && body != "{}" {
				if err == nil {
					t.Fatal("editable or malformed save payload accepted")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			input := result.(services.VehicleGroupPhotoScopeInput)
			if input.GroupID != 42 || input.GlassKind != "windshield" {
				t.Fatalf("unexpected scope: %#v", input)
			}
		})
	}
}

func TestSavedSiteCardSaveRejectsAmbiguousScope(t *testing.T) {
	for _, query := range []string{"", "?glass_kind=", "?glass_kind=unknown", "?glass_kind=windshield&glass_kind=rear_glass", "?glass_kind=windshield&force=true"} {
		request := httptest.NewRequest(http.MethodPost, "/api/vehicle-groups/42/site-cards/save"+query, nil)
		request.SetPathValue("vehicleGroupID", "42")
		if _, err := siteCardSaveBinder()(request); err == nil {
			t.Fatalf("invalid scope accepted: %s", query)
		}
	}
}
