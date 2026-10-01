package services

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/dronm/steklomarket/internal/config"
	"github.com/dronm/steklomarket/internal/models"
)

const agcCarouselTestPNG = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+/dS8AAAAASUVORK5CYII="

func TestAGCCarouselImageSourceRejectsUnsafeURLs(t *testing.T) {
	root := t.TempDir()
	for _, src := range []string{
		"//evil.test/photo.jpg", "https://evil.test/photo.jpg", "http:photo.jpg",
		"upload/../photo.jpg", "upload/%2e%2e/photo.jpg",
		"/%2F/evil.jpg", "upload\\photo.jpg", "upload/photo.jpg#fragment", "",
	} {
		if _, _, err := agcCarouselImageSource(src, root); err == nil {
			t.Errorf("unsafe source %q was accepted", src)
		}
	}
	normalized, target, err := agcCarouselImageSource("/upload/iblock/photo.jpg?width=640", root)
	if err != nil || normalized != "upload/iblock/photo.jpg?width=640" || filepath.Dir(target) != root {
		t.Fatalf("valid AGC source: normalized=%q target=%q err=%v", normalized, target, err)
	}
}

func agcCarouselTestServer(t *testing.T, image []byte, authCalls, imageCalls *atomic.Int32) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/":
			http.SetCookie(w, &http.Cookie{Name: "PHPSESSID", Value: "initial"})
		case r.Method == http.MethodPost && r.URL.Path == "/ajax/order.php":
			authCalls.Add(1)
			http.SetCookie(w, &http.Cookie{Name: "PHPSESSID", Value: "authenticated"})
			_, _ = w.Write([]byte("cat_redirect"))
		case r.Method == http.MethodGet && r.URL.Path == "/upload/photo.png":
			imageCalls.Add(1)
			if !strings.Contains(r.Header.Get("Cookie"), "PHPSESSID=authenticated") {
				t.Error("AGC image request was not authenticated")
			}
			_, _ = w.Write(image)
		default:
			http.NotFound(w, r)
		}
	}))
}

func agcCarouselTestService(serverURL, imageDir string) *VehicleGroupAGCCarouselService {
	return &VehicleGroupAGCCarouselService{
		AGC:    config.AGC{URL: serverURL, ImageDir: imageDir, ReqTimeoutSec: 5, Login: "user", Password: "password"},
		Assets: &MediaAssetService{Config: config.ProductImagesConfig{AllowedContentTypes: []string{"image/png"}}},
	}
}

func TestResolveAGCImagesDownloadsMissingPhotosFromSource(t *testing.T) {
	image, err := base64.StdEncoding.DecodeString(agcCarouselTestPNG)
	if err != nil {
		t.Fatal(err)
	}
	var authCalls, imageCalls atomic.Int32
	server := agcCarouselTestServer(t, image, &authCalls, &imageCalls)
	defer server.Close()
	root := filepath.Join(t.TempDir(), "agc")
	service := agcCarouselTestService(server.URL, root)
	source := agcCarouselSource{
		AGCCode: "4031766",
		Images:  []models.ProductAgcItemImage{{Src: "/upload/photo.png", FileName: "/different-host/agc/photo.png"}},
	}
	paths, err := service.resolveAGCImages(context.Background(), source, "4031766")
	if err != nil || len(paths) != 1 {
		t.Fatalf("resolve images: paths=%q err=%v", paths, err)
	}
	_, expected, _ := agcCarouselImageSource(source.Images[0].Src, root)
	if paths[0] != expected {
		t.Fatalf("resolved path %q, want local cache path %q", paths[0], expected)
	}
	if authCalls.Load() != 1 || imageCalls.Load() != 1 {
		t.Fatalf("fetch auth=%d image=%d, want 1/1", authCalls.Load(), imageCalls.Load())
	}
	if _, err := service.resolveAGCImages(context.Background(), source, "4031766"); err != nil {
		t.Fatalf("reuse cached image: %v", err)
	}
	if authCalls.Load() != 1 || imageCalls.Load() != 1 {
		t.Fatalf("cached fetch auth=%d image=%d, want still 1/1", authCalls.Load(), imageCalls.Load())
	}
}

func TestResolveAGCImagesReplacesCachedLoginPageAndRejectsFreshHTML(t *testing.T) {
	image, _ := base64.StdEncoding.DecodeString(agcCarouselTestPNG)
	var authCalls, imageCalls atomic.Int32
	server := agcCarouselTestServer(t, image, &authCalls, &imageCalls)
	defer server.Close()
	root := t.TempDir()
	service := agcCarouselTestService(server.URL, root)
	source := agcCarouselSource{AGCCode: "4031766", Images: []models.ProductAgcItemImage{{Src: "upload/photo.png"}}}
	_, target, _ := agcCarouselImageSource(source.Images[0].Src, root)
	if err := os.WriteFile(target, []byte("<html>login</html>"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := service.resolveAGCImages(context.Background(), source, "4031766"); err != nil {
		t.Fatalf("replace HTML cache: %v", err)
	}
	if authCalls.Load() != 1 || imageCalls.Load() != 1 {
		t.Fatalf("HTML cache recovery auth=%d image=%d, want 1/1", authCalls.Load(), imageCalls.Load())
	}
	stored, err := os.ReadFile(target)
	if err != nil || string(stored) != string(image) {
		t.Fatalf("cached login page not replaced: %v", err)
	}

	if err := os.Remove(target); err != nil {
		t.Fatal(err)
	}
	badServer := agcCarouselTestServer(t, []byte("<html>login</html>"), &authCalls, &imageCalls)
	defer badServer.Close()
	service.AGC.URL = badServer.URL
	if _, err := service.resolveAGCImages(context.Background(), source, "4031766"); err == nil || !strings.Contains(err.Error(), "photo 1 is not a supported image") {
		t.Fatalf("expected numbered invalid photo error, got %v", err)
	}
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Fatalf("invalid downloaded cache still present: %v", err)
	}
}

func TestResolveAGCImagesRejectsCacheSymlink(t *testing.T) {
	root := t.TempDir()
	service := agcCarouselTestService("", root)
	source := agcCarouselSource{AGCCode: "4031766", Images: []models.ProductAgcItemImage{{Src: "upload/photo.png"}}}
	_, target, _ := agcCarouselImageSource(source.Images[0].Src, root)
	outside := filepath.Join(t.TempDir(), "outside.png")
	if err := os.WriteFile(outside, []byte("other file"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, target); err != nil {
		t.Skipf("symlink not available: %v", err)
	}
	if _, err := service.resolveAGCImages(context.Background(), source, "4031766"); err == nil {
		t.Fatal("cache symlink escaping configured directory was accepted")
	}
}

func TestResolveAGCImagesRejectsCrossOriginRedirect(t *testing.T) {
	var redirected atomic.Int32
	otherOrigin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		redirected.Add(1)
		_, _ = w.Write([]byte("untrusted"))
	}))
	defer otherOrigin.Close()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			http.SetCookie(w, &http.Cookie{Name: "PHPSESSID", Value: "initial"})
		case "/ajax/order.php":
			http.SetCookie(w, &http.Cookie{Name: "PHPSESSID", Value: "authenticated"})
			_, _ = w.Write([]byte("cat_redirect"))
		case "/upload/photo.png":
			http.Redirect(w, r, otherOrigin.URL+"/private.png", http.StatusFound)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	root := t.TempDir()
	service := agcCarouselTestService(server.URL, root)
	source := agcCarouselSource{AGCCode: "4031766", Images: []models.ProductAgcItemImage{{Src: "upload/photo.png"}}}
	if _, err := service.resolveAGCImages(context.Background(), source, "4031766"); err == nil || !strings.Contains(err.Error(), "photo 1 redirected outside AGC") {
		t.Fatalf("cross-origin redirect was accepted or not explained: %v", err)
	}
	if redirected.Load() != 0 {
		t.Fatalf("followed cross-origin redirect %d times", redirected.Load())
	}
	_, target, _ := agcCarouselImageSource(source.Images[0].Src, root)
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Fatalf("redirect left cache file behind: %v", err)
	}
}

func TestResolveAGCImagesRejectsOversizedResponse(t *testing.T) {
	image, _ := base64.StdEncoding.DecodeString(agcCarouselTestPNG)
	var authCalls, imageCalls atomic.Int32
	server := agcCarouselTestServer(t, append(image, make([]byte, 1024)...), &authCalls, &imageCalls)
	defer server.Close()
	root := t.TempDir()
	service := agcCarouselTestService(server.URL, root)
	service.Assets.Config.MaxFileSize = 128
	source := agcCarouselSource{AGCCode: "4031766", Images: []models.ProductAgcItemImage{{Src: "upload/photo.png"}}}
	if _, err := service.resolveAGCImages(context.Background(), source, "4031766"); err == nil || !strings.Contains(err.Error(), "photo 1 exceeds the media size limit") {
		t.Fatalf("oversized image was accepted or not explained: %v", err)
	}
	_, target, _ := agcCarouselImageSource(source.Images[0].Src, root)
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Fatalf("oversized response left cache file behind: %v", err)
	}
	if imageCalls.Load() != 1 {
		t.Fatalf("AGC image requests=%d, want 1", imageCalls.Load())
	}
}
