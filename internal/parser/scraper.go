// Package parser
package parser

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"sync"
	"time"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	defBatchSize       = 100
	defBatchTimeoutSec = 2 // seconds
	scrapeMaxAttempts  = 3
	scrapeRetryDelay   = 2 * time.Second
	statFinishTimeout  = 30 * time.Second
)

type AGCScraper struct {
	Parser                  *AGCParser
	WorkerCount             int
	DBWorkerCount           int
	DiscontinuedWorkerCount int
	ImageDir                string
	CertificateDir          string
	BatchSize               int
	BatchTimeoutSec         int
}

type pageRange struct {
	start int
	end   int
}

func NewAGCScraper(
	parser *AGCParser,
	workerCount int,
	dbWorkerCount int,
	discontinuedWorkerCount int,
	imageDir string,
) *AGCScraper {
	return &AGCScraper{
		Parser:                  parser,
		WorkerCount:             workerCount,
		DBWorkerCount:           dbWorkerCount,
		DiscontinuedWorkerCount: discontinuedWorkerCount,
		ImageDir:                imageDir,
		CertificateDir:          filepath.Join(filepath.Dir(imageDir), "agc-certificates"),
		BatchSize:               defBatchSize,
		BatchTimeoutSec:         defBatchTimeoutSec,
	}
}

func (s *AGCScraper) validate() error {
	if s.Parser == nil {
		return fmt.Errorf("AGCScraper: parser must be set")
	}
	if s.WorkerCount <= 0 {
		return fmt.Errorf("AGCScraper: worker count must be greater than zero")
	}
	if s.DBWorkerCount <= 0 {
		return fmt.Errorf("AGCScraper: DB worker count must be greater than zero")
	}
	if s.DiscontinuedWorkerCount <= 0 {
		return fmt.Errorf("AGCScraper: discontinued worker count must be greater than zero")
	}
	if s.BatchSize <= 0 {
		return fmt.Errorf("AGCScraper: DB batch size must be greater than zero")
	}
	if s.BatchTimeoutSec <= 0 {
		return fmt.Errorf("AGCScraper: DB batch timeout must be greater than zero")
	}
	if s.Parser.SessID == "" {
		return fmt.Errorf("AGCScraper: must be logged")
	}
	if s.ImageDir == "" {
		return fmt.Errorf("AGCScraper: image dir must be set")
	}

	return nil
}

func (s *AGCScraper) Scrape(ctx context.Context, pool *pgxpool.Pool) (err error) {
	if err := s.validate(); err != nil {
		return err
	}
	if pool == nil {
		return fmt.Errorf("AGCScraper: database pool must be set")
	}

	if err = AGCStatStart(ctx, pool, &s.Parser.Stat); err != nil {
		slog.Error("AGCScraper.AGCStatStart()", "error", err)
		return err
	}

	defer func() {
		if err != nil {
			s.Parser.Stat.AddError(err)
		}
		slog.Debug("AGCScraper.Scrape() finishing", "stat", &s.Parser.Stat)

		finishCtx, cancelFinish := context.WithTimeout(context.WithoutCancel(ctx), statFinishTimeout)
		defer cancelFinish()
		if finishErr := AGCStatFinish(finishCtx, pool, &s.Parser.Stat); finishErr != nil {
			slog.Error("AGCScraper.AGCStatFinish()", "error", finishErr)
			if err == nil {
				err = finishErr
			}
		}
	}()

	slog.Info("AGCScraper.Scrape() started")

	var pageCount int
	if err := retryScrapeOperation(ctx, "determine AGC catalog page count", func() error {
		pageContent, retrieveErr := s.Parser.RetrievePage(ctx, "catalog/")
		if retrieveErr != nil {
			return fmt.Errorf("retrieve catalog: %w", retrieveErr)
		}
		if !s.Parser.IsLogged(pageContent) {
			return fmt.Errorf("AGCScraper.Scrape(): not logged")
		}

		parsedPageCount, parseErr := s.Parser.ParseCatalogPageCount(ctx, pageContent)
		if parseErr != nil {
			return fmt.Errorf("parse catalog page count: %w", parseErr)
		}
		if parsedPageCount <= 0 {
			return fmt.Errorf("invalid catalog page count: %d", parsedPageCount)
		}

		pageCount = parsedPageCount
		return nil
	}); err != nil {
		return err
	}
	slog.Info("AGCScraper.Scrape()", "pageCount", pageCount)

	pageRanges := splitPageRanges(pageCount, s.WorkerCount)
	pageWorkerCount := len(pageRanges)

	dbWorkerChan := make(chan models.ProductAgcAttrs, pageWorkerCount)
	errorChan := make(chan error, pageWorkerCount+s.DBWorkerCount)

	var pageWorkers sync.WaitGroup
	var dbWorkers sync.WaitGroup

	for workerIndex := 0; workerIndex < s.DBWorkerCount; workerIndex++ {
		dbWorkers.Add(1)
		go DBWorker(
			ctx,
			&dbWorkers,
			&s.Parser.Stat,
			pool,
			dbWorkerChan,
			errorChan,
			s.BatchSize,
			time.Duration(s.BatchTimeoutSec)*time.Second,
			workerIndex+1,
		)
	}

	for _, pages := range pageRanges {
		pageWorkers.Add(1)
		go s.worker(ctx, pages.start, pages.end, &pageWorkers, dbWorkerChan, errorChan)
	}

	go func() {
		pageWorkers.Wait()
		slog.Debug("AGCScraper.Scrape(): page workers done, closing DB worker channel")
		close(dbWorkerChan)

		dbWorkers.Wait()
		slog.Debug("AGCScraper.Scrape(): DB workers done, closing error channel")
		close(errorChan)
	}()

	ctxDone := ctx.Done()
	workerErrorCount := 0
	var firstWorkerErr error

	for {
		select {
		case workerErr, ok := <-errorChan:
			if !ok {
				if err != nil {
					return err
				}

				var processingErr error
				if workerErrorCount > 0 {
					processingErr = fmt.Errorf(
						"AGCScraper.Scrape(): completed with %d worker errors; first error: %w",
						workerErrorCount,
						firstWorkerErr,
					)
				}

				slog.Info("AGCScraper.Scrape(): all catalog processing done")
				discontinuedErr := s.CheckDiscontinuedProducts(ctx, pool)
				return errors.Join(processingErr, discontinuedErr)
			}

			workerErrorCount++
			if firstWorkerErr == nil {
				firstWorkerErr = workerErr
			}
			s.Parser.Stat.AddError(workerErr)
			slog.Error("AGCScraper.Scrape()", "error", workerErr)

		case <-ctxDone:
			err = ctx.Err()
			ctxDone = nil
		}
	}
}

func splitPageRanges(pageCount int, workerCount int) []pageRange {
	if pageCount <= 0 || workerCount <= 0 {
		return nil
	}

	actualWorkerCount := min(pageCount, workerCount)
	ranges := make([]pageRange, 0, actualWorkerCount)
	pagesPerWorker := pageCount / actualWorkerCount
	remainder := pageCount % actualWorkerCount
	start := 0

	for workerIndex := range actualWorkerCount {
		rangeSize := pagesPerWorker
		if workerIndex < remainder {
			rangeSize++
		}

		end := start + rangeSize
		ranges = append(ranges, pageRange{start: start, end: end})
		start = end
	}

	return ranges
}

// worker walks through the passed pages from start to end (not included).
// It retrieves items from a page, then every item is fetched individually and parsed.
// Images are also fetched for the item.
// Parsed items are passed to itemChan, any errors to errorChan.
// The function can be interrupted with the passed context.
func (s *AGCScraper) worker(
	ctx context.Context,
	start int,
	end int,
	wg *sync.WaitGroup,
	itemChan chan<- models.ProductAgcAttrs,
	errorChan chan<- error,
) {
	defer wg.Done()

	slog.Debug("AGCScraper.worker: new worker added", "from", start, "to", end)

	for pageIndex := start; pageIndex < end; pageIndex++ {
		if ctx.Err() != nil {
			slog.Warn("AGCScraper.worker: canceled")
			return
		}

		pageNumber := pageIndex + 1
		slog.Debug("AGCScraper.worker retrieving page", "pageNum", pageNumber)

		var items []models.ProductAgcAttrs
		err := retryScrapeOperation(ctx, fmt.Sprintf("process catalog page %d", pageNumber), func() error {
			pageContent, retrieveErr := s.Parser.RetrieveCatalogPage(ctx, pageNumber)
			if retrieveErr != nil {
				return fmt.Errorf("retrieve page: %w", retrieveErr)
			}

			parsedItems, parseErr := s.Parser.ParseCatalog(ctx, pageContent)
			if parseErr != nil {
				return fmt.Errorf("parse page: %w", parseErr)
			}
			items = parsedItems
			return nil
		})
		if err != nil {
			s.sendError(ctx, errorChan, err)
			continue
		}
		slog.Debug("AGCScraper.worker", "parsed items", len(items), "page", pageNumber)

		for itemIndex := range items {
			if ctx.Err() != nil {
				return
			}

			catalogItem := items[itemIndex]
			item := catalogItem
			err := retryScrapeOperation(ctx, fmt.Sprintf("process AGC product %q", catalogItem.AGCCode), func() error {
				item = catalogItem

				itemPage, retrieveErr := s.Parser.RetrievePage(ctx, item.Href)
				if retrieveErr != nil {
					return fmt.Errorf("retrieve product page %q: %w", item.Href, retrieveErr)
				}
				if parseErr := s.Parser.ParseItem(ctx, itemPage, &item); parseErr != nil {
					return fmt.Errorf("parse product page %q: %w", item.Href, parseErr)
				}

				itemInfo, retrieveErr := s.Parser.RetrieveProductInfo(ctx, &item)
				if retrieveErr != nil {
					return fmt.Errorf("retrieve product information: %w", retrieveErr)
				}
				if parseErr := s.Parser.ParseProductInfo(ctx, itemInfo, &item); parseErr != nil {
					return fmt.Errorf("parse product information: %w", parseErr)
				}

				return nil
			})
			if err != nil {
				s.sendError(ctx, errorChan, err)
				continue
			}

			if err := retryScrapeOperation(ctx, fmt.Sprintf("retrieve images for AGC product %q", item.AGCCode), func() error {
				return s.Parser.RetrieveItemImages(ctx, &item, s.ImageDir)
			}); err != nil {
				s.sendError(ctx, errorChan, err)
			}
			if err := retryScrapeOperation(ctx, fmt.Sprintf("retrieve certificate for AGC product %q", item.AGCCode), func() error {
				return s.Parser.RetrieveItemCertificate(ctx, &item, s.CertificateDir)
			}); err != nil {
				s.sendError(ctx, errorChan, err)
			}

			select {
			case itemChan <- item:
			case <-ctx.Done():
				return
			}
		}
	}
}

func retryScrapeOperation(ctx context.Context, operation string, fn func() error) error {
	var lastErr error

	for attempt := 1; attempt <= scrapeMaxAttempts; attempt++ {
		if err := fn(); err == nil {
			return nil
		} else {
			lastErr = err
		}

		if attempt == scrapeMaxAttempts {
			break
		}

		slog.Warn(
			"AGCScraper operation failed, retrying",
			"operation", operation,
			"attempt", attempt,
			"maxAttempts", scrapeMaxAttempts,
			"error", lastErr,
		)

		timer := time.NewTimer(scrapeRetryDelay)
		select {
		case <-ctx.Done():
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			return ctx.Err()
		case <-timer.C:
		}
	}

	return fmt.Errorf("%s failed after %d attempts: %w", operation, scrapeMaxAttempts, lastErr)
}

func (s *AGCScraper) sendError(ctx context.Context, errorChan chan<- error, err error) {
	select {
	case errorChan <- err:
	case <-ctx.Done():
	}
}
