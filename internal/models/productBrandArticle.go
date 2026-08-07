package models

import wmodels "github.com/dronm/webapp/models"

const productBrandArticleRelation = "public.product_brand_articles"

type ProductBrandArticleSource string

const (
	ProductBrandArticleSourceParsed ProductBrandArticleSource = "parsed"
	ProductBrandArticleSourceManual ProductBrandArticleSource = "manual"
)

func ProductBrandArticleSourceValues() []string {
	return []string{
		string(ProductBrandArticleSourceParsed),
		string(ProductBrandArticleSourceManual),
	}
}

func (v ProductBrandArticleSource) IsValid() bool {
	switch v {
	case ProductBrandArticleSourceParsed, ProductBrandArticleSourceManual:
		return true
	default:
		return false
	}
}

type ProductBrandArticle struct {
	ID             int                       `json:"id" primaryKey:"true" srvCalc:"true"`
	ProductID      int                       `json:"product_id" required:"true"`
	ProductBrandID int                       `json:"product_brand_id" required:"true"`
	ArticleNum     *string                   `json:"article_num"`
	Source         ProductBrandArticleSource `json:"source" srvCalc:"true"`
	IsPlaceholder  bool                      `json:"is_placeholder" srvCalc:"true"`
}

func (m ProductBrandArticle) Relation() string {
	return productBrandArticleRelation
}

func (m ProductBrandArticle) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

type ProductBrandArticleKey struct {
	ID int `json:"id" primaryKey:"true" required:"true"`
}

func (m ProductBrandArticleKey) Relation() string {
	return productBrandArticleRelation
}
