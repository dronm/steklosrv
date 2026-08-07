package services

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/dronm/ds/v4"
	"github.com/dronm/modelbind"
	"github.com/dronm/modelbind/types"
	"github.com/jackc/pgx/v5"

	"github.com/dronm/steklomarket/internal/apperrors"
	"github.com/dronm/steklomarket/internal/config"
	"github.com/dronm/steklomarket/internal/models"

	"github.com/dronm/session"
	"github.com/dronm/webapp"
	wmodels "github.com/dronm/webapp/models"
	"github.com/dronm/webapp/sqlutil"
)

const HandleParserEvent = "ProductParser.HandleParser"

type RunningParser struct {
	cancelFunc    context.CancelFunc
	done          chan struct{}
	interval      time.Duration
	fixedTimeHour int
	fixedTimeMin  int
}

var (
	RunningParsers  = make(map[string]*RunningParser)
	ParserMu        sync.Mutex
	ParserControlMu sync.Mutex
)

type ProductParserService struct {
	DB            ds.Provider
	Session       session.Session
	QueryID       string
	ParserConfigs map[string]any
}

func NewProductParserService(parserConfigs map[string]any) func(ctx webapp.ServiceContext) any {
	return func(ctx webapp.ServiceContext) any {
		return &ProductParserService{
			DB:            ctx.DB,
			Session:       ctx.Session,
			QueryID:       ctx.QueryID,
			ParserConfigs: parserConfigs,
		}
	}
}

func RegisterProductParserService(parserConfigs map[string]any) {
	webapp.MustRegisterService(
		"ProductParser",
		&ProductParserService{},
		NewProductParserService(parserConfigs),
		webapp.WithCRUDNotifications(),
	)
}

type ProductParserControlResponse struct {
	ID      string `json:"id"`
	Active  bool   `json:"active"`
	Running bool   `json:"running"`
}

func (s *ProductParserService) Start(ctx context.Context, id string) (ProductParserControlResponse, error) {
	if s.Session == nil {
		return ProductParserControlResponse{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return ProductParserControlResponse{}, err
	}
	if id == "" {
		return ProductParserControlResponse{}, webapp.BadRequest("productParser id is required", nil)
	}

	prodParser, err := s.fetchParser(ctx, id)
	if err != nil {
		return ProductParserControlResponse{}, err
	}

	parserCfg, ok := s.ParserConfigs[id]
	if !ok {
		return ProductParserControlResponse{}, webapp.BadRequest("productParser config is not found", map[string]any{
			"id": id,
		})
	}

	prodParser.Active = true
	if err := HandleParser(*prodParser, s.DB, parserCfg); err != nil {
		return ProductParserControlResponse{}, fmt.Errorf("start productParser %s: %w", id, err)
	}

	if err := s.setParserActive(ctx, id, true); err != nil {
		StopParser(id)
		return ProductParserControlResponse{}, fmt.Errorf("set productParser %s active: %w", id, err)
	}

	return ProductParserControlResponse{
		ID:      id,
		Active:  true,
		Running: IsParserRunning(id),
	}, nil
}

func (s *ProductParserService) Stop(ctx context.Context, id string) (ProductParserControlResponse, error) {
	if s.Session == nil {
		return ProductParserControlResponse{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return ProductParserControlResponse{}, err
	}
	if id == "" {
		return ProductParserControlResponse{}, webapp.BadRequest("productParser id is required", nil)
	}

	if _, err := s.fetchParser(ctx, id); err != nil {
		return ProductParserControlResponse{}, err
	}

	if err := s.setParserActive(ctx, id, false); err != nil {
		return ProductParserControlResponse{}, fmt.Errorf("set productParser %s inactive: %w", id, err)
	}

	StopParser(id)

	return ProductParserControlResponse{
		ID:      id,
		Active:  false,
		Running: IsParserRunning(id),
	}, nil
}

func (s *ProductParserService) Status(ctx context.Context, id string) (ProductParserControlResponse, error) {
	if s.Session == nil {
		return ProductParserControlResponse{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return ProductParserControlResponse{}, err
	}
	if id == "" {
		return ProductParserControlResponse{}, webapp.BadRequest("productParser id is required", nil)
	}

	prodParser, err := s.fetchParser(ctx, id)
	if err != nil {
		return ProductParserControlResponse{}, err
	}

	return ProductParserControlResponse{
		ID:      id,
		Active:  prodParser.Active,
		Running: IsParserRunning(id),
	}, nil
}

func (s *ProductParserService) Create(ctx context.Context, input modelbind.ModelInput[*models.ProductParser]) (map[string]any, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}

	result, err := webapp.InsertModelInput(ctx, s.DB, input, nil)
	if err != nil {
		return nil, fmt.Errorf("insert productParser: %w", err)
	}

	return result, nil
}

func (s *ProductParserService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.ProductParserKey, *models.ProductParser],
) (wmodels.RowsAffectedResponse, error) {
	if s.Session == nil {
		return wmodels.RowsAffectedResponse{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}

	if input.Keys == nil {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("productParser key is required", nil)
	}

	if input.Keys.ID == "" {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("productParser id is required", nil)
	}

	if input.Input.IsPresent("schedule") {
		if input.Input.Model == nil {
			return wmodels.RowsAffectedResponse{}, webapp.BadRequest("productParser input is required", nil)
		}

		if _, _, _, err := resolveParserSchedule(input.Input.Model.Schedule); err != nil {
			return wmodels.RowsAffectedResponse{}, webapp.BadRequest(
				"productParser schedule is invalid",
				map[string]any{
					"id":    input.Keys.ID,
					"error": err.Error(),
				},
			)
		}
	}

	rowsAffected, err := webapp.UpdateModelInput(
		ctx,
		s.DB,
		input.Keys,
		input.Input,
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("update productParser %s: %w", input.Keys.ID, err)
	}

	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("productParser not found", map[string]any{
			"id": input.Keys.ID,
		})
	}

	if err := s.reloadParser(ctx, input.Keys.ID); err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf(
			"reload productParser %s after update: %w",
			input.Keys.ID,
			err,
		)
	}

	return wmodels.RowsAffectedResponse{
		RowsAffected: rowsAffected,
	}, nil
}

func (s *ProductParserService) Delete(ctx context.Context, id string) (wmodels.RowsAffectedResponse, error) {
	if s.Session == nil {
		return wmodels.RowsAffectedResponse{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if id == "" {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("productParser id is required", nil)
	}

	rowsAffected, err := webapp.DeleteModel(
		ctx,
		s.DB,
		[]types.DBModel{models.ProductParserKey{ID: id}},
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete productParser %s: %w", id, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("productParser not found", map[string]any{"id": id})
	}

	StopParser(id)

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *ProductParserService) Detail(ctx context.Context, id string) (*models.ProductParser, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if id == "" {
		return nil, webapp.BadRequest("productParser id is required", nil)
	}

	result, err := webapp.FetchModel(ctx, s.DB, models.ProductParserKey{ID: id}, &models.ProductParser{})
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) || errors.Is(err, pgx.ErrNoRows) {
			return nil, webapp.NotFound("productParser not found", map[string]any{"id": id})
		}
		return nil, fmt.Errorf("fetch productParser %s: %w", id, err)
	}

	return result, nil
}

func (s *ProductParserService) List(ctx context.Context, params modelbind.CollectionParams) (wmodels.CollectionResponse[*models.ProductParser], error) {
	if s.Session == nil {
		return wmodels.CollectionResponse[*models.ProductParser]{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.CollectionResponse[*models.ProductParser]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(ctx, s.DB, &models.ProductParser{}, params)
	if err != nil {
		return wmodels.CollectionResponse[*models.ProductParser]{}, fmt.Errorf("fetch productParser collection: %w", err)
	}

	return wmodels.CollectionResponse[*models.ProductParser]{
		Rows: rows,
		Agg:  total,
	}, nil
}

func (s *ProductParserService) requireDB() error {
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}

func (s *ProductParserService) fetchParser(ctx context.Context, id string) (*models.ProductParser, error) {
	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, fmt.Errorf("GetPrimary() failed: %w", err)
	}
	defer s.DB.Release(poolConn, connID)

	prodParser := &models.ProductParser{}
	targets, err := sqlutil.BuildStructSelectTargets(
		prodParser,
		sqlutil.StructSelectOptions{IncludeEmbedded: true},
	)
	if err != nil {
		return nil, fmt.Errorf("build productParser select targets: %w", err)
	}

	err = poolConn.Conn().QueryRow(
		ctx,
		fmt.Sprintf(`SELECT %s FROM product_parsers WHERE id = $1`, targets.FieldIDs),
		id,
	).Scan(targets.ScanDest...)
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) || errors.Is(err, pgx.ErrNoRows) {
			return nil, webapp.NotFound("productParser not found", map[string]any{"id": id})
		}

		return nil, fmt.Errorf("fetch productParser %s from primary: %w", id, err)
	}

	return prodParser, nil
}

func (s *ProductParserService) reloadParser(ctx context.Context, id string) error {
	prodParser, err := s.fetchParser(ctx, id)
	if err != nil {
		return err
	}

	if !prodParser.Active {
		StopParser(id)
		return nil
	}

	parserCfg, ok := s.ParserConfigs[id]
	if !ok {
		return webapp.BadRequest("productParser config is not found", map[string]any{
			"id": id,
		})
	}

	if err := HandleParser(*prodParser, s.DB, parserCfg); err != nil {
		return fmt.Errorf("apply productParser schedule: %w", err)
	}

	return nil
}

func (s *ProductParserService) setParserActive(ctx context.Context, id string, active bool) error {
	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return fmt.Errorf("GetPrimary() failed: %w", err)
	}
	defer s.DB.Release(poolConn, connID)

	tag, err := poolConn.Conn().Exec(
		ctx,
		`UPDATE product_parsers SET active = $1, updated_at = now() WHERE id = $2`,
		active,
		id,
	)
	if err != nil {
		return fmt.Errorf("update product_parsers.active: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return webapp.NotFound("productParser not found", map[string]any{"id": id})
	}

	return nil
}

// InitParsers initializes all parsers, starts according to settings.
// cfg is a configuration map for all parsers, where key is a parser ID.
func InitParsers(ctx context.Context, db ds.Provider, cfg map[string]any) error {
	poolConn, connID, err := db.GetPrimary(ctx)
	if err != nil {
		return fmt.Errorf("GetPrimary() failed: %v", err)
	}
	defer db.Release(poolConn, connID)
	conn := poolConn.Conn()

	prodParser := models.ProductParser{}
	targets, err := sqlutil.BuildStructSelectTargets(
		&prodParser,
		sqlutil.StructSelectOptions{IncludeEmbedded: true},
	)
	if err != nil {
		return fmt.Errorf("sqlutil.BuildStructSelectTargets(): %v", err)
	}
	rows, err := conn.Query(context.Background(),
		fmt.Sprintf(`SELECT %s FROM product_parsers`, targets.FieldIDs),
	)
	if err != nil {
		return fmt.Errorf("conn.Query: %v", err)
	}
	defer rows.Close()

	for rows.Next() {
		if err := rows.Scan(targets.ScanDest...); err != nil {
			return fmt.Errorf("rows.Scan %v", err)
		}
		parserCfg, ok := cfg[prodParser.ID]
		if !ok {
			return fmt.Errorf("configuration for parser %s not found", prodParser.ID)
		}

		if err := HandleParser(prodParser, db, parserCfg); err != nil {
			return fmt.Errorf("HandleParser(): %v for: %s", err, prodParser.ID)
		}
	}

	if err := rows.Err(); err != nil {
		return fmt.Errorf("rows.Err() %v", err)
	}

	return nil
}

func HandleParser(prodParser models.ProductParser, db ds.Provider, cfg any) error {
	ParserControlMu.Lock()
	defer ParserControlMu.Unlock()

	// An inactive parser only needs its currently running loop stopped.
	if !prodParser.Active {
		stopParser(prodParser.ID)
		return nil
	}

	// Validate and resolve the new schedule before stopping the existing parser.
	// If the updated schedule is invalid, the currently running parser keeps its
	// previous valid timer instead of being stopped without a replacement.
	interval, fixedTimeHour, fixedTimeMin, err := resolveParserSchedule(prodParser.Schedule)
	if err != nil {
		return err
	}

	stopParser(prodParser.ID)
	startParser(prodParser.ID, db, cfg, interval, fixedTimeHour, fixedTimeMin)

	return nil
}

func resolveParserSchedule(schedule models.ProductParserSchedule) (time.Duration, int, int, error) {
	if schedule.StartIntervalSec > 0 {
		return time.Duration(schedule.StartIntervalSec) * time.Second, 0, 0, nil
	}

	if schedule.StartIntervalSec < 0 {
		return 0, 0, 0, fmt.Errorf("parser schedule interval must not be negative")
	}

	targetTime := strings.Split(schedule.StartFixTime, ":")
	if len(targetTime) < 2 {
		return 0, 0, 0, fmt.Errorf("parser schedule time is incorrect")
	}

	fixedTimeHour, err := strconv.Atoi(targetTime[0])
	if err != nil {
		return 0, 0, 0, fmt.Errorf("parser schedule hour is incorrect: %w", err)
	}
	if fixedTimeHour < 0 || fixedTimeHour > 23 {
		return 0, 0, 0, fmt.Errorf("parser schedule hour must be between 0 and 23")
	}

	fixedTimeMin, err := strconv.Atoi(targetTime[1])
	if err != nil {
		return 0, 0, 0, fmt.Errorf("parser schedule minute is incorrect: %w", err)
	}
	if fixedTimeMin < 0 || fixedTimeMin > 59 {
		return 0, 0, 0, fmt.Errorf("parser schedule minute must be between 0 and 59")
	}

	return 0, fixedTimeHour, fixedTimeMin, nil
}

func StartParser(parserID string, db ds.Provider, cfg any, interval time.Duration, fixedTimeHour, fixedTimeMin int) {
	ParserControlMu.Lock()
	defer ParserControlMu.Unlock()

	stopParser(parserID)
	startParser(parserID, db, cfg, interval, fixedTimeHour, fixedTimeMin)
}

func startParser(parserID string, db ds.Provider, cfg any, interval time.Duration, fixedTimeHour, fixedTimeMin int) {
	ctx, cancel := context.WithCancel(context.Background())

	doneCh := make(chan struct{})

	ParserMu.Lock()
	RunningParsers[parserID] = &RunningParser{
		cancelFunc:    cancel,
		done:          doneCh,
		interval:      interval,
		fixedTimeHour: fixedTimeHour,
		fixedTimeMin:  fixedTimeMin,
	}
	ParserMu.Unlock()

	//starting parsers in goroutins.
	go func() {
		defer func() {
			ParserMu.Lock()
			if rp, ok := RunningParsers[parserID]; ok && rp.done == doneCh {
				delete(RunningParsers, parserID)
			}
			ParserMu.Unlock()

			close(doneCh)
		}()

		if parserID == parserAgcID {
			cfgAGC, ok := cfg.(config.AGC)
			if !ok {
				slog.Error("config for AGC parser is not of type config.AGC")
				return
			}
			ParserAGC(ctx, db, cfgAGC, interval, fixedTimeHour, fixedTimeMin)
			return
		}

		slog.Error("unsupported parser", "ID", parserID)
	}()
	slog.Info("services.StartParser()", "ID", parserID)
}

func StopParser(parserID string) {
	ParserControlMu.Lock()
	defer ParserControlMu.Unlock()

	stopParser(parserID)
}

func stopParser(parserID string) {
	ParserMu.Lock()
	rp, ok := RunningParsers[parserID]
	if ok {
		rp.cancelFunc()
		delete(RunningParsers, parserID)
	}
	ParserMu.Unlock()

	if ok {
		<-rp.done
	}
	slog.Info("services.StopParser() stopped", "ID", parserID)
}

func IsParserRunning(parserID string) bool {
	ParserMu.Lock()
	defer ParserMu.Unlock()

	_, ok := RunningParsers[parserID]
	return ok
}

func StopAllParsers(ctx context.Context) {
	ParserControlMu.Lock()
	defer ParserControlMu.Unlock()

	ParserMu.Lock()
	parsers := RunningParsers
	RunningParsers = make(map[string]*RunningParser)
	ParserMu.Unlock()

	for _, rp := range parsers {
		rp.cancelFunc()
		select {
		case <-ctx.Done():
			return
		case <-rp.done:
		}
	}
}
