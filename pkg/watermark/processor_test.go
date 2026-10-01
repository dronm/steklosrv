package watermark

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestProcessAPIValidatesAndPreservesOriginal(t *testing.T) {
	t.Setenv("WATERMARK_TEST_KEY", "test-key")
	input := testPNG(t, color.NRGBA{R: 120, A: 255})
	output := testPNG(t, color.NRGBA{G: 120, A: 255})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPost || request.Header.Get("Authorization") != "Bearer test-key" || request.Header.Get("Query-Id") != "query-123" {
			t.Errorf("unexpected request method or headers")
		}
		if err := request.ParseMultipartForm(1 << 20); err != nil {
			t.Errorf("parse multipart: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		defer request.MultipartForm.RemoveAll()
		for name, expected := range map[string]string{
			"model": "test-model", "instruction": "remove AGC watermark", "output_format": "png", "size": "auto", "quality": "high",
		} {
			if got := request.FormValue(name); got != expected {
				t.Errorf("%s = %q, want %q", name, got, expected)
			}
		}
		files := request.MultipartForm.File["source[]"]
		if len(files) != 1 || files[0].Filename != "glass.png" || files[0].Header.Get("Content-Type") != "image/png" {
			t.Errorf("unexpected uploaded image metadata: %#v", files)
		}
		writeAPIOutput(t, w, output)
	}))
	defer server.Close()
	config := testAPIConfig(server.URL)
	config.API.APIKey = ""
	config.API.APIKeyEnv = "WATERMARK_TEST_KEY"
	config.API.ImageField = "source[]"
	config.API.PromptField = "instruction"
	config.API.OutputFormat = "png"
	config.API.Size = "auto"
	config.API.Quality = "high"
	processor := mustProcessor(t, config)
	source := testSource(t, input)
	source.OriginalName = "glass.png"
	source.QueryID = "query-123"
	result, err := processor.Process(context.Background(), source)
	if err != nil {
		t.Fatalf("Process(): %v", err)
	}
	if result.ContentType != "image/png" || result.SizeBytes != int64(len(output)) || result.Width != 3 || result.Height != 2 {
		t.Fatalf("unexpected result: %#v", result)
	}
	assertFile(t, source.InputPath, input)
	assertFile(t, source.OutputPath, output)
	assertNoTemporaryOutput(t, source.OutputPath)
}

func TestProcessAPIRejectsInvalidOutputsWithoutReplacingDestination(t *testing.T) {
	input := testPNG(t, color.NRGBA{R: 120, A: 255})
	bomb := append([]byte(nil), input...)
	binary.BigEndian.PutUint32(bomb[16:20], 32768)
	binary.BigEndian.PutUint32(bomb[20:24], 32768)
	binary.BigEndian.PutUint32(bomb[29:33], crc32.ChecksumIEEE(bomb[12:29]))
	for _, test := range []struct {
		name   string
		output []byte
		limit  int64
		want   string
	}{
		{name: "empty", want: "did not return image"},
		{name: "not image", output: []byte("a fake image"), want: "unsupported"},
		{name: "truncated PNG", output: input[:len(input)/2], want: "decode"},
		{name: "output limit", output: input, limit: 10, want: "exceeds"},
		{name: "pixel limit", output: bomb, want: "safe raster limits"},
		{name: "unsupported WebP", output: []byte("RIFF\x20\x00\x00\x00WEBPVP8 "), want: "use PNG, JPEG or GIF"},
	} {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				writeAPIOutput(t, w, test.output)
			}))
			defer server.Close()
			config := testAPIConfig(server.URL)
			if test.limit > 0 {
				config.MaxOutputBytes = test.limit
			}
			processor := mustProcessor(t, config)
			source := testSource(t, input)
			existing := []byte("previous destination")
			if err := os.WriteFile(source.OutputPath, existing, 0o600); err != nil {
				t.Fatal(err)
			}
			if _, err := processor.Process(context.Background(), source); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("error = %v, want %q", err, test.want)
			}
			assertFile(t, source.InputPath, input)
			assertFile(t, source.OutputPath, existing)
			assertNoTemporaryOutput(t, source.OutputPath)
		})
	}
}

func TestProcessAPIRejectsBadResponses(t *testing.T) {
	for _, test := range []struct {
		name, response, want string
		status               int
	}{
		{name: "provider error", response: "provider unavailable", want: "status 503", status: 503},
		{name: "invalid JSON", response: "invalid", want: "parse"},
		{name: "missing data", response: `{"data":[]}`, want: "did not return image"},
		{name: "invalid base64", response: `{"data":[{"b64_json":"invalid!"}]}`, want: "decode"},
		{name: "response limit", response: strings.Repeat("a", 66<<10), want: "response exceeds"},
	} {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				if test.status != 0 {
					w.WriteHeader(test.status)
				}
				_, _ = w.Write([]byte(test.response))
			}))
			defer server.Close()
			config := testAPIConfig(server.URL)
			config.MaxOutputBytes = 100
			source := testSource(t, testPNG(t, color.NRGBA{A: 255}))
			if _, err := mustProcessor(t, config).Process(context.Background(), source); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("error = %v, want %q", err, test.want)
			}
			if _, err := os.Stat(source.OutputPath); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("failed processing created destination: %v", err)
			}
			assertNoTemporaryOutput(t, source.OutputPath)
		})
	}
}

func TestProcessRespectsConfiguredAndParentTimeouts(t *testing.T) {
	for _, parentDeadline := range []bool{false, true} {
		name := "configured timeout"
		if parentDeadline {
			name = "parent timeout"
		}
		t.Run(name, func(t *testing.T) {
			unblock := make(chan struct{})
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
				select {
				case <-request.Context().Done():
				case <-unblock:
				}
			}))
			defer server.Close()
			defer close(unblock)
			config := testAPIConfig(server.URL)
			config.Timeout = 25 * time.Millisecond
			ctx := context.Background()
			if parentDeadline {
				config.Timeout = 5 * time.Second
				var cancel context.CancelFunc
				ctx, cancel = context.WithTimeout(ctx, 25*time.Millisecond)
				defer cancel()
			}
			source := testSource(t, testPNG(t, color.NRGBA{A: 255}))
			if _, err := mustProcessor(t, config).Process(ctx, source); !errors.Is(err, context.DeadlineExceeded) {
				t.Fatalf("error = %v, want deadline exceeded", err)
			}
			assertNoTemporaryOutput(t, source.OutputPath)
		})
	}
}

func TestProcessRejectsSameFileAndOversizedSource(t *testing.T) {
	processor := mustProcessor(t, testAPIConfig("http://127.0.0.1:1"))
	input := testPNG(t, color.NRGBA{A: 255})
	source := testSource(t, input)
	for _, kind := range []string{"same path", "hard link", "symlink"} {
		t.Run(kind, func(t *testing.T) {
			candidate := source
			switch kind {
			case "same path":
				candidate.OutputPath = candidate.InputPath
			case "hard link":
				candidate.OutputPath = filepath.Join(t.TempDir(), "link")
				if err := os.Link(candidate.InputPath, candidate.OutputPath); err != nil {
					t.Fatal(err)
				}
			case "symlink":
				candidate.OutputPath = filepath.Join(t.TempDir(), "link")
				if err := os.Symlink(candidate.InputPath, candidate.OutputPath); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := processor.Process(context.Background(), candidate); err == nil || !strings.Contains(err.Error(), "differ") {
				t.Fatalf("expected same-file rejection, got %v", err)
			}
			assertFile(t, source.InputPath, input)
		})
	}
	config := testAPIConfig("http://127.0.0.1:1")
	config.MaxInputBytes = 10
	if _, err := mustProcessor(t, config).Process(context.Background(), source); err == nil || !strings.Contains(err.Error(), "source exceeds") {
		t.Fatalf("expected source-size rejection, got %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := processor.Process(ctx, source); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
}

func TestProcessScriptValidatesOutputAndExpandsArguments(t *testing.T) {
	input := testPNG(t, color.NRGBA{A: 255})
	for _, mode := range []string{"copy", "missing", "empty", "invalid", "too-large", "timeout", "timeout-descendant", "failure", "mutate-input", "symlink-output"} {
		t.Run(mode, func(t *testing.T) {
			config := Config{
				Mode: "script", Prompt: "remove $HOME; `literal` AGC", Timeout: 3 * time.Second,
				MaxInputBytes: 1 << 20, MaxOutputBytes: 1024,
				Script: ScriptConfig{Path: os.Args[0], Args: []string{
					"-test.run=TestWatermarkScriptHelper", "--", "watermark-helper", mode,
					"{input}", "{output}", "{prompt}", "{image_id}", "{product_id}", "{original_name}",
				}},
			}
			if strings.HasPrefix(mode, "timeout") {
				config.Timeout = 100 * time.Millisecond
			}
			source := testSource(t, input)
			source.ID = "image-123"
			source.ProductID = 42
			source.OriginalName = "glass $(literal).png"
			started := time.Now()
			result, err := mustProcessor(t, config).Process(context.Background(), source)
			if mode == "copy" {
				if err != nil || result.ContentType != "image/png" {
					t.Fatalf("script result = %#v, error = %v", result, err)
				}
				assertFile(t, source.OutputPath, input)
			} else if strings.HasPrefix(mode, "timeout") {
				if !errors.Is(err, context.DeadlineExceeded) {
					t.Fatalf("expected script timeout, got %v", err)
				}
				if elapsed := time.Since(started); elapsed > 2500*time.Millisecond {
					t.Fatalf("canceled script pipes were not bounded: %s", elapsed)
				}
			} else if err == nil {
				t.Fatalf("expected %s script output to fail validation", mode)
			}
			assertFile(t, source.InputPath, input)
			assertNoTemporaryOutput(t, source.OutputPath)
		})
	}
}

// A child copy of this test executable stands in for a configured external script.
func TestWatermarkScriptHelper(t *testing.T) {
	index := -1
	for candidate, value := range os.Args {
		if value == "watermark-helper" {
			index = candidate
			break
		}
	}
	if index < 0 {
		return
	}
	args := os.Args[index+1:]
	if len(args) != 7 || args[3] != "remove $HOME; `literal` AGC" || args[4] != "image-123" || args[5] != "42" || args[6] != "glass $(literal).png" {
		os.Exit(2)
	}
	var output []byte
	var err error
	switch args[0] {
	case "copy":
		output, err = os.ReadFile(args[1])
	case "missing":
		os.Exit(0)
	case "empty":
	case "invalid":
		output = []byte("invalid raster")
	case "too-large":
		output = bytes.Repeat([]byte("a"), 2048)
	case "timeout":
		time.Sleep(30 * time.Second)
	case "timeout-descendant":
		childArgs := append([]string(nil), args...)
		childArgs[0] = "child-hold-pipe"
		command := exec.Command(os.Args[0], append([]string{"-test.run=TestWatermarkScriptHelper", "--", "watermark-helper"}, childArgs...)...)
		command.Stdout = os.Stdout
		command.Stderr = os.Stderr
		if err := command.Start(); err != nil {
			os.Exit(1)
		}
		time.Sleep(30 * time.Second)
	case "child-hold-pipe":
		time.Sleep(3 * time.Second)
		os.Exit(0)
	case "failure":
		os.Exit(3)
	case "mutate-input":
		_ = os.WriteFile(args[1], []byte("script changed input before failing"), 0o600)
		os.Exit(3)
	case "symlink-output":
		if err := os.Symlink(args[1], args[2]); err != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}
	if err == nil {
		err = os.WriteFile(args[2], output, 0o600)
	}
	if err != nil {
		os.Exit(1)
	}
	os.Exit(0)
}

func TestNewRejectsInvalidConfig(t *testing.T) {
	for _, config := range []Config{
		{Mode: "unknown", Prompt: "remove"},
		{Mode: "api", Prompt: "remove", API: APIConfig{URL: "file:///tmp/source"}},
		{Mode: "script", Prompt: "remove"},
		{Mode: "script", Prompt: "", Script: ScriptConfig{Path: "unused"}},
		{Mode: "script", Prompt: "remove", Timeout: -time.Second, Script: ScriptConfig{Path: "unused"}},
		{Mode: "script", Prompt: "remove", MaxInputBytes: -1, Script: ScriptConfig{Path: "unused"}},
	} {
		if _, err := New(config, nil); err == nil {
			t.Fatalf("expected invalid config rejection: %#v", config)
		}
	}
}

func testAPIConfig(apiURL string) Config {
	return Config{
		Mode: "api", Prompt: "remove AGC watermark", Timeout: 2 * time.Second,
		MaxInputBytes: 1 << 20, MaxOutputBytes: 1 << 20,
		API: APIConfig{URL: apiURL, APIKey: "test-key", Model: "test-model"},
	}
}

func mustProcessor(t *testing.T, config Config) *Processor {
	t.Helper()
	processor, err := New(config, nil)
	if err != nil {
		t.Fatalf("New(): %v", err)
	}
	return processor
}

func testPNG(t *testing.T, fill color.NRGBA) []byte {
	t.Helper()
	raster := image.NewNRGBA(image.Rect(0, 0, 3, 2))
	for y := 0; y < 2; y++ {
		for x := 0; x < 3; x++ {
			raster.SetNRGBA(x, y, fill)
		}
	}
	var data bytes.Buffer
	if err := png.Encode(&data, raster); err != nil {
		t.Fatal(err)
	}
	return data.Bytes()
}

func testSource(t *testing.T, data []byte) Source {
	t.Helper()
	directory := t.TempDir()
	source := Source{InputPath: filepath.Join(directory, "input.png"), OutputPath: filepath.Join(directory, "output.png")}
	if err := os.WriteFile(source.InputPath, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return source
}

func writeAPIOutput(t *testing.T, writer http.ResponseWriter, output []byte) {
	t.Helper()
	writer.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(writer).Encode(map[string]any{"data": []map[string]string{{"b64_json": base64.StdEncoding.EncodeToString(output)}}}); err != nil {
		t.Errorf("encode fake API output: %v", err)
	}
}

func assertFile(t *testing.T, filePath string, expected []byte) {
	t.Helper()
	actual, err := os.ReadFile(filePath)
	if err != nil || !bytes.Equal(actual, expected) {
		t.Fatalf("unexpected file %q: err=%v actual=%d bytes expected=%d bytes", filePath, err, len(actual), len(expected))
	}
}

func assertNoTemporaryOutput(t *testing.T, outputPath string) {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(filepath.Dir(outputPath), ".watermark-*"))
	if err != nil || len(files) != 0 {
		t.Fatalf("temporary output leaked: files=%v err=%v", files, err)
	}
}
