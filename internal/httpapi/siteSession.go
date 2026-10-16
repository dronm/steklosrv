package httpapi

import (
	"net/http"
	"strings"

	"github.com/dronm/webapp"
)

// SiteSessionMiddleware leaves the public catalogue independent of session
// storage. All administration routes and mutation requests keep the existing
// session resolver, including its normal authentication and cookie behavior.
func SiteSessionMiddleware(resolver webapp.SessionResolver) webapp.Middleware {
	return func(next http.Handler) http.Handler {
		withSession := webapp.SessionMiddleware(resolver)(next)
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if (r.Method == http.MethodGet || r.Method == http.MethodHead) &&
				(r.URL.Path == "/api/site/cards" || strings.HasPrefix(r.URL.Path, "/api/site/cards/")) {
				w.Header().Set("Cache-Control", "no-store")
				next.ServeHTTP(w, r)
				return
			}
			withSession.ServeHTTP(w, r)
		})
	}
}
