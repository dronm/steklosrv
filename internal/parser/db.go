package parser

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func DBWorker(
	ctx context.Context,
	wg *sync.WaitGroup,
	stat *ParserStat,
	pool *pgxpool.Pool,
	itemChan <-chan models.ProductAgcAttrs,
	errorChan chan<- error,
	batchSize int,
	batchTimeout time.Duration,
	workerID int,
) {
	defer wg.Done()

	batch := make([]models.ProductAgcAttrs, 0, batchSize)
	timer := time.NewTimer(batchTimeout)
	defer timer.Stop()

	flush := func(items []models.ProductAgcAttrs) {
		batch := &pgx.Batch{}
		queuedCodes := make([]string, 0, len(items))

		slog.Debug("parser.DBWorker flushing", "workerID", workerID, "itemCount", len(items))
		for _, item := range items {
			itemBytes, err := json.Marshal(item)
			if err != nil {
				sendDBWorkerError(ctx, errorChan, fmt.Errorf("DBWorker: marshal AGC product %q: %w", item.AGCCode, err))
				continue
			}

			itemHashBytes := md5.Sum(itemBytes)
			itemHash := hex.EncodeToString(itemHashBytes[:])
			batch.Queue(
				`INSERT INTO products_agc AS target (agc_code, attrs, attrs_hash)
				VALUES ($1, $2, $3)
				ON CONFLICT (agc_code) DO UPDATE SET
					attrs = EXCLUDED.attrs,
					attrs_hash = EXCLUDED.attrs_hash,
					updated_at = now(),
					processed = FALSE
				WHERE target.attrs_hash IS DISTINCT FROM EXCLUDED.attrs_hash
				RETURNING (xmax = 0) AS inserted`,
				item.AGCCode,
				itemBytes,
				itemHash,
			)
			queuedCodes = append(queuedCodes, item.AGCCode)
		}

		if batch.Len() == 0 {
			return
		}

		results := pool.SendBatch(ctx, batch)
		defer func() {
			if err := results.Close(); err != nil {
				sendDBWorkerError(ctx, errorChan, fmt.Errorf("DBWorker: close batch results: %w", err))
			}
		}()

		for _, agcCode := range queuedCodes {
			var inserted bool
			err := results.QueryRow().Scan(&inserted)
			switch {
			case errors.Is(err, pgx.ErrNoRows):
				// The row already exists and its hash did not change.
			case err != nil:
				sendDBWorkerError(ctx, errorChan, fmt.Errorf("DBWorker: upsert AGC product %q: %w", agcCode, err))
			case inserted:
				stat.downloadedItems.Add(1)
			default:
				stat.updatedItems.Add(1)
			}
		}
	}

	for {
		select {
		case <-ctx.Done():
			slog.Warn("parser.DBWorker stopping", "workerID", workerID, "discardedItems", len(batch))
			return

		case item, ok := <-itemChan:
			if !ok {
				if ctx.Err() != nil {
					slog.Warn("parser.DBWorker item channel closed after cancellation", "workerID", workerID, "discardedItems", len(batch))
					return
				}

				slog.Debug("parser.DBWorker itemChan closed, flushing and exiting", "workerID", workerID)
				if len(batch) > 0 {
					flush(batch)
				}
				return
			}

			batch = append(batch, item)
			if len(batch) >= batchSize {
				flush(batch)
				batch = batch[:0]
				if !timer.Stop() {
					select {
					case <-timer.C:
					default:
					}
				}
				timer.Reset(batchTimeout)
			}

		case <-timer.C:
			if len(batch) > 0 {
				flush(batch)
				batch = batch[:0]
			}
			timer.Reset(batchTimeout)
		}
	}
}

func sendDBWorkerError(ctx context.Context, errorChan chan<- error, err error) {
	select {
	case errorChan <- err:
	case <-ctx.Done():
	}
}

func AGCStatStart(ctx context.Context, pool *pgxpool.Pool, stat *ParserStat) error {
	var id int
	if err := pool.QueryRow(ctx,
		`INSERT INTO product_parser_stats
		(parser_id, started_at)
		VALUES ('AGC', now())
		RETURNING id`,
	).Scan(&id); err != nil {
		return err
	}

	stat.Start(id)

	return nil
}

func AGCStatFinish(ctx context.Context, pool *pgxpool.Pool, stat *ParserStat) error {
	var errStr *string
	stat.mu.Lock()
	if stat.errors.Len() > 0 {
		s := stat.errors.String()
		errStr = &s
	}
	stat.mu.Unlock()
	if _, err := pool.Exec(ctx,
		`UPDATE product_parser_stats SET
			finished_at = now(),
			new_items = $2,
			updated_items = $3,
			downloaded_picts = $4,
			error = $5
		WHERE id = $1`,
		stat.id,
		stat.downloadedItems.Load(),
		stat.updatedItems.Load(),
		stat.downloadedPics.Load(),
		errStr,
	); err != nil {
		return err
	}

	return nil
}
