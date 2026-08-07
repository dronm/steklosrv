package services

import (
	"fmt"
	"testing"
	"time"

	"github.com/dronm/steklomarket/internal/config"
	"github.com/dronm/steklomarket/internal/models"
)

func TestResolveParserSchedule(t *testing.T) {
	tests := []struct {
		name         string
		schedule     models.ProductParserSchedule
		wantInterval time.Duration
		wantHour     int
		wantMinute   int
		wantError    bool
	}{
		{
			name: "interval",
			schedule: models.ProductParserSchedule{
				StartIntervalSec: 7200,
				StartFixTime:     "",
			},
			wantInterval: 2 * time.Hour,
		},
		{
			name: "fixed time with seconds",
			schedule: models.ProductParserSchedule{
				StartIntervalSec: 0,
				StartFixTime:     "08:35:00",
			},
			wantHour:   8,
			wantMinute: 35,
		},
		{
			name: "negative interval",
			schedule: models.ProductParserSchedule{
				StartIntervalSec: -1,
			},
			wantError: true,
		},
		{
			name: "invalid hour",
			schedule: models.ProductParserSchedule{
				StartFixTime: "24:00",
			},
			wantError: true,
		},
		{
			name: "invalid minute",
			schedule: models.ProductParserSchedule{
				StartFixTime: "08:60",
			},
			wantError: true,
		},
		{
			name: "empty fixed time",
			schedule: models.ProductParserSchedule{
				StartFixTime: "",
			},
			wantError: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			interval, hour, minute, err := resolveParserSchedule(test.schedule)
			if test.wantError {
				if err == nil {
					t.Fatal("expected schedule validation error")
				}
				return
			}

			if err != nil {
				t.Fatalf("resolveParserSchedule(): %v", err)
			}
			if interval != test.wantInterval {
				t.Fatalf("expected interval %s, got %s", test.wantInterval, interval)
			}
			if hour != test.wantHour {
				t.Fatalf("expected hour %d, got %d", test.wantHour, hour)
			}
			if minute != test.wantMinute {
				t.Fatalf("expected minute %d, got %d", test.wantMinute, minute)
			}
		})
	}
}

func TestHandleParserRestartsWhenScheduleChanges(t *testing.T) {
	StopParser(parserAgcID)
	defer StopParser(parserAgcID)

	firstFixedTime := time.Now().Add(2 * time.Hour)
	firstParser := models.ProductParser{
		ID:     parserAgcID,
		Active: true,
		Schedule: models.ProductParserSchedule{
			StartFixTime: fmt.Sprintf("%02d:%02d:00", firstFixedTime.Hour(), firstFixedTime.Minute()),
		},
	}

	if err := HandleParser(firstParser, nil, config.AGC{}); err != nil {
		t.Fatalf("start fixed-time parser: %v", err)
	}
	firstRuntime := getRunningParserForTest(t, parserAgcID)
	if firstRuntime.interval != 0 {
		t.Fatalf("expected fixed-time runtime, got interval %s", firstRuntime.interval)
	}
	if firstRuntime.fixedTimeHour != firstFixedTime.Hour() || firstRuntime.fixedTimeMin != firstFixedTime.Minute() {
		t.Fatalf(
			"expected fixed time %02d:%02d, got %02d:%02d",
			firstFixedTime.Hour(),
			firstFixedTime.Minute(),
			firstRuntime.fixedTimeHour,
			firstRuntime.fixedTimeMin,
		)
	}

	intervalParser := firstParser
	intervalParser.Schedule = models.ProductParserSchedule{
		StartIntervalSec: 5400,
	}
	if err := HandleParser(intervalParser, nil, config.AGC{}); err != nil {
		t.Fatalf("switch parser to interval: %v", err)
	}
	intervalRuntime := getRunningParserForTest(t, parserAgcID)
	if intervalRuntime == firstRuntime {
		t.Fatal("expected parser runtime to be replaced after schedule update")
	}
	if intervalRuntime.interval != 90*time.Minute {
		t.Fatalf("expected interval 90m, got %s", intervalRuntime.interval)
	}
	assertParserStoppedForTest(t, firstRuntime)

	secondFixedTime := time.Now().Add(3 * time.Hour)
	fixedParser := intervalParser
	fixedParser.Schedule = models.ProductParserSchedule{
		StartFixTime: fmt.Sprintf("%02d:%02d:00", secondFixedTime.Hour(), secondFixedTime.Minute()),
	}
	if err := HandleParser(fixedParser, nil, config.AGC{}); err != nil {
		t.Fatalf("switch parser back to fixed time: %v", err)
	}
	fixedRuntime := getRunningParserForTest(t, parserAgcID)
	if fixedRuntime == intervalRuntime {
		t.Fatal("expected parser runtime to be replaced after switching to fixed time")
	}
	if fixedRuntime.interval != 0 {
		t.Fatalf("expected fixed-time runtime, got interval %s", fixedRuntime.interval)
	}
	if fixedRuntime.fixedTimeHour != secondFixedTime.Hour() || fixedRuntime.fixedTimeMin != secondFixedTime.Minute() {
		t.Fatalf(
			"expected fixed time %02d:%02d, got %02d:%02d",
			secondFixedTime.Hour(),
			secondFixedTime.Minute(),
			fixedRuntime.fixedTimeHour,
			fixedRuntime.fixedTimeMin,
		)
	}
	assertParserStoppedForTest(t, intervalRuntime)
}

func TestHandleParserKeepsCurrentRuntimeWhenUpdatedScheduleIsInvalid(t *testing.T) {
	StopParser(parserAgcID)
	defer StopParser(parserAgcID)

	prodParser := models.ProductParser{
		ID:     parserAgcID,
		Active: true,
		Schedule: models.ProductParserSchedule{
			StartIntervalSec: 3600,
		},
	}
	if err := HandleParser(prodParser, nil, config.AGC{}); err != nil {
		t.Fatalf("start parser: %v", err)
	}
	currentRuntime := getRunningParserForTest(t, parserAgcID)

	prodParser.Schedule = models.ProductParserSchedule{StartFixTime: "25:00"}
	if err := HandleParser(prodParser, nil, config.AGC{}); err == nil {
		t.Fatal("expected invalid schedule error")
	}

	runtimeAfterError := getRunningParserForTest(t, parserAgcID)
	if runtimeAfterError != currentRuntime {
		t.Fatal("invalid schedule must not replace the currently running parser")
	}
}

func getRunningParserForTest(t *testing.T, parserID string) *RunningParser {
	t.Helper()

	ParserMu.Lock()
	defer ParserMu.Unlock()

	runtime, ok := RunningParsers[parserID]
	if !ok {
		t.Fatalf("parser %s is not running", parserID)
	}

	return runtime
}

func assertParserStoppedForTest(t *testing.T, runtime *RunningParser) {
	t.Helper()

	select {
	case <-runtime.done:
	default:
		t.Fatal("previous parser runtime has not stopped")
	}
}
