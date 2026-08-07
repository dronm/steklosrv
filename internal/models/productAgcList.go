package models

import (
	"time"

	wmodels "github.com/dronm/webapp/models"
)

const productsAgcListRelation = "public.products_agc_list"

type ProductAgcListParseIssue struct {
	ID        int64                     `json:"id"`
	IssueKey  string                    `json:"issue_key"`
	Code      string                    `json:"code"`
	Severity  ProductParseIssueSeverity `json:"severity"`
	Blocking  bool                      `json:"blocking"`
	FieldCode *string                   `json:"field_code"`
	Message   string                    `json:"message"`
}

type ProductAgcList struct {
	AgcCode                string                     `json:"agc_code" primaryKey:"true"`
	Name                   string                     `json:"name"`
	UpdatedAt              time.Time                  `json:"updated_at"`
	Images                 []ProductAgcItemImage      `json:"images"`
	IsNew                  bool                       `json:"is_new"`
	Processed              bool                       `json:"processed"`
	Active                 bool                       `json:"active"`
	Eurocode               *string                    `json:"eurocode"`
	CatalogueStatus        *string                    `json:"catalogue_status"`
	ProductParseResultID   *int                       `json:"product_parse_result_id"`
	ProductID              *int                       `json:"product_id"`
	ParseStatus            *ProductParseStatus        `json:"parse_status"`
	ParserVersion          *string                    `json:"parser_version"`
	ParsedAt               *time.Time                 `json:"parsed_at"`
	ParseIssueCount        int                        `json:"parse_issue_count"`
	ParseErrorCount        int                        `json:"parse_error_count"`
	ParseWarningCount      int                        `json:"parse_warning_count"`
	ParseHasBlockingIssues bool                       `json:"parse_has_blocking_issues"`
	ParseIssueSummary      *string                    `json:"parse_issue_summary"`
	ParseIssues            []ProductAgcListParseIssue `json:"parse_issues"`
	SearchColumn           string                     `json:"-" f:"search_column"` // is not included in select
}

func (m ProductAgcList) Relation() string {
	return productsAgcListRelation
}

func (m ProductAgcList) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}
