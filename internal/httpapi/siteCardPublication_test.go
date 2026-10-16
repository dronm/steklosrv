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

func TestSiteCardPublishBindingAcceptsOnlyAnEmptyAction(t *testing.T) {
	for _, test := range []struct {
		name  string
		body  string
		valid bool
	}{
		{"empty", "", true},
		{"object", `{}`, true},
		{"whitespace", "\n { }\t", true},
		{"null object", `null`, false},
		{"legacy revision", `{"revision":3}`, false},
		{"duplicate legacy revision", `{"revision":1,"revision":2}`, false},
		{"editable content", `{"title":"replacement"}`, false},
		{"array", `[]`, false},
		{"trailing object", `{} {}`, false},
		{"trailing scalar", `{} null`, false},
		{"malformed", `{`, false},
		{"oversized", strings.Repeat(" ", 1025), false},
	} {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/api/site-cards/42/publish", strings.NewReader(test.body))
			request.SetPathValue("id", "42")
			result, err := siteCardPublishBinder()(request)
			if !test.valid {
				if err == nil {
					t.Fatal("invalid publish input accepted")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := result.(services.SiteCardPublishInput); got.CardID != 42 {
				t.Fatalf("unexpected publish input: %#v", got)
			}
		})
	}
}

func TestSiteCardPublicationBindersRejectAmbiguousScope(t *testing.T) {
	for _, test := range []struct {
		name   string
		binder webapp.Binder
		query  string
		id     string
		body   string
	}{
		{"publish zero id", siteCardPublishBinder(), "", "0", `{}`},
		{"publish overflow id", siteCardPublishBinder(), "", "2147483648", `{}`},
		{"publish query", siteCardPublishBinder(), "?revision=1", "42", `{}`},
		{"unpublish query", siteCardUnpublishBinder(), "?revision=1", "42", `{}`},
		{"unpublish unknown field", siteCardUnpublishBinder(), "", "42", `{"force":true}`},
		{"unpublish overflow id", siteCardUnpublishBinder(), "", "2147483648", `{}`},
		{"check missing kind", siteCardCheckBinder(), "", "42", `{}`},
		{"check empty kind", siteCardCheckBinder(), "?glass_kind=", "42", `{}`},
		{"check invalid kind", siteCardCheckBinder(), "?glass_kind=unknown", "42", `{}`},
		{"check repeated kind", siteCardCheckBinder(), "?glass_kind=windshield&glass_kind=windshield", "42", `{}`},
		{"check unknown query", siteCardCheckBinder(), "?glass_kind=windshield&force=1", "42", `{}`},
		{"check malformed query", siteCardCheckBinder(), "?glass_kind=%ZZ", "42", `{}`},
		{"check zero id", siteCardCheckBinder(), "?glass_kind=windshield", "0", `{}`},
		{"check overflow id", siteCardCheckBinder(), "?glass_kind=windshield", "2147483648", `{}`},
		{"check editable content", siteCardCheckBinder(), "?glass_kind=windshield", "42", `{"title":"replacement"}`},
	} {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/api/test"+test.query, strings.NewReader(test.body))
			request.SetPathValue("id", test.id)
			request.SetPathValue("vehicleGroupID", test.id)
			if _, err := test.binder(request); err == nil {
				t.Fatal("invalid publication scope accepted")
			}
		})
	}
}

func TestSiteCardCheckAndUnpublishAcceptOnlyEmptyActions(t *testing.T) {
	for _, body := range []string{"", "{}", " { } \n", "null", "[]", "{} {}", `{"revision":1}`, strings.Repeat(" ", 1025)} {
		t.Run(fmt.Sprintf("body=%q", body), func(t *testing.T) {
			for _, action := range []string{"check", "unpublish"} {
				request := httptest.NewRequest(http.MethodPost, "/api/test?glass_kind=rear_glass", strings.NewReader(body))
				request.SetPathValue("vehicleGroupID", "42")
				binder := siteCardCheckBinder()
				if action == "unpublish" {
					request.URL.RawQuery = ""
					request.SetPathValue("id", "12")
					binder = siteCardUnpublishBinder()
				}
				result, err := binder(request)
				valid := body == "" || body == "{}" || body == " { } \n"
				if !valid {
					if err == nil {
						t.Fatalf("%s accepted an editable or malformed body", action)
					}
					continue
				}
				if err != nil {
					t.Fatalf("%s: %v", action, err)
				}
				if action == "unpublish" && result.(int) != 12 {
					t.Fatalf("unexpected card id: %#v", result)
				}
				if action == "check" {
					input := result.(services.VehicleGroupPhotoScopeInput)
					if input.GroupID != 42 || input.GlassKind != "rear_glass" {
						t.Fatalf("unexpected check scope: %#v", input)
					}
				}
			}
		})
	}
}

func TestPublicSiteCardListBinding(t *testing.T) {
	for _, test := range []struct {
		query string
		want  services.PublicSiteCardListInput
	}{
		{"", services.PublicSiteCardListInput{Limit: 50}},
		{"?glass_kind=rear_glass&limit=100&offset=200", services.PublicSiteCardListInput{GlassKind: "rear_glass", Limit: 100, Offset: 200}},
	} {
		request := httptest.NewRequest(http.MethodGet, "/api/site/cards"+test.query, nil)
		result, err := publicSiteCardListBinder()(request)
		if err != nil {
			t.Fatal(err)
		}
		if got := result.(services.PublicSiteCardListInput); got != test.want {
			t.Fatalf("got %#v; want %#v", got, test.want)
		}
	}
	for _, query := range []string{
		"?vehicle_group_id=42", "?include_drafts=true", "?glass_kind=", "?glass_kind=other&glass_kind=other", "?glass_kind=unknown",
		"?limit=", "?limit=0", "?limit=101", "?limit=1&limit=1", "?offset=-1", "?offset=", "?offset=0&offset=0", "?glass_kind=%ZZ",
	} {
		t.Run(query, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/api/site/cards"+query, nil)
			if _, err := publicSiteCardListBinder()(request); err == nil {
				t.Fatalf("invalid public query accepted: %s", query)
			}
		})
	}
}
