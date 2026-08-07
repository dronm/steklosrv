//go:build integration

package apitest

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestProductImageRemoveWatermarksByImageID(t *testing.T) {
	if os.Getenv("API_TEST_REMOVE_WATERMARKS") != "1" {
		t.Skip("set API_TEST_REMOVE_WATERMARKS=1 to run the slow watermark-removal integration test")
	}

	c := NewClient(t)
	c.HTTP.Timeout = 5 * time.Minute
	c.Login(t)

	productID := createProduct(t, c, "product_image_remove_watermarks")
	inputAbs := writeAPIProductImageTestPNG(t)

	uploaded := c.DoMultipartFile(
		t,
		http.MethodPost,
		fmt.Sprintf("/api/products/%d/images", productID),
		"file",
		inputAbs,
		map[string]string{"name": "remove-watermarks-test.png"},
		http.StatusCreated,
	)
	imageID := StringFromJSON(t, uploaded, "id")
	if strings.TrimSpace(imageID) == "" {
		t.Fatal("uploaded image id is empty")
	}

	removed := c.DoJSON(
		t,
		http.MethodPatch,
		fmt.Sprintf("/api/product-images/%s/remove-watermarks", imageID),
		nil,
		http.StatusOK,
	)

	if got := StringFromJSON(t, removed, "id"); got != imageID {
		t.Fatalf("expected image id %q, got %q", imageID, got)
	}
	metadata, ok := removed["metadata"].(map[string]any)
	if !ok {
		t.Fatalf("expected metadata object, got %T", removed["metadata"])
	}
	if metadata["watermarks_removed"] != true {
		t.Fatalf("expected metadata.watermarks_removed=true, got %v", metadata["watermarks_removed"])
	}
}

func writeAPIProductImageTestPNG(t *testing.T) string {
	t.Helper()

	filePath := filepath.Join(t.TempDir(), "remove-watermarks-test.png")
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			img.Set(x, y, color.RGBA{R: uint8(240 + x), G: uint8(240 + y), B: 240, A: 255})
		}
	}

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
