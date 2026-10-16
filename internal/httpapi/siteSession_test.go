package httpapi

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dronm/session"
	"github.com/dronm/webapp"
)

func TestPublicSiteCardReadsBypassUnavailableSessionStorage(t *testing.T) {
	resolverCalls, permissionCalls := 0, 0
	routes := BuildRoutes()
	for index := range routes {
		routes[index].Handler = func(w http.ResponseWriter, r *http.Request) {
			if webapp.SessionFromContext(r.Context()) != nil {
				t.Error("public request unexpectedly resolved a session")
			}
			w.WriteHeader(http.StatusOK)
		}
	}
	router := webapp.MustBuildRouter(&webapp.AppContext{
		PermissionChecker: func(_ *http.Request, _ string) error {
			permissionCalls++
			return webapp.Unauthorized("authentication required", nil)
		},
	}, routes, SiteSessionMiddleware(func(w http.ResponseWriter, _ *http.Request) (session.Session, error) {
		resolverCalls++
		http.SetCookie(w, &http.Cookie{Name: "unexpected-session", Value: "test"})
		return nil, errors.New("session storage unavailable")
	}))
	for _, path := range []string{"/api/site/cards", "/api/site/cards?limit=1", "/api/site/cards/toyota-camry", "/api/site/cards/revisions"} {
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			t.Run(method+" "+path, func(t *testing.T) {
				response := httptest.NewRecorder()
				router.ServeHTTP(response, httptest.NewRequest(method, path, nil))
				if response.Code != http.StatusOK {
					t.Fatalf("public request depends on session storage: status %d", response.Code)
				}
				if response.Header().Get("Cache-Control") != "no-store" {
					t.Error("public response permits stale publication caching")
				}
				if len(response.Result().Cookies()) != 0 {
					t.Error("public request created a session cookie")
				}
			})
		}
	}
	if resolverCalls != 0 || permissionCalls != 0 {
		t.Fatalf("public reads called session resolver %d times and permission checker %d times", resolverCalls, permissionCalls)
	}
}

func TestSiteSessionMiddlewareNeverBypassesAdministrativeOrMutationRequests(t *testing.T) {
	for _, test := range []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/site-cards"},
		{http.MethodGet, "/api/site-cards/42"},
		{http.MethodGet, "/api/site-cards/42/revisions"},
		{http.MethodGet, "/api/site-card-slugs/toyota-camry"},
		{http.MethodHead, "/api/site-cards/42"},
		{http.MethodPost, "/api/site-cards/42/publish"},
		{http.MethodPost, "/api/site-cards/42/unpublish"},
		{http.MethodPost, "/api/vehicle-groups/42/site-cards/save?glass_kind=windshield"},
		{http.MethodPost, "/api/vehicle-groups/42/site-cards/check?glass_kind=windshield"},
		{http.MethodPost, "/api/site/cards"},
		{http.MethodPut, "/api/site/cards/toyota-camry"},
		{http.MethodPatch, "/api/site/cards/toyota-camry"},
		{http.MethodDelete, "/api/site/cards/toyota-camry"},
		{http.MethodOptions, "/api/site/cards"},
		{http.MethodGet, "/api/site/cards-admin"},
		{http.MethodGet, "/api/site/card"},
		{http.MethodGet, "/api/site/cardsx/toyota-camry"},
		{http.MethodGet, "/api/site/cards%2Dadmin"},
	} {
		t.Run(test.method+" "+test.path, func(t *testing.T) {
			called := false
			handler := SiteSessionMiddleware(func(_ http.ResponseWriter, _ *http.Request) (session.Session, error) {
				called = true
				return nil, webapp.Unauthorized("authentication required", nil)
			})(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				t.Error("private or mutation request bypassed its session resolver")
				w.WriteHeader(http.StatusNoContent)
			}))
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(test.method, test.path, nil))
			if !called || response.Code != http.StatusUnauthorized {
				t.Fatalf("resolver called = %t; status = %d", called, response.Code)
			}
		})
	}
}

type sitePublicationTestSession struct {
	session.Session
	flushed int
}

func (s *sitePublicationTestSession) Flush() error {
	s.flushed++
	return nil
}

func TestSitePublicationRoutesKeepSessionAndPermissionGates(t *testing.T) {
	for _, test := range []struct {
		path       string
		permission string
	}{
		{"/api/site-cards/42/publish", "siteCard.publish"},
		{"/api/site-cards/42/unpublish", "siteCard.unpublish"},
		{"/api/vehicle-groups/42/site-cards/check?glass_kind=windshield", "siteCard.check"},
	} {
		for _, deny := range []bool{true, false} {
			t.Run(test.permission+map[bool]string{true: "/forbidden", false: "/allowed"}[deny], func(t *testing.T) {
				sess := &sitePublicationTestSession{}
				resolverCalls, permissionCalls, handlerCalls := 0, 0, 0
				routes := BuildRoutes()
				for index := range routes {
					routes[index].Handler = func(w http.ResponseWriter, _ *http.Request) {
						handlerCalls++
						w.WriteHeader(http.StatusNoContent)
					}
				}
				router := webapp.MustBuildRouter(&webapp.AppContext{
					PermissionChecker: func(r *http.Request, permission string) error {
						permissionCalls++
						if permission != test.permission {
							t.Errorf("permission = %q; want %q", permission, test.permission)
						}
						if webapp.SessionFromContext(r.Context()) != sess {
							t.Error("administrative request lost its session")
						}
						if deny {
							return webapp.Forbidden("permission denied", nil)
						}
						return nil
					},
				}, routes, SiteSessionMiddleware(func(_ http.ResponseWriter, _ *http.Request) (session.Session, error) {
					resolverCalls++
					return sess, nil
				}))
				response := httptest.NewRecorder()
				router.ServeHTTP(response, httptest.NewRequest(http.MethodPost, test.path, nil))
				want, wantHandlers := http.StatusNoContent, 1
				if deny {
					want, wantHandlers = http.StatusForbidden, 0
				}
				if response.Code != want || handlerCalls != wantHandlers || resolverCalls != 1 || permissionCalls != 1 || sess.flushed != 1 {
					t.Fatalf("status %d; handler calls %d; resolver calls %d; permissions %d; flushes %d", response.Code, handlerCalls, resolverCalls, permissionCalls, sess.flushed)
				}
			})
		}
	}
}

func TestPublicSiteCardRoutesNeverRegisterMutationHandlers(t *testing.T) {
	routes := BuildRoutes()
	for index := range routes {
		routes[index].Handler = func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		}
	}
	router := webapp.MustBuildRouter(&webapp.AppContext{
		PermissionChecker: func(_ *http.Request, _ string) error { return nil },
	}, routes)
	for _, path := range []string{"/api/site/cards", "/api/site/cards/toyota-camry"} {
		for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequest(method, path, nil))
			if response.Code != http.StatusMethodNotAllowed {
				t.Errorf("%s %s status = %d; want 405", method, path, response.Code)
			}
		}
	}
}

func TestPublicSiteCardErrorsAreNotCached(t *testing.T) {
	var routes []webapp.Route
	api := webapp.NewGroup("/api", &routes)
	publicSiteCardRoutes(&api)
	for index := range routes {
		routes[index].Handler = func(w http.ResponseWriter, _ *http.Request) {
			webapp.WriteServiceError(w, webapp.NotFound("site card not found", nil))
		}
	}
	router := webapp.MustBuildRouter(nil, routes)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/site/cards/toyota-camry", nil))
	if response.Code != http.StatusNotFound || response.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("status %d; Cache-Control %q", response.Code, response.Header().Get("Cache-Control"))
	}
}
