package eurocode

import (
	"errors"
	"reflect"
	"testing"
)

func TestDecoderDecode(t *testing.T) {
	decoder := newTestDecoder(t)

	tests := []struct {
		name string
		raw  string
		want Facts
	}{
		{
			name: "empty eurocode",
			raw:  "   ",
			want: Facts{
				Raw:        "   ",
				Normalized: "",
				Tokens:     []Token{},
			},
		},
		{
			name: "windshield with strip options and change",
			raw:  "8428AGABLHPZ95",
			want: Facts{
				Raw:               "8428AGABLHPZ95",
				Normalized:        "8428AGABLHPZ95",
				Present:           true,
				GenerationCode:    "8428",
				GlassType:         GlassTypeWindshield,
				ProductKind:       ProductKindWindshield,
				IsGlass:           true,
				ColorCode:         pointer("GA"),
				SunStripColorCode: pointer("BL"),
				Options:           "HPZ",
				ChangeCode:        pointer("95"),
				Tokens: []Token{
					{Type: TokenTypeColor, Value: "GA", Start: 5, End: 7},
					{Type: TokenTypeSunStrip, Value: "BL", Start: 7, End: 9},
					{Type: TokenTypeOption, Value: "H", Start: 9, End: 10},
					{Type: TokenTypeOption, Value: "P", Start: 10, End: 11},
					{Type: TokenTypeOption, Value: "Z", Start: 11, End: 12},
					{Type: TokenTypeChange, Value: "95", Start: 12, End: 14},
				},
			},
		},
		{
			name: "windshield without strip",
			raw:  "8428agahv1a",
			want: Facts{
				Raw:            "8428agahv1a",
				Normalized:     "8428AGAHV1A",
				Present:        true,
				GenerationCode: "8428",
				GlassType:      GlassTypeWindshield,
				ProductKind:    ProductKindWindshield,
				IsGlass:        true,
				ColorCode:      pointer("GA"),
				Options:        "HV",
				ChangeCode:     pointer("1A"),
				Tokens: []Token{
					{Type: TokenTypeColor, Value: "GA", Start: 5, End: 7},
					{Type: TokenTypeOption, Value: "H", Start: 7, End: 8},
					{Type: TokenTypeOption, Value: "V", Start: 8, End: 9},
					{Type: TokenTypeChange, Value: "1A", Start: 9, End: 11},
				},
			},
		},
		{
			name: "unknown sun strip pair remains options",
			raw:  "8428AGAXY",
			want: Facts{
				Raw:            "8428AGAXY",
				Normalized:     "8428AGAXY",
				Present:        true,
				GenerationCode: "8428",
				GlassType:      GlassTypeWindshield,
				ProductKind:    ProductKindWindshield,
				IsGlass:        true,
				ColorCode:      pointer("GA"),
				Options:        "XY",
				Tokens: []Token{
					{Type: TokenTypeColor, Value: "GA", Start: 5, End: 7},
					{Type: TokenTypeOption, Value: "X", Start: 7, End: 8},
					{Type: TokenTypeOption, Value: "Y", Start: 8, End: 9},
				},
			},
		},
		{
			name: "side glass",
			raw:  "8428RGAP",
			want: Facts{
				Raw:            "8428RGAP",
				Normalized:     "8428RGAP",
				Present:        true,
				GenerationCode: "8428",
				GlassType:      GlassTypeRightSideGlass,
				ProductKind:    ProductKindSideGlass,
				IsGlass:        true,
				ColorCode:      pointer("GA"),
				Options:        "P",
				Tokens: []Token{
					{Type: TokenTypeColor, Value: "GA", Start: 5, End: 7},
					{Type: TokenTypeOption, Value: "P", Start: 7, End: 8},
				},
			},
		},
		{
			name: "side glass with structured descriptor",
			raw:  "AD47RGNM5FD",
			want: Facts{
				Raw:                   "AD47RGNM5FD",
				Normalized:            "AD47RGNM5FD",
				Present:               true,
				GenerationCode:        "AD47",
				GlassType:             GlassTypeRightSideGlass,
				ProductKind:           ProductKindSideGlass,
				IsGlass:               true,
				ColorCode:             pointer("GN"),
				SideGlassBodyTypeCode: pointer("M"),
				SideGlassDoorCount:    intPointer(5),
				SideGlassPositionCode: pointer("FD"),
				Tokens: []Token{
					{Type: TokenTypeColor, Value: "GN", Start: 5, End: 7},
				},
			},
		},
		{
			name: "alphanumeric generation windshield",
			raw:  "AD47AGN",
			want: Facts{
				Raw:            "AD47AGN",
				Normalized:     "AD47AGN",
				Present:        true,
				GenerationCode: "AD47",
				GlassType:      GlassTypeWindshield,
				ProductKind:    ProductKindWindshield,
				IsGlass:        true,
				ColorCode:      pointer("GN"),
				Tokens: []Token{
					{Type: TokenTypeColor, Value: "GN", Start: 5, End: 7},
				},
			},
		},
		{
			name: "moulding",
			raw:  "8428AS",
			want: Facts{
				Raw:            "8428AS",
				Normalized:     "8428AS",
				Present:        true,
				GenerationCode: "8428",
				GlassType:      GlassTypeWindshield,
				ProductKind:    ProductKindMoulding,
				IsFitting:      true,
				Tokens:         []Token{},
			},
		},
		{
			name: "accessory complect",
			raw:  "8428AK",
			want: Facts{
				Raw:            "8428AK",
				Normalized:     "8428AK",
				Present:        true,
				GenerationCode: "8428",
				GlassType:      GlassTypeWindshield,
				ProductKind:    ProductKindWindshield,
				IsGlass:        true,
				IsComplect:     true,
				Tokens:         []Token{},
			},
		},
		{
			name: "rear glass fitting",
			raw:  "8428BS",
			want: Facts{
				Raw:            "8428BS",
				Normalized:     "8428BS",
				Present:        true,
				GenerationCode: "8428",
				GlassType:      GlassTypeRearGlass,
				ProductKind:    ProductKindRearGlass,
				IsGlass:        true,
				IsFitting:      true,
				Tokens:         []Token{},
			},
		},
		{
			name: "cyrillic analogues",
			raw:  "8428АGАBLHPZ95",
			want: Facts{
				Raw:               "8428АGАBLHPZ95",
				Normalized:        "8428AGABLHPZ95",
				Present:           true,
				GenerationCode:    "8428",
				GlassType:         GlassTypeWindshield,
				ProductKind:       ProductKindWindshield,
				IsGlass:           true,
				ColorCode:         pointer("GA"),
				SunStripColorCode: pointer("BL"),
				Options:           "HPZ",
				ChangeCode:        pointer("95"),
				Tokens: []Token{
					{Type: TokenTypeColor, Value: "GA", Start: 5, End: 7},
					{Type: TokenTypeSunStrip, Value: "BL", Start: 7, End: 9},
					{Type: TokenTypeOption, Value: "H", Start: 9, End: 10},
					{Type: TokenTypeOption, Value: "P", Start: 10, End: 11},
					{Type: TokenTypeOption, Value: "Z", Start: 11, End: 12},
					{Type: TokenTypeChange, Value: "95", Start: 12, End: 14},
				},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := decoder.Decode(test.raw)
			if err != nil {
				t.Fatalf("Decode(): %v", err)
			}

			if !reflect.DeepEqual(got, test.want) {
				t.Fatalf("unexpected facts:\nwant: %#v\n got: %#v", test.want, got)
			}
		})
	}
}

func TestDecoderDecodeErrors(t *testing.T) {
	decoder := newTestDecoder(t)

	tests := []struct {
		name    string
		raw     string
		wantErr error
	}{
		{
			name:    "too short",
			raw:     "8428A",
			wantErr: ErrTooShort,
		},
		{
			name:    "regular glass without color",
			raw:     "8428AG",
			wantErr: ErrTooShort,
		},
		{
			name:    "generation must contain at least one digit",
			raw:     "ABCDAGA",
			wantErr: ErrInvalidGeneration,
		},
		{
			name:    "color must contain letters",
			raw:     "8428AG1",
			wantErr: ErrInvalidColorCode,
		},
		{
			name:    "options must contain letters",
			raw:     "8428AGAH2ZX",
			wantErr: ErrInvalidOptionCode,
		},
		{
			name:    "side glass descriptor has invalid shape",
			raw:     "AD47RGNM55D",
			wantErr: ErrInvalidSideGlassCode,
		},
		{
			name:    "unknown fifth character",
			raw:     "8428XGA",
			wantErr: ErrUnsupportedGlassType,
		},
		{
			name:    "unsupported cyrillic letter",
			raw:     "8428АGЖBLHPZ95",
			wantErr: ErrUnsupportedLetter,
		},
		{
			name:    "source-specific suffix is rejected",
			raw:     "8428AGABLHPZ95-BGW",
			wantErr: ErrInvalidCharacter,
		},
		{
			name:    "too many options",
			raw:     "8428AGAABCDEFGHJ",
			wantErr: ErrTooManyOptions,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := decoder.Decode(test.raw)
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("expected %v, got %v", test.wantErr, err)
			}
		})
	}
}

func TestDecoderGlassTypeMapping(t *testing.T) {
	decoder := newTestDecoder(t)

	tests := []struct {
		name      string
		raw       string
		wantType  GlassType
		wantKind  ProductKind
		wantGlass bool
		wantFit   bool
	}{
		{name: "windshield", raw: "8428AGN", wantType: GlassTypeWindshield, wantKind: ProductKindWindshield, wantGlass: true},
		{name: "rear glass", raw: "8428BGN", wantType: GlassTypeRearGlass, wantKind: ProductKindRearGlass, wantGlass: true},
		{name: "panoramic windshield", raw: "8428CGN", wantType: GlassTypePanoramicWindshield, wantKind: ProductKindWindshield, wantGlass: true},
		{name: "windshield fitting", raw: "8428D", wantType: GlassTypeWindshieldFitting, wantKind: ProductKindMoulding, wantFit: true},
		{name: "rear fitting", raw: "8428E", wantType: GlassTypeRearGlassFitting, wantKind: ProductKindMoulding, wantFit: true},
		{name: "flat side glass", raw: "8428FGN", wantType: GlassTypeFlatSideGlass, wantKind: ProductKindSideGlass, wantGlass: true},
		{name: "roof glass", raw: "8428GGN", wantType: GlassTypeRoofGlass, wantKind: ProductKindOther, wantGlass: true},
		{name: "flat glass fitting", raw: "8428H", wantType: GlassTypeFlatGlassFitting, wantKind: ProductKindMoulding, wantFit: true},
		{name: "left side glass", raw: "8428LGN", wantType: GlassTypeLeftSideGlass, wantKind: ProductKindSideGlass, wantGlass: true},
		{name: "left side fitting", raw: "8428M", wantType: GlassTypeLeftSideFitting, wantKind: ProductKindMoulding, wantFit: true},
		{name: "right side glass", raw: "8428RGN", wantType: GlassTypeRightSideGlass, wantKind: ProductKindSideGlass, wantGlass: true},
		{name: "right side fitting", raw: "8428T", wantType: GlassTypeRightSideFitting, wantKind: ProductKindMoulding, wantFit: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			facts, err := decoder.Decode(test.raw)
			if err != nil {
				t.Fatalf("Decode(): %v", err)
			}
			if facts.GlassType != test.wantType {
				t.Fatalf("GlassType = %q, want %q", facts.GlassType, test.wantType)
			}
			if facts.ProductKind != test.wantKind {
				t.Fatalf("ProductKind = %q, want %q", facts.ProductKind, test.wantKind)
			}
			if facts.IsGlass != test.wantGlass {
				t.Fatalf("IsGlass = %v, want %v", facts.IsGlass, test.wantGlass)
			}
			if facts.IsFitting != test.wantFit {
				t.Fatalf("IsFitting = %v, want %v", facts.IsFitting, test.wantFit)
			}
		})
	}
}

func TestFactsHasOption(t *testing.T) {
	facts := Facts{Options: "HPZ"}

	if !facts.HasOption("p") {
		t.Fatal("expected option P to exist")
	}
	if facts.HasOption("M") {
		t.Fatal("did not expect option M")
	}
	if facts.HasOption("HP") {
		t.Fatal("multi-character option lookup must be rejected")
	}
}

func TestNewDecoderRejectsInvalidSunStripCode(t *testing.T) {
	_, err := NewDecoder([]string{"B-"})
	if !errors.Is(err, ErrInvalidSunStripCode) {
		t.Fatalf("expected ErrInvalidSunStripCode, got %v", err)
	}
}

func newTestDecoder(t *testing.T) *Decoder {
	t.Helper()

	decoder, err := NewDecoder([]string{"BL", "BZ", "GN", "GY", "YD"})
	if err != nil {
		t.Fatalf("NewDecoder(): %v", err)
	}

	return decoder
}

func pointer(value string) *string {
	return &value
}
