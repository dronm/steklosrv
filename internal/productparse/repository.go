package productparse

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/dronm/ds/v4"
)

// StoreTx stores one parsing attempt using the transaction represented by conn.
// The caller is responsible for beginning, committing, and rolling back the
// transaction.
func StoreTx(ctx context.Context, conn ds.Conn, input StoreInput) (int, error) {
	if err := input.Validate(); err != nil {
		return 0, err
	}

	sourceSnapshot, err := marshalSnapshot(input.SourceSnapshot)
	if err != nil {
		return 0, fmt.Errorf("сериализовать исходные данные: %w", err)
	}
	candidateSnapshot, err := marshalSnapshot(input.CandidateSnapshot)
	if err != nil {
		return 0, fmt.Errorf("сериализовать результат разбора: %w", err)
	}

	if _, err := conn.Exec(
		ctx,
		`
			UPDATE public.product_parse_results
			SET is_current = false
			WHERE product_source = $1
				AND product_source_code = $2
				AND is_current
		`,
		input.ProductSource,
		input.ProductSourceCode,
	); err != nil {
		return 0, fmt.Errorf("сбросить текущий результат разбора: %w", err)
	}

	var resultID int
	if err := conn.QueryRow(
		ctx,
		`
			INSERT INTO public.product_parse_results (
				product_source,
				product_source_code,
				product_id,
				status,
				is_current,
				parser_version,
				source_snapshot,
				candidate_snapshot
			)
			VALUES ($1, $2, $3, $4, true, $5, $6, $7)
			RETURNING id
		`,
		input.ProductSource,
		input.ProductSourceCode,
		input.ProductID,
		input.EffectiveStatus(),
		input.ParserVersion,
		sourceSnapshot,
		candidateSnapshot,
	).Scan(&resultID); err != nil {
		return 0, fmt.Errorf("добавить результат разбора: %w", err)
	}

	for _, issue := range input.Issues {
		field := nullableString(issue.Field)
		relatedFields := issue.RelatedFields
		if relatedFields == nil {
			relatedFields = []string{}
		}
		details := issue.Details
		if details == nil {
			details = map[string]any{}
		}

		if _, err := conn.Exec(
			ctx,
			`
				INSERT INTO public.product_parse_issues (
					product_parse_result_id,
					issue_key,
					code,
					severity,
					blocking,
					field_code,
					related_field_codes,
					message,
					details
				)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			`,
			resultID,
			issue.Key,
			issue.Code,
			issue.Severity,
			issue.Blocking,
			field,
			relatedFields,
			issue.Message,
			details,
		); err != nil {
			return 0, fmt.Errorf("добавить ошибку разбора %q: %w", issue.Key, err)
		}
	}

	return resultID, nil
}

func marshalSnapshot(value any) (any, error) {
	if value == nil {
		return nil, nil
	}

	data, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}

	return json.RawMessage(data), nil
}

func nullableString(value string) *string {
	if value == "" {
		return nil
	}

	return &value
}
