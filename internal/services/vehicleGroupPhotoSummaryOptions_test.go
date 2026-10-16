package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/dronm/ds/v4"
	"github.com/dronm/steklomarket/internal/models"
)

func photoSummaryTestColumns() []models.VehicleGroupGlassSummaryColumn {
	codes := []string{
		"product_class", "eurocode", "acoustic", "protection", "projection", "sun_strip", "steering",
		"rain_light_sensor", "humidity_sensor", "camera_count", "camera_heat", "wiper_heat", "full_heat",
		"antennas", "brand", "article_num",
	}
	columns := make([]models.VehicleGroupGlassSummaryColumn, 0, len(codes))
	for index, code := range codes {
		columns = append(columns, models.VehicleGroupGlassSummaryColumn{
			Code: code, Label: "Custom " + code, SortOrder: index * 10,
		})
	}
	return columns
}

func TestPhotoSummaryOptionsUseExactGlassesColumnsAndValues(t *testing.T) {
	strip, steering, cameraCount := "GN", "R", 2
	product := vehicleGroupGlassSummaryProductRow{
		ProductClassCode: "OEM", Acoustic: true, Athermal: true, SolarControl: true, Projection: true,
		SunStrip: &strip, Steering: &steering, RainSensor: true, LightSensor: true, HumiditySensor: true,
		Camera: true, CameraCount: &cameraCount, CameraHeat: true, WiperHeat: true,
		FullHeatWire: true, FullHeatFilm: true, Antenna: true, EraAntenna: true, GPSAntenna: true, TVAntenna: true,
		Brand: "Excluded brand", ArticleNum: "Excluded article",
	}
	columns := photoSummaryTestColumns()
	got := buildPhotoSummaryOptions(product, columns)
	want := []string{
		"+", "атерм., детерм.", "+", "GN", "RHD", "+ ДС", "+", "2", "+", "+", "покрытие, нити", "антенна, ЭРА, GPS, TV",
	}
	if len(got) != len(want) {
		t.Fatalf("expected exactly the 12 option columns, got %+v", got)
	}
	cells := summaryCells(product)
	for index, option := range got {
		column := columns[index+2]
		if option.Code != column.Code || option.Label != column.Label || option.Value != want[index] || option.Value != cells[option.Code] {
			t.Fatalf("option %d differs from its Glasses column/cell: got %+v, column %+v, want %q", index, option, column, want[index])
		}
	}
}

func TestPhotoSummaryOptionsOmitAbsentButKeepZeroAndUnknownCameraValues(t *testing.T) {
	columns := photoSummaryTestColumns()
	empty := buildPhotoSummaryOptions(vehicleGroupGlassSummaryProductRow{}, columns)
	if empty == nil || len(empty) != 0 {
		t.Fatalf("all absent options must be an empty array, got %+v", empty)
	}
	zero := 0
	for _, test := range []struct {
		count *int
		want  string
	}{{nil, "?"}, {&zero, "0"}} {
		got := buildPhotoSummaryOptions(vehicleGroupGlassSummaryProductRow{Camera: true, CameraCount: test.count}, columns)
		if len(got) != 1 || got[0].Code != "camera_count" || got[0].Value != test.want {
			t.Fatalf("present camera must retain specific count %q, got %+v", test.want, got)
		}
	}
}

func TestPhotoSummaryOptionsRespectCatalogueOrderAndExcludeOtherColumns(t *testing.T) {
	columns := []models.VehicleGroupGlassSummaryColumn{
		{Code: "camera_heat", Label: "First custom heading"},
		{Code: "brand", Label: "Brand moved between options"},
		{Code: "acoustic", Label: "Last custom heading"},
	}
	got := buildPhotoSummaryOptions(vehicleGroupGlassSummaryProductRow{
		CameraHeat: true, Acoustic: true, Brand: "Must be excluded", RainSensor: true,
	}, columns)
	want := []models.VehicleGroupPhotoSummaryOption{
		{Code: "camera_heat", Label: "First custom heading", Value: "+"},
		{Code: "acoustic", Label: "Last custom heading", Value: "+"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("summary must use only configured option columns in their exact order: got %+v, want %+v", got, want)
	}
}

func TestLoadPhotoSummaryOptionsUseLowestProductAndRetainOtherPhotoSemantics(t *testing.T) {
	projection := vehicleGroupGlassSummaryProductRow{Acoustic: true, LightSensor: true}
	projectionJSON, err := json.Marshal(projection)
	if err != nil {
		t.Fatal(err)
	}
	queryer := &photoSummaryTestQueryer{
		products: [][]any{
			photoSummaryTestProductRow(7, []byte(`[{"glass_feature_code":"rain_sensor","value":true}]`), projectionJSON),
			photoSummaryTestProductRow(9, []byte(`[{"glass_feature_code":"camera_heat","value":true}]`), []byte("null")),
		},
		columns: photoSummaryTestColumns(),
	}
	got, err := loadPhotoOptionContext(context.Background(), queryer, 4, "windshield")
	if err != nil {
		t.Fatal(err)
	}
	want := []models.VehicleGroupPhotoSummaryOption{
		{Code: "acoustic", Label: "Custom acoustic", Value: "+"},
		{Code: "rain_light_sensor", Label: "Custom rain_light_sensor", Value: "ДС"},
	}
	if got.FirstProductID == nil || *got.FirstProductID != 7 || !reflect.DeepEqual(got.SummaryOptions, want) {
		t.Fatalf("summary did not come from the lowest distributed product's Glasses projection: %+v", got)
	}
	baseline := buildPhotoOptionContext(4, []photoOptionProduct{
		{ID: 7, Features: map[string]bool{"rain_sensor": true}},
		{ID: 9, Features: map[string]bool{"camera_heat": true}},
	}, nil)
	baseline.GlassKind = "windshield"
	baseline.Signature = photoOptionContextSignature(baseline)
	if got.Signature != baseline.Signature || !reflect.DeepEqual(got.Options, baseline.Options) || !reflect.DeepEqual(got.EquipmentLabels, baseline.EquipmentLabels) {
		t.Fatal("the display-only projection changed existing photo options, signature or equipment labels")
	}
	got.SummaryOptions[0].Label = "Display edit"
	got.SummaryOptions[0].Value = "Display value edit"
	if photoOptionContextSignature(got) != baseline.Signature {
		t.Fatal("display-only table values must not invalidate processed-photo dependencies")
	}
}

func TestLoadPhotoSummaryOptionsDecodeAllSQLProjectionKeys(t *testing.T) {
	// This is the JSON shape produced by PostgreSQL to_jsonb(summary_product),
	// written independently of the Go type so missing snake_case tags are caught.
	projection := []byte(`{
		"acoustic": true, "athermal": true, "solar_control": true, "projection": true,
		"sun_strip": "GN", "steering": "L", "rain_sensor": true, "light_sensor": true,
		"humidity_sensor": true, "camera": true, "camera_count": 2, "camera_heat": true,
		"wiper_heat": true, "full_heat_wire": true, "full_heat_film": true,
		"antenna": true, "era_antenna": true, "gps_antenna": true, "tv_antenna": true
	}`)
	queryer := &photoSummaryTestQueryer{
		products: [][]any{photoSummaryTestProductRow(7, []byte(`[]`), projection)},
		columns:  photoSummaryTestColumns(),
	}
	got, err := loadPhotoOptionContext(context.Background(), queryer, 4, "windshield")
	if err != nil {
		t.Fatal(err)
	}
	want := []models.VehicleGroupPhotoSummaryOption{
		{Code: "acoustic", Label: "Custom acoustic", Value: "+"},
		{Code: "protection", Label: "Custom protection", Value: "атерм., детерм."},
		{Code: "projection", Label: "Custom projection", Value: "+"},
		{Code: "sun_strip", Label: "Custom sun_strip", Value: "GN"},
		{Code: "steering", Label: "Custom steering", Value: "LHD"},
		{Code: "rain_light_sensor", Label: "Custom rain_light_sensor", Value: "+ ДС"},
		{Code: "humidity_sensor", Label: "Custom humidity_sensor", Value: "+"},
		{Code: "camera_count", Label: "Custom camera_count", Value: "2"},
		{Code: "camera_heat", Label: "Custom camera_heat", Value: "+"},
		{Code: "wiper_heat", Label: "Custom wiper_heat", Value: "+"},
		{Code: "full_heat", Label: "Custom full_heat", Value: "покрытие, нити"},
		{Code: "antennas", Label: "Custom antennas", Value: "антенна, ЭРА, GPS, TV"},
	}
	if !reflect.DeepEqual(got.SummaryOptions, want) {
		t.Fatalf("SQL projection did not decode into all exact option values: got %+v, want %+v", got.SummaryOptions, want)
	}
}

func TestLoadPhotoSummaryOptionsErrorsAreNotReportedAsEmptyOptions(t *testing.T) {
	for _, test := range []struct {
		name       string
		projection []byte
		columnErr  error
	}{{"missing first projection", []byte("null"), nil}, {"failed column catalogue", []byte(`{}`), errors.New("catalogue unavailable")}} {
		t.Run(test.name, func(t *testing.T) {
			queryer := &photoSummaryTestQueryer{
				products: [][]any{photoSummaryTestProductRow(7, []byte(`[]`), test.projection)},
				columns:  photoSummaryTestColumns(), columnErr: test.columnErr,
			}
			if got, err := loadPhotoOptionContext(context.Background(), queryer, 4, "windshield"); err == nil || got != nil {
				t.Fatalf("invalid summary load must report an error, got %+v, %v", got, err)
			}
		})
	}
}

func TestLoadPhotoSummaryOptionsEmptyDistributionReturnsJSONArray(t *testing.T) {
	queryer := &photoSummaryTestQueryer{}
	got, err := loadPhotoOptionContext(context.Background(), queryer, 4, "windshield")
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"summary_options":[]`) || queryer.columnQueries != 0 {
		t.Fatalf("empty distribution must expose [] without querying option columns: %s, queries=%d", data, queryer.columnQueries)
	}
}

func photoSummaryTestProductRow(id int, features, projection []byte) []any {
	return []any{id, features, []byte(`[]`), 0, "", "", "", "", []byte(`[]`), []byte(`[]`), projection}
}

type photoSummaryTestQueryer struct {
	products      [][]any
	columns       []models.VehicleGroupGlassSummaryColumn
	productClosed bool
	columnQueries int
	columnErr     error
}

func (q *photoSummaryTestQueryer) Query(_ context.Context, query string, _ ...any) (ds.Rows, error) {
	if strings.Contains(query, "FROM public.vehicle_group_glass_summary_columns") {
		q.columnQueries++
		if !q.productClosed {
			return nil, fmt.Errorf("product result is still open on the connection")
		}
		values := make([][]any, 0, len(q.columns))
		for _, column := range q.columns {
			values = append(values, []any{column.Code, column.Label, column.SortOrder, column.IsConditionable})
		}
		return &photoSummaryTestRows{values: values, index: -1}, q.columnErr
	}
	return &photoSummaryTestRows{values: q.products, index: -1, closed: &q.productClosed}, nil
}

func (q *photoSummaryTestQueryer) QueryRow(_ context.Context, _ string, _ ...any) ds.Row {
	panic("unexpected QueryRow call")
}

type photoSummaryTestRows struct {
	values [][]any
	index  int
	closed *bool
}

func (r *photoSummaryTestRows) Close() error {
	if r.closed != nil {
		*r.closed = true
	}
	return nil
}

func (r *photoSummaryTestRows) Err() error { return nil }

func (r *photoSummaryTestRows) Next() bool {
	r.index++
	return r.index < len(r.values)
}

func (r *photoSummaryTestRows) Scan(dest ...any) error {
	values := r.values[r.index]
	if len(dest) != len(values) {
		return fmt.Errorf("expected %d scan destinations, got %d", len(values), len(dest))
	}
	for index, value := range values {
		reflect.ValueOf(dest[index]).Elem().Set(reflect.ValueOf(value))
	}
	return nil
}
