package productsource

import (
	"errors"
	"reflect"
	"testing"

	"github.com/dronm/steklomarket/internal/eurocode"
	"github.com/dronm/steklomarket/internal/models"
)

func TestFromAGC(t *testing.T) {
	length := 1450.0
	height := 920.0
	weight := 18.75

	attrs := models.ProductAgcAttrs{
		EuroCode:    " 8428AGABLHPZ95-bgw ",
		AGCCode:     " 4179517 ",
		Name:        " Product description ",
		Href:        " https://agc.example/product ",
		Length:      &length,
		Height:      &height,
		Weight:      &weight,
		Producer:    " XYG ",
		Options:     []string{" Full heat ", "", " Silkscreen windows "},
		Color:       " Green ",
		ProductType: " Windshield ",
		TechData:    stringPointer(" Technical data from AGC "),
		Calibration: stringPointer(" dynamic calibration "),
	}

	got := FromAGC(attrs)

	want := Product{
		Source:        models.ProductSourceAgcCatalogue,
		SourceCode:    "4179517",
		ArticleNum:    "4179517",
		Supplier:      AGCSupplierName,
		RawEurocode:   "8428AGABLHPZ95-bgw",
		Eurocode:      "8428AGABLHPZ95",
		Brand:         "XYG",
		Description:   "Product description",
		TechnicalData: "Technical data from AGC",
		Calibration:   "dynamic calibration",
		Options:       []string{"Full heat", "Silkscreen windows"},
		ProductType:   "Windshield",
		Color:         "Green",
		WidthMM:       float64Pointer(1450),
		HeightMM:      float64Pointer(920),
		WeightKG:      float64Pointer(18.75),
		SourceURL:     "https://agc.example/product",
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("FromAGC() mismatch\ngot:  %#v\nwant: %#v", got, want)
	}

	if got.WidthMM == attrs.Length || got.HeightMM == attrs.Height || got.WeightKG == attrs.Weight {
		t.Fatal("FromAGC() must clone numeric pointers")
	}

	nilTechData := FromAGC(models.ProductAgcAttrs{
		EuroCode: "8428AGABLHPZ95-BGW",
		AGCCode:  "4179517",
		Producer: "XYG",
	})
	if nilTechData.TechnicalData != "" {
		t.Fatalf("FromAGC() with nil TechData = %q, want empty string", nilTechData.TechnicalData)
	}
	if nilTechData.Calibration != "" {
		t.Fatalf("FromAGC() with nil Calibration = %q, want empty string", nilTechData.Calibration)
	}
}

func TestNormalizeAGCEurocode(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{
			name: "uppercase suffix",
			raw:  "8428AGABLHPZ95-BGW",
			want: "8428AGABLHPZ95",
		},
		{
			name: "lowercase suffix",
			raw:  "8428AGABLHPZ95-bgw",
			want: "8428AGABLHPZ95",
		},
		{
			name: "surrounding whitespace",
			raw:  " 8428AGABLHPZ95-BGW ",
			want: "8428AGABLHPZ95",
		},
		{
			name: "suffix must be terminal",
			raw:  "8428AGABLHPZ95-BGW-X",
			want: "8428AGABLHPZ95-BGW-X",
		},
		{
			name: "empty",
			raw:  "   ",
			want: "",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := NormalizeAGCEurocode(test.raw); got != test.want {
				t.Fatalf("NormalizeAGCEurocode(%q) = %q, want %q", test.raw, got, test.want)
			}
		})
	}
}

func TestFromAGCEurocodeCanBeDecoded(t *testing.T) {
	source := FromAGC(models.ProductAgcAttrs{
		EuroCode: "8428AGABLHPZ95-BGW",
		AGCCode:  "4179517",
		Producer: "XYG",
	})

	decoder, err := eurocode.NewDecoder([]string{"BL", "BZ", "GN", "GY", "YD"})
	if err != nil {
		t.Fatalf("NewDecoder() error: %v", err)
	}

	facts, err := decoder.Decode(source.Eurocode)
	if err != nil {
		t.Fatalf("Decode() error: %v", err)
	}

	if facts.Normalized != "8428AGABLHPZ95" {
		t.Fatalf("Facts.Normalized = %q, want %q", facts.Normalized, "8428AGABLHPZ95")
	}
	if facts.Options != "HPZ" {
		t.Fatalf("Facts.Options = %q, want %q", facts.Options, "HPZ")
	}
}

func TestProductValidate(t *testing.T) {
	valid := Product{
		Source:     models.ProductSourceAgcCatalogue,
		SourceCode: "4179517",
		ArticleNum: "4179517",
		Brand:      "XYG",
		Supplier:   AGCSupplierName,
	}

	if err := valid.Validate(); err != nil {
		t.Fatalf("Validate() unexpected error: %v", err)
	}

	tests := []struct {
		name    string
		modify  func(*Product)
		wantErr error
	}{
		{
			name: "invalid source",
			modify: func(product *Product) {
				product.Source = "unknown"
			},
			wantErr: ErrInvalidSource,
		},
		{
			name: "missing source code",
			modify: func(product *Product) {
				product.SourceCode = " "
			},
			wantErr: ErrSourceCodeRequired,
		},
		{
			name: "missing article",
			modify: func(product *Product) {
				product.ArticleNum = ""
			},
			wantErr: ErrArticleNumRequired,
		},
		{
			name: "missing brand",
			modify: func(product *Product) {
				product.Brand = ""
			},
			wantErr: ErrBrandRequired,
		},
		{
			name: "missing supplier",
			modify: func(product *Product) {
				product.Supplier = ""
			},
			wantErr: ErrSupplierRequired,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			product := valid
			test.modify(&product)

			err := product.Validate()
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("Validate() error = %v, want errors.Is(..., %v)", err, test.wantErr)
			}
		})
	}
}

func TestProductOptionsText(t *testing.T) {
	product := Product{
		Options: []string{"Full heat", "Silkscreen windows"},
	}

	if got := product.OptionsText(); got != "Full heat, Silkscreen windows" {
		t.Fatalf("OptionsText() = %q", got)
	}
}

func float64Pointer(value float64) *float64 {
	return &value
}

func stringPointer(value string) *string {
	return &value
}
