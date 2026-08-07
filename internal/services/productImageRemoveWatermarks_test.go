package services

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/dronm/steklomarket/internal/config"
	"github.com/dronm/steklomarket/internal/models"
)

func TestRemoveWatermarksWithAPISuccess(t *testing.T) {
	t.Parallel()

	inputAbs := writeProductImageTestPNG(t, t.TempDir(), "input.png")
	outputAbs := filepath.Join(t.TempDir(), "output.png")
	encodedOutput := base64.StdEncoding.EncodeToString(readFile(t, inputAbs))

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("expected POST, got %s", r.Method)
		}
		if r.Header.Get("Authorization") != "Bearer test-api-key" {
			t.Fatalf("unexpected Authorization header: %q", r.Header.Get("Authorization"))
		}
		if err := r.ParseMultipartForm(2 << 20); err != nil {
			t.Fatalf("ParseMultipartForm(): %v", err)
		}
		if got := r.FormValue("model"); got != "test-model" {
			t.Fatalf("expected model test-model, got %q", got)
		}
		if got := r.FormValue("prompt"); got != "remove test watermark" {
			t.Fatalf("unexpected prompt: %q", got)
		}

		files := r.MultipartForm.File["image[]"]
		if len(files) != 1 {
			t.Fatalf("expected one image[] file, got %d", len(files))
		}
		if files[0].Header.Get("Content-Type") != "image/png" {
			t.Fatalf("expected uploaded content type image/png, got %q", files[0].Header.Get("Content-Type"))
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]string{{"b64_json": encodedOutput}},
		}); err != nil {
			t.Fatalf("Encode(): %v", err)
		}
	}))
	defer server.Close()

	service := newProductImageWatermarkAPITestService(server.URL, "2s")
	err := service.removeWatermarksWithAPI(context.Background(), productImageWatermarkAPITestImage(), inputAbs, outputAbs, "remove test watermark")
	if err != nil {
		t.Fatalf("removeWatermarksWithAPI(): %v", err)
	}

	if got := readFile(t, outputAbs); len(got) == 0 {
		t.Fatal("expected non-empty output file")
	}
}

func TestRemoveWatermarksWithAPITimeoutUsesConfiguredTimeout(t *testing.T) {
	inputAbs := writeProductImageTestPNG(t, t.TempDir(), "input.png")
	outputAbs := filepath.Join(t.TempDir(), "output.png")

	apiURL, cleanup := newBlockingWatermarkAPITestServer(t)
	defer cleanup()

	service := newProductImageWatermarkAPITestService(apiURL, "25ms")
	startedAt := time.Now()
	err := service.removeWatermarksWithAPI(context.Background(), productImageWatermarkAPITestImage(), inputAbs, outputAbs, "remove test watermark")
	elapsed := time.Since(startedAt)

	if err == nil {
		t.Fatal("expected timeout error, got nil")
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected context.DeadlineExceeded, got %v", err)
	}
	if elapsed > 2*time.Second {
		t.Fatalf("configured timeout was not applied; elapsed=%s err=%v", elapsed, err)
	}
	if !strings.Contains(err.Error(), "parent_ctx_err=<nil>") || !strings.Contains(err.Error(), "api_ctx_err=context deadline exceeded") {
		t.Fatalf("expected diagnostic error to identify the api timeout, got: %v", err)
	}
}

func TestRemoveWatermarksWithAPIParentContextTimeoutWins(t *testing.T) {
	inputAbs := writeProductImageTestPNG(t, t.TempDir(), "input.png")
	outputAbs := filepath.Join(t.TempDir(), "output.png")

	apiURL, cleanup := newBlockingWatermarkAPITestServer(t)
	defer cleanup()

	service := newProductImageWatermarkAPITestService(apiURL, "5s")
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Millisecond)
	defer cancel()

	startedAt := time.Now()
	err := service.removeWatermarksWithAPI(ctx, productImageWatermarkAPITestImage(), inputAbs, outputAbs, "remove test watermark")
	elapsed := time.Since(startedAt)

	if err == nil {
		t.Fatal("expected timeout error, got nil")
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected context.DeadlineExceeded, got %v", err)
	}
	if elapsed > 2*time.Second {
		t.Fatalf("parent context timeout was not applied; elapsed=%s err=%v", elapsed, err)
	}
	if !strings.Contains(err.Error(), "parent_ctx_err=context deadline exceeded") {
		t.Fatalf("expected diagnostic error to identify parent context timeout, got: %v", err)
	}
}

func newBlockingWatermarkAPITestServer(t *testing.T) (string, func()) {
	t.Helper()

	unblock := make(chan struct{})
	var cleanupOnce sync.Once

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
			return
		case <-unblock:
			return
		}
	}))

	cleanup := func() {
		cleanupOnce.Do(func() {
			close(unblock)
			server.CloseClientConnections()
			server.Close()
		})
	}

	return server.URL, cleanup
}

func newProductImageWatermarkAPITestService(apiURL string, timeout string) *ProductImageService {
	return &ProductImageService{
		Config: config.ProductImagesConfig{
			MaxFileSize: 2 << 20,
			RemoveWatermarks: config.ProductImageRemoveWatermarksConfig{
				Timeout: timeout,
				API: config.ProductImageRemoveWatermarksAPIConfig{
					URL:         apiURL,
					APIKey:      "test-api-key",
					Model:       "test-model",
					ImageField:  "image[]",
					PromptField: "prompt",
				},
			},
		},
	}
}

func productImageWatermarkAPITestImage() models.ProductImage {
	return models.ProductImage{
		ID:           "test-image",
		ProductID:    1,
		OriginalName: "input.png",
	}
}

func writeProductImageTestPNG(t *testing.T, dir string, name string) string {
	t.Helper()

	filePath := filepath.Join(dir, name)
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	img.Set(1, 0, color.RGBA{G: 255, A: 255})
	img.Set(0, 1, color.RGBA{B: 255, A: 255})
	img.Set(1, 1, color.RGBA{R: 255, G: 255, B: 255, A: 255})

	file, err := os.Create(filePath)
	if err != nil {
		t.Fatalf("os.Create(): %v", err)
	}
	defer file.Close()

	if err := png.Encode(file, img); err != nil {
		t.Fatalf("png.Encode(): %v", err)
	}

	return filePath
}

func readFile(t *testing.T, filePath string) []byte {
	t.Helper()

	file, err := os.Open(filePath)
	if err != nil {
		t.Fatalf("os.Open(%q): %v", filePath, err)
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		t.Fatalf("io.ReadAll(%q): %v", filePath, err)
	}

	return data
}
