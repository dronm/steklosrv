package parser

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/jackc/pgx/v5/pgxpool"
)

const agcDiscontinuedStatus = "Выходит из ассортимента"

type discontinuedProduct struct {
	agcCode string
	href    string
}

// CheckDiscontinuedProducts verifies active AGC products marked as leaving the
// assortment. Only a confirmed HTTP 404 deactivates a product. Other HTTP and
// transport errors are recorded and leave the product unchanged.
func (s *AGCScraper) CheckDiscontinuedProducts(ctx context.Context, pool *pgxpool.Pool) error {
	if s.Parser == nil {
		return fmt.Errorf("CheckDiscontinuedProducts: parser must be set")
	}
	if pool == nil {
		return fmt.Errorf("CheckDiscontinuedProducts: database pool must be set")
	}
	if s.DiscontinuedWorkerCount <= 0 {
		return fmt.Errorf("CheckDiscontinuedProducts: worker count must be greater than zero")
	}

	rows, err := pool.Query(ctx,
		`SELECT agc_code, coalesce(attrs->>'href', '')
		FROM products_agc
		WHERE active = TRUE
			AND attrs->>'status' = $1
		ORDER BY agc_code`,
		agcDiscontinuedStatus,
	)
	if err != nil {
		return fmt.Errorf("CheckDiscontinuedProducts query candidates: %w", err)
	}
	defer rows.Close()

	products := make([]discontinuedProduct, 0)
	for rows.Next() {
		var product discontinuedProduct
		if err := rows.Scan(&product.agcCode, &product.href); err != nil {
			return fmt.Errorf("CheckDiscontinuedProducts scan candidate: %w", err)
		}
		products = append(products, product)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("CheckDiscontinuedProducts read candidates: %w", err)
	}
	if len(products) == 0 {
		slog.Info("AGCScraper.CheckDiscontinuedProducts: no active discontinued products")
		return nil
	}

	workerCount := min(s.DiscontinuedWorkerCount, len(products))
	jobs := make(chan discontinuedProduct, workerCount)
	errorsCh := make(chan error, workerCount)

	var workers sync.WaitGroup
	var checkedCount atomic.Int64
	var deactivatedCount atomic.Int64

	for workerIndex := 0; workerIndex < workerCount; workerIndex++ {
		workers.Add(1)
		go func(workerID int) {
			defer workers.Done()

			for product := range jobs {
				if ctx.Err() != nil {
					return
				}

				href := strings.TrimSpace(product.href)
				if href == "" {
					sendDiscontinuedCheckError(ctx, errorsCh, fmt.Errorf(
						"check discontinued AGC product %q: attrs.href is empty",
						product.agcCode,
					))
					continue
				}

				var statusCode int
				err := retryScrapeOperation(ctx, fmt.Sprintf("check discontinued AGC product %q", product.agcCode), func() error {
					var requestErr error
					statusCode, requestErr = s.Parser.RetrievePageStatus(ctx, href)
					if requestErr != nil {
						return requestErr
					}

					switch {
					case statusCode == http.StatusNotFound:
						return nil
					case statusCode >= http.StatusOK && statusCode < http.StatusBadRequest:
						return nil
					default:
						return fmt.Errorf("unexpected HTTP status %d for %s", statusCode, href)
					}
				})
				if err != nil {
					sendDiscontinuedCheckError(ctx, errorsCh, err)
					continue
				}

				checkedCount.Add(1)
				if statusCode != http.StatusNotFound {
					continue
				}

				commandTag, err := pool.Exec(ctx,
					`UPDATE products_agc
					SET active = FALSE,
						updated_at = now()
					WHERE agc_code = $1
						AND active = TRUE`,
					product.agcCode,
				)
				if err != nil {
					sendDiscontinuedCheckError(ctx, errorsCh, fmt.Errorf(
						"deactivate discontinued AGC product %q: %w",
						product.agcCode,
						err,
					))
					continue
				}
				if commandTag.RowsAffected() == 0 {
					continue
				}

				deactivatedCount.Add(1)
				s.Parser.Stat.updatedItems.Add(1)
				slog.Info(
					"AGCScraper.CheckDiscontinuedProducts: product deactivated",
					"workerID", workerID,
					"agcCode", product.agcCode,
					"href", href,
				)
			}
		}(workerIndex + 1)
	}

	go func() {
		defer close(jobs)
		for _, product := range products {
			select {
			case jobs <- product:
			case <-ctx.Done():
				return
			}
		}
	}()

	go func() {
		workers.Wait()
		close(errorsCh)
	}()

	errorCount := 0
	var firstErr error
	for workerErr := range errorsCh {
		errorCount++
		if firstErr == nil {
			firstErr = workerErr
		}
		s.Parser.Stat.AddError(workerErr)
		slog.Error("AGCScraper.CheckDiscontinuedProducts", "error", workerErr)
	}

	slog.Info(
		"AGCScraper.CheckDiscontinuedProducts: finished",
		"candidates", len(products),
		"checked", checkedCount.Load(),
		"deactivated", deactivatedCount.Load(),
		"errors", errorCount,
		"workers", workerCount,
	)

	if ctx.Err() != nil {
		return ctx.Err()
	}
	if errorCount > 0 {
		return fmt.Errorf(
			"CheckDiscontinuedProducts completed with %d errors; first error: %w",
			errorCount,
			firstErr,
		)
	}

	return nil
}

func sendDiscontinuedCheckError(ctx context.Context, errorsCh chan<- error, err error) {
	select {
	case errorsCh <- err:
	case <-ctx.Done():
	}
}
