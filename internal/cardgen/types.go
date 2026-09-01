package cardgen

type TemplateSnapshot struct {
	Template SnapshotTemplate `json:"template"`
	Blocks   []SnapshotBlock  `json:"blocks"`
}

type SnapshotTemplate struct {
	ID              int     `json:"id"`
	Code            string  `json:"code"`
	Name            string  `json:"name"`
	MarketplaceCode *string `json:"marketplace_code"`
	ProductKindID   *int    `json:"product_kind_id"`
	Revision        int64   `json:"revision"`
	IsActive        bool    `json:"is_active"`
}

type SnapshotBlock struct {
	ID              int            `json:"id"`
	Code            string         `json:"code"`
	OutputField     string         `json:"output_field"`
	SortOrder       int            `json:"sort_order"`
	SeparatorBefore string         `json:"separator_before"`
	IsActive        bool           `json:"is_active"`
	Lines           []SnapshotLine `json:"lines"`
}

type SnapshotLine struct {
	ID             int            `json:"id"`
	Code           string         `json:"code"`
	SortOrder      int            `json:"sort_order"`
	TextTemplate   string         `json:"text_template"`
	RendererCode   *string        `json:"renderer_code"`
	Condition      map[string]any `json:"condition"`
	Params         map[string]any `json:"params"`
	SelectionGroup *string        `json:"selection_group"`
	Priority       int            `json:"priority"`
	IsActive       bool           `json:"is_active"`
}

type Input struct {
	ProductOfferID          int
	ProductID               int
	ProductKindID           int
	SellerArticleNum        string
	ProductArticleNum       string
	Eurocode                string
	EurocodeGlassTypeCode   string
	Brand                    Brand
	ProductClassCodes       []string
	Features                map[string]bool
	Properties              map[string]bool
	Parameters              map[string]Parameter
	GlassManufacturingCode  string
	GlassManufacturingName  string
	GlassMountCode          string
	GlassMountName          string
	Width                   *float64
	Height                  *float64
	Weight                  *float64
	SteeringPositionCode    string
	GlassColorCode          string
	GlassColorName          string
	SunStripColorName       string
	SunStripMarketplaceName string
	GlassChangeName         string
	VehicleApplicability    []string
	OriginalNumbers         []OriginalNumber
	BrandArticles           []BrandArticle
	IsActive                bool
}

type Brand struct {
	Code              string
	Name              string
	CountryName       string
	ProductionCompany string
	BrandGroupID      int
}

type Parameter struct {
	Codes        []string
	ShortNames   []string
	Names        []string
	Descriptions []string
	Integer      *int
	Boolean      *bool
	Text         *string
}

type OriginalNumber struct {
	VehicleBrandName string
	ArticleNum       string
	Formatted        string
	IsPrimary        bool
	SortOrder        int
}

type BrandArticle struct {
	BrandCode string
	Article   string
}

type Output struct {
	Title       string
	Description string
}

func (input Input) HasFeature(code string) bool {
	return input.Features[code]
}

func (input Input) HasProperty(code string) bool {
	return input.Properties[code]
}

func (input Input) HasProductClass(code string) bool {
	for _, current := range input.ProductClassCodes {
		if current == code {
			return true
		}
	}

	return false
}

func (input Input) Parameter(code string) Parameter {
	return input.Parameters[code]
}
