package httpapi

import (
	"net/http/httptest"
	"testing"

	"github.com/dronm/steklomarket/internal/services"
)

func TestSiteCardScopeBinder(t *testing.T) {
	for _, test := range []struct {
		query string
		kind  string
		valid bool
	}{
		{"", "", true},
		{"?glass_kind=windshield", "windshield", true},
		{"?glass_kind=rear_glass", "rear_glass", true},
		{"?glass_kind=side_glass", "side_glass", true},
		{"?glass_kind=other", "other", true},
		{"?glass_kind=unknown", "", false},
		{"?glass_kind=windshield&glass_kind=rear_glass", "", false},
		{"?glass_kind=windshield&glass_kind=windshield", "", false},
	} {
		t.Run(test.query, func(t *testing.T) {
			request := httptest.NewRequest("GET", "/api/vehicle-groups/42/site-cards"+test.query, nil)
			request.SetPathValue("vehicleGroupID", "42")
			bound, err := siteCardScopeBinder()(request)
			if !test.valid {
				if err == nil {
					t.Fatal("invalid or ambiguous scope accepted")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			input := bound.(services.VehicleGroupPhotoScopeInput)
			if input.GroupID != 42 || input.GlassKind != test.kind {
				t.Fatalf("scope = %#v", input)
			}
		})
	}
}
