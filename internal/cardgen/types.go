package cardgen

// TemplateSnapshot is an immutable template revision used for rendering.
type TemplateSnapshot struct {
	Template SnapshotTemplate `json:"template"`
	Blocks   []SnapshotBlock  `json:"blocks"`
}

// SnapshotTemplate contains the template-level configuration captured in a
// revision.
type SnapshotTemplate struct {
	ID              int     `json:"id"`
	Code            string  `json:"code"`
	Name            string  `json:"name"`
	MarketplaceCode *string `json:"marketplace_code"`
	ProductKindID   *int    `json:"product_kind_id"`
	Revision        int64   `json:"revision"`
	IsActive        bool    `json:"is_active"`
}

// SnapshotBlock describes one ordered title or description block in a
// template revision.
type SnapshotBlock struct {
	ID              int            `json:"id"`
	Code            string         `json:"code"`
	OutputField     string         `json:"output_field"`
	SortOrder       int            `json:"sort_order"`
	SeparatorBefore string         `json:"separator_before"`
	IsActive        bool           `json:"is_active"`
	Lines           []SnapshotLine `json:"lines"`
}

// SnapshotLine describes one conditional static or dynamically rendered line
// inside a block.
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

// Input contains all normalized product, vehicle, feature, parameter, and
// article data available to renderers.
type Input struct {
	ProductOfferID              int
	ProductID                   int
	ProductKindID               int
	SellerArticleNum            string
	ProductArticleNum           string
	Eurocode                    string
	EurocodeGlassTypeCode       string
	Brand                       Brand
	ProductClassCodes           []string
	Features                    map[string]bool
	Properties                  map[string]bool
	Parameters                  map[string]Parameter
	GlassManufacturingCode      string
	GlassManufacturingName      string
	GlassMountCode              string
	GlassMountName              string
	Width                       *float64
	Height                      *float64
	Weight                      *float64
	SteeringPositionCode        string
	GlassColorCode              string
	GlassColorName              string
	SunStripColorName           string
	SunStripMarketplaceName     string
	GlassChangeName             string
	VehicleApplicability        []string
	VehicleApplicabilityDetails []string
	VehicleBrandNames           []string
	SourceTechData              string
	ApplicabilityAnnotations    []ApplicabilityAnnotation
	OriginalNumbers             []OriginalNumber
	BrandArticles               []BrandArticle
	IsActive                    bool
}

// Brand contains product-brand data used in generated marketplace text.
type Brand struct {
	Code              string
	Name              string
	DisplayName       string
	CountryName       string
	ProductionCompany string
	BrandGroupID      int
}

// Parameter contains the normalized values of one product feature parameter.
type Parameter struct {
	Codes        []string
	ShortNames   []string
	Names        []string
	Descriptions []string
	Integer      *int
	Boolean      *bool
	Text         *string
}

// ApplicabilityAnnotation contains one subgroup-specific fitment note from
// the vehicle-glass summary editor.
type ApplicabilityAnnotation struct {
	ColumnCode  string
	Condition   string
	Differences string
	Features    string
}

// OriginalNumber contains one vehicle manufacturer number and its marketplace
// formatting metadata.
type OriginalNumber struct {
	VehicleBrandName string
	ArticleNum       string
	Formatted        string
	IsPrimary        bool
	SortOrder        int
}

// BrandArticle contains one glass manufacturer code and article number.
type BrandArticle struct {
	BrandCode string
	Article   string
}

// Output is the completed marketplace title and description.
type Output struct {
	Title       string
	Description string
}

// RenderedBlock preserves the identity and ordering of a rendered template
// block so consumers can place its text in a structured card section. Text
// contains the same line breaks used by Render; SeparatorBefore applies only
// when joining this block after another block in the same output field.
type RenderedBlock struct {
	ID              int    `json:"id"`
	Code            string `json:"code"`
	OutputField     string `json:"output_field"`
	SortOrder       int    `json:"sort_order"`
	SeparatorBefore string `json:"separator_before"`
	Text            string `json:"text"`
}

// HasFeature reports whether a normalized product feature is enabled.
func (input Input) HasFeature(code string) bool {
	return input.Features[code]
}

// HasProperty reports whether a normalized glass property is enabled.
func (input Input) HasProperty(code string) bool {
	return input.Properties[code]
}

// HasProductClass reports whether the product belongs to the supplied class.
func (input Input) HasProductClass(code string) bool {
	for _, current := range input.ProductClassCodes {
		if current == code {
			return true
		}
	}

	return false
}

// Parameter returns a normalized parameter by code. A missing parameter
// produces the zero value.
func (input Input) Parameter(code string) Parameter {
	return input.Parameters[code]
}
