package services

import (
	"context"
	"fmt"
	"hash/fnv"
	"log/slog"
	"time"

	"github.com/dronm/ds/v4"
	"github.com/dronm/ds/v4/pgds"
	"github.com/dronm/steklomarket/internal/config"
	"github.com/dronm/steklomarket/internal/parser"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	parserAgcID         = "AGC"
	parserUnlockTimeout = 10 * time.Second
	// AgcProcessEvent = "ProductAgc.Process"
)

// ParserAGC is a parser implementation for AGC Automotive. Called from services.StartParser.
func ParserAGC(ctx context.Context, db ds.Provider, cfg config.AGC, interval time.Duration, fixedTimeHour, fixedTimeMin int) {
	p := parser.NewAGCParser(cfg.URL, cfg.ReqTimeoutSec, "")

	slog.Info(
		"services.ParserAGC started",
		"fixedTimeHour", fixedTimeHour,
		"fixedTimeMin", fixedTimeMin,
		"interval", interval,
	)

	for {
		waitDuration := parserAGCWaitDuration(interval, fixedTimeHour, fixedTimeMin, time.Now())
		slog.Debug("services.ParserAGC wait", "duration", waitDuration)

		timer := time.NewTimer(waitDuration)
		select {
		case <-ctx.Done():
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			slog.Warn("services.ParserAGC exiting on request")
			return
		case <-timer.C:
		}

		executed, err := runAGCParserIteration(ctx, db, cfg, p)
		if err != nil {
			slog.Error("services.ParserAGC iteration failed", "error", err)
			continue
		}
		if !executed {
			slog.Warn("services.ParserAGC iteration skipped because another application instance is running it")
			continue
		}

		slog.Info("services.ParserAGC finished successfully")
	}
}

func parserAGCWaitDuration(interval time.Duration, fixedTimeHour int, fixedTimeMin int, now time.Time) time.Duration {
	if interval != 0 {
		return interval
	}

	next := time.Date(
		now.Year(),
		now.Month(),
		now.Day(),
		fixedTimeHour,
		fixedTimeMin,
		0,
		0,
		now.Location(),
	)
	if !next.After(now) {
		next = next.AddDate(0, 0, 1)
	}

	return next.Sub(now)
}

func runAGCParserIteration(
	ctx context.Context,
	db ds.Provider,
	cfg config.AGC,
	p *parser.AGCParser,
) (bool, error) {
	prov, ok := db.(*pgds.Provider)
	if !ok {
		return false, fmt.Errorf("database provider must be *pgds.Provider")
	}

	pool, err := prov.PrimaryPool()
	if err != nil {
		return false, fmt.Errorf("get primary database pool: %w", err)
	}

	releaseLock, acquired, err := acquireParserRunLock(ctx, pool, parserAgcID)
	if err != nil {
		return false, fmt.Errorf("acquire AGC parser run lock: %w", err)
	}
	if !acquired {
		return false, nil
	}
	defer releaseLock()

	if err := p.Auth(ctx, cfg.Login, cfg.Password); err != nil {
		return true, fmt.Errorf("authenticate AGC parser: %w", err)
	}

	scraper := parser.NewAGCScraper(
		p,
		cfg.WorkerCount,
		cfg.DBWorkerCount,
		cfg.DiscontinuedWorkerCount,
		cfg.ImageDir,
	)
	if cfg.CertificateDir != "" {
		scraper.CertificateDir = cfg.CertificateDir
	}
	scraper.BatchSize = cfg.DBBatchSize
	scraper.BatchTimeoutSec = cfg.DBBatchTimeoutSec

	if err := scraper.Scrape(ctx, pool); err != nil {
		return true, fmt.Errorf("scrape AGC catalog: %w", err)
	}

	return true, nil
}

func acquireParserRunLock(
	ctx context.Context,
	pool *pgxpool.Pool,
	parserID string,
) (release func(), acquired bool, err error) {
	conn, err := pool.Acquire(ctx)
	if err != nil {
		return nil, false, fmt.Errorf("acquire dedicated connection: %w", err)
	}

	lockKey := parserRunLockKey(parserID)
	if err := conn.QueryRow(
		ctx,
		`SELECT pg_try_advisory_lock($1)`,
		lockKey,
	).Scan(&acquired); err != nil {
		conn.Release()
		return nil, false, fmt.Errorf("try advisory lock: %w", err)
	}
	if !acquired {
		conn.Release()
		return nil, false, nil
	}

	release = func() {
		unlockCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), parserUnlockTimeout)
		defer cancel()

		var unlocked bool
		unlockErr := conn.QueryRow(
			unlockCtx,
			`SELECT pg_advisory_unlock($1)`,
			lockKey,
		).Scan(&unlocked)
		if unlockErr != nil {
			slog.Error(
				"services.ParserAGC failed to release advisory lock; closing connection",
				"parserID", parserID,
				"error", unlockErr,
			)
			_ = conn.Conn().Close(unlockCtx)
		} else if !unlocked {
			slog.Warn(
				"services.ParserAGC advisory lock was not owned during release; closing connection",
				"parserID", parserID,
			)
			_ = conn.Conn().Close(unlockCtx)
		}

		conn.Release()
	}

	return release, true, nil
}

func parserRunLockKey(parserID string) int64 {
	hasher := fnv.New64a()
	_, _ = hasher.Write([]byte("steklo.product-parser:" + parserID))
	return int64(hasher.Sum64())
}
