package cardgen

import (
	"strings"
	"testing"
)

func TestTextGenRulesIntroSteeringAliases(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		code string
		want string
	}{
		{code: "L", want: " (руль слева)"},
		{code: "LHD", want: " (руль слева)"},
		{code: "R", want: " (руль справа)"},
		{code: "RHD", want: " (руль справа)"},
		{code: " rhd ", want: " (руль справа)"},
		{code: "", want: ""},
		{code: "unknown", want: ""},
	} {
		t.Run(test.code, func(t *testing.T) {
			got, err := renderVehicleApplicability(Input{
				VehicleApplicability: []string{"Toyota Camry"},
				SteeringPositionCode: test.code,
			}, SnapshotLine{})
			if err != nil {
				t.Fatal(err)
			}
			if want := "для авто: Toyota Camry" + test.want + "."; got != want {
				t.Fatalf("got %q, want %q", got, want)
			}
		})
	}
}

func TestTextGenRulesHeatingRequiresHeatingFeature(t *testing.T) {
	t.Parallel()
	input := Input{Parameters: map[string]Parameter{
		"connector_type": {Codes: []string{"original"}},
	}}
	got, err := renderHeating(input, SnapshotLine{})
	if err != nil {
		t.Fatal(err)
	}
	if got != "" {
		t.Fatalf("a connector without heating must not generate a heating claim: %q", got)
	}
	input.Features = map[string]bool{"wiper_heat": true}
	got, err = renderHeating(input, SnapshotLine{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "обогрев зоны покоя щёток") ||
		!strings.HasSuffix(got, "с оригинальными коннекторами (фишками разъемов);") {
		t.Fatalf("heating and its connector description must remain present: %q", got)
	}
}

func TestTextGenRulesManufacturerArticleOrder(t *testing.T) {
	t.Parallel()
	got, err := renderManufacturerArticles(Input{
		Eurocode:          "8428AGABLHPZ95",
		ProductArticleNum: "current-pilkington",
		Brand:             Brand{Code: "Pilkington"},
		BrandArticles: []BrandArticle{
			{BrandCode: "Glavista", Article: "glavista"},
			{BrandCode: "Sekurit", Article: "sekurit"},
			{BrandCode: "Fuyao", Article: "fuyao"},
			{BrandCode: "AGC", Article: "agc"},
			{BrandCode: "FYG", Article: "fuyao"},
			{BrandCode: "Pilkington", Article: "current-pilkington"},
			{BrandCode: "other", Article: "other"},
		},
	}, SnapshotLine{})
	if err != nil {
		t.Fatal(err)
	}
	want := "Еврокод и артикулы производителей стекла: 8428AGABLHPZ95 / agc / fuyao / current-pilkington / sekurit / glavista / other"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	got, err = renderManufacturerArticles(Input{
		ProductArticleNum: "supplier-agc",
		Brand:             Brand{Code: "AGC"},
		BrandArticles:     []BrandArticle{{BrandCode: "AGC", Article: "related-agc"}},
	}, SnapshotLine{})
	if err != nil {
		t.Fatal(err)
	}
	if got != "Еврокод и артикулы производителей стекла: supplier-agc / related-agc" {
		t.Fatalf("supplier article must lead equal-priority articles: %q", got)
	}
}

func TestTextGenRulesPackageGlass(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		code string
		want string
	}{
		{code: "A", want: "Стекло ветровое (лобовое) - 1 шт.;"},
		{code: "B", want: "Стекло заднего вида (заднее) - 1 шт.;"},
		{code: "L", want: "Стекло боковое (левой стороны) - 1 шт.;"},
		{code: "R", want: "Стекло боковое (правой стороны) - 1 шт.;"},
		{code: "C", want: "Стекло ветровое (лобовое) - 1 шт.;"},
		{code: "F", want: "Стекло боковое - 1 шт.;"},
		{code: "G", want: "Стекло панорамное - 1 шт.;"},
		{code: "unknown", want: ""},
		{code: "", want: ""},
	} {
		t.Run(test.code, func(t *testing.T) {
			got, err := renderPackageGlass(Input{EurocodeGlassTypeCode: test.code}, SnapshotLine{})
			if err != nil {
				t.Fatal(err)
			}
			if got != test.want {
				t.Fatalf("got %q, want %q", got, test.want)
			}
		})
	}
}

func TestTextGenRulesApplicabilityQuality(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name    string
		classes []string
		brand   Brand
		want    string
	}{
		{
			name:    "OEM supplier",
			classes: []string{"OEM"},
			brand:   Brand{Code: "AGC", Name: "AGC Automotive"},
			want:    "стекло AGC Automotive является оригиналом, поставляется на сборочный конвейер завода изготовителя Toyota, а так же в автосалоны официальных дилеров данной марки, где цена учитывает, и высокое качество, и плату за сам бренд;",
		},
		{
			name:    "OEM brand",
			classes: []string{"OEM"},
			brand:   Brand{Code: " oem ", Name: "OEM"},
			want:    "стекло OEM в данной комплектации идёт на сборочный конвейер в оригинале, отсутствует лишь логотип Toyota, чаще всего поставляется в страховые компании для замены повреждённых оригинальных стёкол на равнозначные новые, когда важна и цена, и максимальное качество;",
		},
		{
			name:    "ARG",
			classes: []string{"ARG"},
			brand:   Brand{Code: "AGC", Name: "AGC Automotive"},
			want:    "стекло AGC Automotive полностью соответствует максимальному качеству и всем характеристикам оригинального стекла марки Toyota, т.к. изготовлено сертифицированным производителем оригинальных стёкол, поставляющим их, как на автомобильный конвейер, так и ведущим автосервисам по замене стёкол, является идеальным вариантом по соотношению цена/качество;",
		},
		{
			name:    "analogue",
			classes: []string{"IAM"},
			brand:   Brand{Code: "XYG", Name: "XYG"},
			want:    "стекло XYG является аналогом по качеству и характеристикам, предъявляемым к стеклам автомобилей марки Toyota, но чётко соответствует заявленной комплектации, подходит, как эконом вариант, для установки специалистами, умеющими работать с подобными стеклами;",
		},
		{
			name:    "OEM precedence",
			classes: []string{"ARG", "OEM"},
			brand:   Brand{Code: "AGC", Name: "AGC Automotive"},
			want:    "стекло AGC Automotive является оригиналом, поставляется на сборочный конвейер завода изготовителя Toyota, а так же в автосалоны официальных дилеров данной марки, где цена учитывает, и высокое качество, и плату за сам бренд;",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := renderApplicabilityQualityNote(Input{
				ProductClassCodes: test.classes,
				Brand:             test.brand,
				VehicleBrandNames: []string{" Toyota ", "toyota", ""},
			}, SnapshotLine{})
			if err != nil {
				t.Fatal(err)
			}
			if got != test.want {
				t.Fatalf("got %q, want %q", got, test.want)
			}
		})
	}
	for _, input := range []Input{
		{Brand: Brand{Name: "AGC"}},
		{VehicleBrandNames: []string{"Toyota"}},
		{Brand: Brand{Name: " "}, VehicleBrandNames: []string{" "}},
	} {
		got, err := renderApplicabilityQualityNote(input, SnapshotLine{})
		if err != nil {
			t.Fatal(err)
		}
		if got != "" {
			t.Fatalf("incomplete provenance must omit the quality note: %q", got)
		}
	}
}

func TestTextGenRulesTechnicalNotesAndRegistration(t *testing.T) {
	t.Parallel()
	engine := NewEngine()
	snapshot := TemplateSnapshot{
		Template: SnapshotTemplate{Code: "site-test", IsActive: true},
		Blocks: []SnapshotBlock{{
			Code:        "site_notes",
			OutputField: "description",
			IsActive:    true,
			Lines: []SnapshotLine{
				activeRendererLine(1, "quality", "applicability_quality_note", 100),
				activeRendererLine(2, "notes", "applicability_technical_notes", 200),
				activeRendererLine(3, "glass", "package_glass", 300),
			},
		}},
	}
	got, err := engine.Render(snapshot, Input{
		EurocodeGlassTypeCode: "A",
		SourceTechData:        " ассортимент для поставки в Казахстан\nиндивидуальная техническая особенность ",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := "Технические особенности: ассортимент для поставки в Казахстан\nиндивидуальная техническая особенность\nСтекло ветровое (лобовое) - 1 шт.;"
	if got.Description != want {
		t.Fatalf("got %q, want %q", got.Description, want)
	}
	empty, err := renderApplicabilityTechnicalNotes(Input{SourceTechData: " "}, SnapshotLine{})
	if err != nil {
		t.Fatal(err)
	}
	if empty != "" {
		t.Fatalf("empty source must omit technical notes: %q", empty)
	}
}
