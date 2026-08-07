package models

import (
	"time"

	wmodels "github.com/dronm/webapp/models"
)

const (
	productParseResultRelation         = "public.product_parse_results"
	productParseResultListRelation     = "public.product_parse_results_list"
	productParseIssueRelation          = "public.product_parse_issues"
	productParseCurrentSummaryRelation = "public.product_parse_current_summary"
	productParseCurrentIssueRelation   = "public.product_parse_current_issues"
)

type ProductParseStatus string

const (
	ProductParseStatusSuccess ProductParseStatus = "success"
	ProductParseStatusWarning ProductParseStatus = "warning"
	ProductParseStatusError   ProductParseStatus = "error"
	ProductParseStatusSkipped ProductParseStatus = "skipped"
)

func ProductParseStatusValues() []string {
	return []string{
		string(ProductParseStatusSuccess),
		string(ProductParseStatusWarning),
		string(ProductParseStatusError),
		string(ProductParseStatusSkipped),
	}
}

func (v ProductParseStatus) IsValid() bool {
	switch v {
	case ProductParseStatusSuccess,
		ProductParseStatusWarning,
		ProductParseStatusError,
		ProductParseStatusSkipped:
		return true
	default:
		return false
	}
}

func (v ProductParseStatus) String() string {
	return string(v)
}

type ProductParseIssueSeverity string

const (
	ProductParseIssueSeverityWarning ProductParseIssueSeverity = "warning"
	ProductParseIssueSeverityError   ProductParseIssueSeverity = "error"
)

func ProductParseIssueSeverityValues() []string {
	return []string{
		string(ProductParseIssueSeverityWarning),
		string(ProductParseIssueSeverityError),
	}
}

func (v ProductParseIssueSeverity) IsValid() bool {
	switch v {
	case ProductParseIssueSeverityWarning,
		ProductParseIssueSeverityError:
		return true
	default:
		return false
	}
}

func (v ProductParseIssueSeverity) String() string {
	return string(v)
}

type ProductParseIssueState string

const (
	ProductParseIssueStateOpen     ProductParseIssueState = "open"
	ProductParseIssueStateResolved ProductParseIssueState = "resolved"
	ProductParseIssueStateIgnored  ProductParseIssueState = "ignored"
)

func ProductParseIssueStateValues() []string {
	return []string{
		string(ProductParseIssueStateOpen),
		string(ProductParseIssueStateResolved),
		string(ProductParseIssueStateIgnored),
	}
}

func (v ProductParseIssueState) IsValid() bool {
	switch v {
	case ProductParseIssueStateOpen,
		ProductParseIssueStateResolved,
		ProductParseIssueStateIgnored:
		return true
	default:
		return false
	}
}

func (v ProductParseIssueState) String() string {
	return string(v)
}

// ProductParseResult stores one immutable product parsing attempt.
type ProductParseResult struct {
	ID                int                `json:"id" primaryKey:"true" srvCalc:"true"`
	ProductSource     ProductSource      `json:"product_source"`
	ProductSourceCode string             `json:"product_source_code"`
	ProductID         *int               `json:"product_id"`
	Status            ProductParseStatus `json:"status"`
	IsCurrent         bool               `json:"is_current"`
	ParserVersion     *string            `json:"parser_version"`
	SourceSnapshot    map[string]any     `json:"source_snapshot"`
	CandidateSnapshot map[string]any     `json:"candidate_snapshot"`
	CreatedAt         time.Time          `json:"created_at" srvCalc:"true"`
}

func (m ProductParseResult) Relation() string {
	return productParseResultRelation
}

func (m ProductParseResult) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

type ProductParseResultKey struct {
	ID int `json:"id" primaryKey:"true" required:"true"`
}

func (m ProductParseResultKey) Relation() string {
	return productParseResultRelation
}

// ProductParseResultList is a lightweight parse-history row without snapshots.
type ProductParseResultList struct {
	ID                int                `json:"id" primaryKey:"true"`
	ProductSource     ProductSource      `json:"product_source"`
	ProductSourceCode string             `json:"product_source_code"`
	ProductID         *int               `json:"product_id"`
	Status            ProductParseStatus `json:"status"`
	IsCurrent         bool               `json:"is_current"`
	ParserVersion     *string            `json:"parser_version"`
	CreatedAt         time.Time          `json:"created_at"`
	IssueCount        int                `json:"issue_count"`
	ErrorCount        int                `json:"error_count"`
	WarningCount      int                `json:"warning_count"`
	HasBlockingIssues bool               `json:"has_blocking_issues"`
}

func (m ProductParseResultList) Relation() string {
	return productParseResultListRelation
}

func (m ProductParseResultList) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

// ProductParseIssue stores one structured issue detected during a parsing attempt.
type ProductParseIssue struct {
	ID                   int64                     `json:"id" primaryKey:"true" srvCalc:"true"`
	ProductParseResultID int                       `json:"product_parse_result_id"`
	IssueKey             string                    `json:"issue_key"`
	Code                 string                    `json:"code"`
	Severity             ProductParseIssueSeverity `json:"severity"`
	Blocking             bool                      `json:"blocking"`
	FieldCode            *string                   `json:"field_code"`
	RelatedFieldCodes    []string                  `json:"related_field_codes"`
	Message              string                    `json:"message"`
	Details              map[string]any            `json:"details"`
	State                ProductParseIssueState    `json:"state"`
	ResolvedAt           *time.Time                `json:"resolved_at"`
	ResolutionNote       *string                   `json:"resolution_note"`
	CreatedAt            time.Time                 `json:"created_at" srvCalc:"true"`
}

func (m ProductParseIssue) Relation() string {
	return productParseIssueRelation
}

func (m ProductParseIssue) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

type ProductParseIssueKey struct {
	ID int64 `json:"id" primaryKey:"true" required:"true"`
}

func (m ProductParseIssueKey) Relation() string {
	return productParseIssueRelation
}

// ProductParseIssueUpdate contains the only fields that may be changed manually.
type ProductParseIssueUpdate struct {
	State          ProductParseIssueState `json:"state" required:"true" enum:"product_parse_issue_state"`
	ResolutionNote *string                `json:"resolution_note" maxLen:"2000"`
}

// ProductParseCurrentSummary contains current issue counters for a source product.
type ProductParseCurrentSummary struct {
	ProductParseResultID int                `json:"product_parse_result_id" primaryKey:"true"`
	ProductSource        ProductSource      `json:"product_source"`
	ProductSourceCode    string             `json:"product_source_code"`
	ProductID            *int               `json:"product_id"`
	Status               ProductParseStatus `json:"status"`
	ParserVersion        *string            `json:"parser_version"`
	ParsedAt             time.Time          `json:"parsed_at"`
	IssueCount           int                `json:"issue_count"`
	ErrorCount           int                `json:"error_count"`
	WarningCount         int                `json:"warning_count"`
	HasBlockingIssues    bool               `json:"has_blocking_issues"`
}

func (m ProductParseCurrentSummary) Relation() string {
	return productParseCurrentSummaryRelation
}

func (m ProductParseCurrentSummary) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

type ProductParseCurrentSummaryKey struct {
	ProductParseResultID int `json:"product_parse_result_id" primaryKey:"true" required:"true"`
}

func (m ProductParseCurrentSummaryKey) Relation() string {
	return productParseCurrentSummaryRelation
}

// ProductParseCurrentIssue is an open issue from the current parsing attempt.
type ProductParseCurrentIssue struct {
	ProductParseResultID int                       `json:"product_parse_result_id"`
	ProductSource        ProductSource             `json:"product_source"`
	ProductSourceCode    string                    `json:"product_source_code"`
	ProductID            *int                      `json:"product_id"`
	Status               ProductParseStatus        `json:"status"`
	ParserVersion        *string                   `json:"parser_version"`
	ParsedAt             time.Time                 `json:"parsed_at"`
	IssueID              int64                     `json:"issue_id" primaryKey:"true"`
	IssueKey             string                    `json:"issue_key"`
	Code                 string                    `json:"code"`
	Severity             ProductParseIssueSeverity `json:"severity"`
	Blocking             bool                      `json:"blocking"`
	FieldCode            *string                   `json:"field_code"`
	RelatedFieldCodes    []string                  `json:"related_field_codes"`
	Message              string                    `json:"message"`
	Details              map[string]any            `json:"details"`
	State                ProductParseIssueState    `json:"state"`
	ResolvedAt           *time.Time                `json:"resolved_at"`
	ResolutionNote       *string                   `json:"resolution_note"`
	IssueCreatedAt       time.Time                 `json:"issue_created_at"`
}

func (m ProductParseCurrentIssue) Relation() string {
	return productParseCurrentIssueRelation
}

func (m ProductParseCurrentIssue) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

type ProductParseCurrentIssueKey struct {
	IssueID int64 `json:"issue_id" primaryKey:"true" required:"true"`
}

func (m ProductParseCurrentIssueKey) Relation() string {
	return productParseCurrentIssueRelation
}
