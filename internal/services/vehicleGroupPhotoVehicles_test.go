package services

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/dronm/ds/v4"
	"github.com/dronm/steklomarket/internal/models"
)

func TestDistinctPhotoVehiclesRetainsBodyIdentityAcrossTargets(t *testing.T) {
	t.Parallel()
	first := models.VehicleGroupPhotoVehicle{ID: 91, SourceVariantID: 10, SourceVehicleGroupID: 1, Name: "Toyota Camry / Тойота Камри"}
	second := models.VehicleGroupPhotoVehicle{ID: 31, SourceVariantID: 20, SourceVehicleGroupID: 2, Name: "Daihatsu Altis / Дайхатсу Альтис"}
	duplicate := first
	duplicate.ID = 12
	duplicate.SourceVariantID = 30
	duplicate.SourceVehicleGroupID = 3
	duplicate.Name = strings.ToUpper(first.Name)
	analogues := []models.VehicleGroupBodyAnalogue{
		{VehicleGroupVariantID: 10, PhotoVehicles: []models.VehicleGroupPhotoVehicle{first, second}},
		{VehicleGroupVariantID: 20, PhotoVehicles: []models.VehicleGroupPhotoVehicle{second, duplicate}},
	}
	vehicles := distinctPhotoVehicles(analogues)
	if len(vehicles) != 2 || vehicles[0].ID != duplicate.ID || vehicles[0].SourceVehicleGroupID != 3 || vehicles[1].ID != second.ID {
		t.Fatalf("expected one stable body identity per distinct vehicle: %+v", vehicles)
	}
	if len(distinctPhotoVehicles(nil)) != 0 {
		t.Fatal("group with no Bodies vehicles should have no photo blocks")
	}
}

func TestPhotoVehicleProjectionMatchesBodiesAndKeepsLowestDuplicateBodyID(t *testing.T) {
	t.Parallel()
	rows := photoVehicleProjectionRows()
	conn := &photoVehicleProjectionQueryer{groupID: 7, rows: rows}
	analogues, err := loadVehicleGroupBodyAnalogues(context.Background(), conn, 7)
	if err != nil {
		t.Fatal(err)
	}
	if len(analogues) != 2 || len(analogues[0].Vehicles) != 3 || len(analogues[1].Vehicles) != 3 {
		t.Fatalf("expanded Bodies descriptions changed: %+v", analogues)
	}
	vehicles := distinctPhotoVehicles(analogues)
	if len(vehicles) != 3 {
		t.Fatalf("one prefix with two bodies and a distinct analogue should produce three blocks: %+v", vehicles)
	}
	if vehicles[0].ID != 20 || vehicles[0].SourceVariantID != 20 || vehicles[0].SourceVehicleGroupID != 8 {
		t.Fatalf("duplicate descriptions should retain the lowest source body ID, including later analogue sources: %+v", vehicles[0])
	}
	if vehicles[1].ID != 91 || vehicles[2].ID != 30 {
		t.Fatalf("same-prefix body and cross-group analogue need separate body identities: %+v", vehicles)
	}
	if vehicles[0].CarName != "Toyota Camry" || vehicles[0].RussianName != "Тойота Камри" || vehicles[0].YearFrom != 2018 || vehicles[0].YearTo == nil || *vehicles[0].YearTo != 2020 {
		t.Fatalf("main-photo defaults should come from the actual source car and body years: %+v", vehicles[0])
	}
	if vehicles[2].YearTo != nil {
		t.Fatalf("open body production range was lost: %+v", vehicles[2])
	}
	want := "Toyota Camry / Тойота Камри 8 поколение (2018, 2019, 2020 годы выпуска) в кузове (XV70) 4D Sed"
	if vehicles[0].Name != want {
		t.Fatalf("heading differs from the expanded Bodies description: got %q, want %q", vehicles[0].Name, want)
	}
	for _, analogue := range analogues {
		if !conn.closed {
			t.Fatal("analogue rows were not released")
		}
		for _, description := range analogue.Vehicles {
			found := false
			for _, vehicle := range vehicles {
				found = found || strings.EqualFold(vehicle.Name, description)
			}
			if !found {
				t.Fatalf("Bodies vehicle %q is missing from Photo blocks", description)
			}
		}
	}

	rows[0].BodyName = photoVehicleString("Renamed body")
	rows[0].BodyYearFrom = intPtr(2019)
	rows[1].BodyName = photoVehicleString("Renamed body")
	rows[1].BodyYearFrom = intPtr(2019)
	renamed, err := loadVehicleGroupBodyAnalogues(context.Background(), &photoVehicleProjectionQueryer{groupID: 7, rows: rows[:4]}, 7)
	if err != nil {
		t.Fatal(err)
	}
	if got := distinctPhotoVehicles(renamed)[0]; got.ID != 20 || !strings.Contains(got.Name, "Renamed body") || got.YearFrom != 2019 {
		t.Fatalf("editing display details must not replace the body identity: %+v", got)
	}
}

func TestRequirePhotoVehicleUsesCurrentDistinctBodies(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		id   int
		want bool
	}{
		{20, true},
		{91, true},
		{30, true},
		{90, false},
		{7, false},
		{999, false},
	} {
		conn := &photoVehicleProjectionQueryer{groupID: 7, rows: photoVehicleProjectionRows()}
		err := requirePhotoVehicle(context.Background(), conn, 7, test.id)
		if (err == nil) != test.want {
			t.Fatalf("vehicle ID %d: allowed=%v, want %v (err=%v)", test.id, err == nil, test.want, err)
		}
	}
	if err := requirePhotoVehicle(context.Background(), &photoVehicleProjectionQueryer{groupID: 7}, 99, 20); err == nil {
		t.Fatal("missing owner group must not accept an analogue body")
	}
}

func photoVehicleString(value string) *string {
	return &value
}

func photoVehicleProjectionRows() []vehicleGroupBodyAnalogueDBRow {
	base := vehicleGroupBodyAnalogueDBRow{
		TargetVariantID: 10, SourceVariantID: 10, SourceVehicleGroupID: 7,
		BrandName: "Toyota", BrandNameRus: "Тойота", ModelName: "Camry", ModelNameRus: "Камри",
		GenerationNum: intPtr(8), GenerationCode: photoVehicleString("XV70"),
		YearFrom: 2017, YearTo: intPtr(2021), RegionCode: photoVehicleString("WD"),
		BodyID: intPtr(90), BodySeriesCodes: "XV70", BodyYearFrom: intPtr(2018), BodyYearTo: intPtr(2020),
		BodyTypeID: intPtr(101), BodyTypeName: photoVehicleString("4D Sed"),
	}
	duplicate := base
	duplicate.SourceVariantID, duplicate.SourceVehicleGroupID, duplicate.BodyID = 20, 8, intPtr(20)
	sport := base
	sport.BodyID, sport.BodyName = intPtr(91), photoVehicleString("GR Sport")
	other := base
	other.SourceVariantID, other.SourceVehicleGroupID, other.BodyID = 30, 9, intPtr(30)
	other.BrandName, other.BrandNameRus, other.ModelName, other.ModelNameRus = "Daihatsu", "Дайхатсу", "Altis", "Альтис"
	other.GenerationNum, other.BodyYearTo = intPtr(5), nil
	rows := []vehicleGroupBodyAnalogueDBRow{base, duplicate, sport, other}
	for _, row := range append([]vehicleGroupBodyAnalogueDBRow(nil), rows...) {
		row.TargetVariantID = 11
		rows = append(rows, row)
	}
	return rows
}

type photoVehicleProjectionQueryer struct {
	groupID int
	rows    []vehicleGroupBodyAnalogueDBRow
	closed  bool
}

func (q *photoVehicleProjectionQueryer) QueryRow(_ context.Context, _ string, args ...any) ds.Row {
	return photoVehicleExistenceRow{exists: args[0] == q.groupID}
}

func (q *photoVehicleProjectionQueryer) Query(_ context.Context, _ string, args ...any) (ds.Rows, error) {
	if args[0] != q.groupID {
		return nil, fmt.Errorf("unexpected owner group: %v", args[0])
	}
	return &photoVehicleProjectionResult{owner: q, index: -1}, nil
}

type photoVehicleExistenceRow struct {
	exists bool
}

func (r photoVehicleExistenceRow) Scan(dest ...any) error {
	*dest[0].(*bool) = r.exists
	return nil
}

type photoVehicleProjectionResult struct {
	owner *photoVehicleProjectionQueryer
	index int
}

func (r *photoVehicleProjectionResult) Close() error {
	r.owner.closed = true
	return nil
}

func (r *photoVehicleProjectionResult) Err() error {
	return nil
}

func (r *photoVehicleProjectionResult) Next() bool {
	r.index++
	return r.index < len(r.owner.rows)
}

func (r *photoVehicleProjectionResult) Scan(dest ...any) error {
	row := reflect.ValueOf(r.owner.rows[r.index])
	if row.NumField() != len(dest) {
		return fmt.Errorf("unexpected analogue field count: %d, want %d", len(dest), row.NumField())
	}
	for index, destination := range dest {
		reflect.ValueOf(destination).Elem().Set(row.Field(index))
	}
	return nil
}

func TestPhotoVehicleProjectionPreservesNullableBodyTypeAndExpandedDescription(t *testing.T) {
	t.Parallel()

	rows := photoVehicleProjectionRows()[:1]
	rows[0].BodyTypeDescription = photoVehicleString("(четырёхдверный седан) 4D Sed (Sedan)")
	rows[0].BodyTypeTitle = photoVehicleString("4D седан")
	conn := &photoVehicleProjectionQueryer{groupID: 7, rows: rows}
	analogues, err := loadVehicleGroupBodyAnalogues(context.Background(), conn, 7)
	if err != nil {
		t.Fatal(err)
	}
	got := analogues[0].PhotoVehicles[0].Name
	if !strings.HasSuffix(got, "4D Sed (Sedan) (четырёхдверный седан)") {
		t.Fatalf("expanded body description was replaced by its short name or heading: %q", got)
	}

	rows[0].BodyTypeID = nil
	rows[0].BodyTypeName = nil
	rows[0].BodyTypeTitle = nil
	rows[0].BodyTypeDescription = nil
	analogues, err = loadVehicleGroupBodyAnalogues(context.Background(), &photoVehicleProjectionQueryer{groupID: 7, rows: rows}, 7)
	if err != nil {
		t.Fatal(err)
	}
	want := "Toyota Camry / Тойота Камри 8 поколение (2018, 2019, 2020 годы выпуска) в кузове (XV70)"
	if got := analogues[0].PhotoVehicles[0].Name; got != want {
		t.Fatalf("nullable catalogue reference should retain the car and body details: got %q, want %q", got, want)
	}
}
