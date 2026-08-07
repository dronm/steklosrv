// Package productparse stores product parsing attempts and structured issues.
package productparse

import (
	"fmt"
	"strings"

	"github.com/dronm/steklomarket/internal/models"
)

type Status string

const (
	StatusSuccess Status = "success"
	StatusWarning Status = "warning"
	StatusError   Status = "error"
	StatusSkipped Status = "skipped"
)

func (status Status) IsValid() bool {
	switch status {
	case StatusSuccess, StatusWarning, StatusError, StatusSkipped:
		return true
	default:
		return false
	}
}

type IssueSeverity string

const (
	IssueSeverityWarning IssueSeverity = "warning"
	IssueSeverityError   IssueSeverity = "error"
)

type IssueCode string

type Issue struct {
	Key           string
	Severity      IssueSeverity
	Code          IssueCode
	Blocking      bool
	Field         string
	RelatedFields []string
	Message       string
	Details       map[string]any
}

type StoreInput struct {
	ProductSource     models.ProductSource
	ProductSourceCode string
	ProductID         *int
	ParserVersion     *string
	SourceSnapshot    any
	CandidateSnapshot any
	Status            *Status
	Issues            []Issue
}

func (input StoreInput) EffectiveStatus() Status {
	if input.Status != nil {
		return *input.Status
	}

	return StatusFromIssues(input.Issues)
}

func StatusFromIssues(issues []Issue) Status {
	status := StatusSuccess

	for _, issue := range issues {
		if issue.Severity == IssueSeverityError {
			return StatusError
		}
		if issue.Severity == IssueSeverityWarning {
			status = StatusWarning
		}
	}

	return status
}

func HasBlockingIssues(issues []Issue) bool {
	for _, issue := range issues {
		if issue.Blocking {
			return true
		}
	}

	return false
}

func (input StoreInput) Validate() error {
	if strings.TrimSpace(string(input.ProductSource)) == "" {
		return fmt.Errorf("источник товара не задан")
	}
	if !input.ProductSource.IsValid() {
		return fmt.Errorf("неизвестный источник товара %q", input.ProductSource)
	}
	if strings.TrimSpace(input.ProductSourceCode) == "" {
		return fmt.Errorf("код товара в источнике не задан")
	}
	if input.Status != nil && !input.Status.IsValid() {
		return fmt.Errorf("некорректный статус результата разбора %q", *input.Status)
	}
	if input.Status != nil && *input.Status == StatusSkipped {
		if input.CandidateSnapshot != nil {
			return fmt.Errorf("пропущенный товар не должен содержать результат разбора")
		}
		if len(input.Issues) != 0 {
			return fmt.Errorf("пропущенный товар не должен содержать ошибки разбора")
		}
	}

	issueKeys := make(map[string]struct{}, len(input.Issues))
	for index, issue := range input.Issues {
		key := strings.TrimSpace(issue.Key)
		if key == "" {
			return fmt.Errorf("ошибка разбора %d: ключ не задан", index)
		}
		if _, exists := issueKeys[key]; exists {
			return fmt.Errorf("ошибка разбора %d: ключ %q повторяется", index, key)
		}
		issueKeys[key] = struct{}{}

		if strings.TrimSpace(string(issue.Code)) == "" {
			return fmt.Errorf("ошибка разбора %d: код не задан", index)
		}
		switch issue.Severity {
		case IssueSeverityWarning, IssueSeverityError:
		default:
			return fmt.Errorf("ошибка разбора %d: некорректная важность %q", index, issue.Severity)
		}
		if issue.Blocking && issue.Severity != IssueSeverityError {
			return fmt.Errorf("ошибка разбора %d: блокирующая ошибка должна иметь важность error", index)
		}
		if strings.TrimSpace(issue.Message) == "" {
			return fmt.Errorf("ошибка разбора %d: комментарий не задан", index)
		}
	}

	return nil
}
