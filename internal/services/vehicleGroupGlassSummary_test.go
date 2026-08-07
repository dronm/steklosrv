package services

import (
	"testing"

	"github.com/dronm/steklomarket/internal/models"
)

func TestVehicleGroupGlassSummaryDisplayRules(t *testing.T) {
	if got := protectionSummary(true, false); got != "атерм." {
		t.Fatalf("unexpected athermal summary %q", got)
	}
	if got := protectionSummary(false, true); got != "детерм." {
		t.Fatalf("unexpected determal summary %q", got)
	}
	if got := protectionSummary(true, true); got != "атерм., детерм." {
		t.Fatalf("unexpected combined protection summary %q", got)
	}
	if got := rainLightSensorSummary(true, true); got != "+ ДС" {
		t.Fatalf("unexpected rain/light summary %q", got)
	}
	if got := rainLightSensorSummary(false, true); got != "ДС" {
		t.Fatalf("unexpected light-only summary %q", got)
	}
	if got := cameraCountSummary(true, nil); got != "?" {
		t.Fatalf("unexpected missing camera count summary %q", got)
	}
	count := 2
	if got := cameraCountSummary(true, &count); got != "2" {
		t.Fatalf("unexpected camera count summary %q", got)
	}
	if got := fullHeatSummary(true, true); got != "покрытие, нити" {
		t.Fatalf("unexpected full-heating summary %q", got)
	}

	antennaItem := vehicleGroupGlassSummaryProductRow{
		Antenna:    true,
		EraAntenna: true,
		GPSAntenna: true,
		TVAntenna:  true,
	}
	if got := antennaSummary(antennaItem); got != "антенна, ЭРА, GPS, TV" {
		t.Fatalf("unexpected antenna summary %q", got)
	}

	left := "L"
	right := "R"
	if got := steeringSummary(&left); got != "LHD" {
		t.Fatalf("unexpected L steering summary %q", got)
	}
	if got := steeringSummary(&right); got != "RHD" {
		t.Fatalf("unexpected R steering summary %q", got)
	}
}

func TestVehicleGroupGlassSummaryRowBuilderAggregatesOnlyEurocodes(t *testing.T) {
	firstEurocode := "8428-FIRST"
	secondEurocode := "8428-SECOND"
	builder := newVehicleGroupGlassSummaryRowBuilder(vehicleGroupGlassSummaryProductRow{
		ProductClassCode: "OEM",
		BindingID:        1,
		ProductID:        10,
		Eurocode:         &firstEurocode,
		Acoustic:         true,
		Brand:            "First brand",
		ArticleNum:       "A-1",
	})
	builder.add(vehicleGroupGlassSummaryProductRow{
		ProductClassCode: "OEM",
		BindingID:        1,
		ProductID:        10,
		Eurocode:         &firstEurocode,
	})
	builder.add(vehicleGroupGlassSummaryProductRow{
		ProductClassCode: "OEM",
		BindingID:        2,
		ProductID:        20,
		Eurocode:         &secondEurocode,
		Acoustic:         false,
		Brand:            "Second brand",
		ArticleNum:       "A-2",
	})

	builder.row.Cells["eurocode"] = firstEurocode + ", " + secondEurocode
	if got := builder.row.RepresentativeProductID; got != 10 {
		t.Fatalf("unexpected representative product %d", got)
	}
	if got := builder.row.Cells["acoustic"]; got != "+" {
		t.Fatalf("representative product values were replaced: %q", got)
	}
	if got := builder.row.Cells["brand"]; got != "First brand" {
		t.Fatalf("representative brand was replaced: %q", got)
	}
	if len(builder.row.ProductIDs) != 2 || len(builder.row.BindingIDs) != 2 {
		t.Fatalf("unexpected aggregated ids: %#v", builder.row)
	}
}

var _ models.VehicleGroupGlassSummaryRow
