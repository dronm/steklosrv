package httpapi

import (
	"net/http/httptest"
	"testing"

	"github.com/dronm/steklomarket/internal/models"
)

func TestAGCCarouselImageBinderScopesActionToPath(t *testing.T) {
	request := httptest.NewRequest("POST", "/", nil)
	request.SetPathValue("vehicleGroupID", "12")
	request.SetPathValue("itemID", "9223372036854775807")
	bound, err := vehicleGroupAGCCarouselImageBinder()(request)
	if err != nil {
		t.Fatal(err)
	}
	input := bound.(models.VehicleGroupAGCCarouselImageRequest)
	if input.VehicleGroupID != 12 || input.ItemID != 9223372036854775807 {
		t.Fatalf("wrong path scope: %+v", input)
	}
	for _, itemID := range []string{"", "-1", "0", "abc", "9223372036854775808"} {
		request.SetPathValue("itemID", itemID)
		if _, err := vehicleGroupAGCCarouselImageBinder()(request); err == nil {
			t.Errorf("invalid item id %q was accepted", itemID)
		}
	}
	request.SetPathValue("itemID", "1")
	request.SetPathValue("vehicleGroupID", "0")
	if _, err := vehicleGroupAGCCarouselImageBinder()(request); err == nil {
		t.Fatal("invalid vehicle group id was accepted")
	}
}
