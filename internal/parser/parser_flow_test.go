package parser

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dronm/steklomarket/internal/models"
)

func TestRetrieveCatalogPagePreservesPaginationQuery(t *testing.T) {
	t.Parallel()

	type requestData struct {
		path       string
		pageNumber string
	}
	requests := make(chan requestData, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests <- requestData{
			path:       r.URL.Path,
			pageNumber: r.URL.Query().Get("PAGEN_1"),
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	p := NewAGCParser(server.URL, 5, "")
	if _, err := p.RetrieveCatalogPage(context.Background(), 2); err != nil {
		t.Fatalf("RetrieveCatalogPage() error = %v", err)
	}

	request := <-requests
	if request.path != "/catalog/" {
		t.Fatalf("request path = %q, want %q", request.path, "/catalog/")
	}
	if request.pageNumber != "2" {
		t.Fatalf("PAGEN_1 = %q, want %q", request.pageNumber, "2")
	}
}

func TestRetrievePageAddsSlashBeforeQueryString(t *testing.T) {
	t.Parallel()

	type requestData struct {
		path string
		view string
	}
	requests := make(chan requestData, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests <- requestData{
			path: r.URL.Path,
			view: r.URL.Query().Get("view"),
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	p := NewAGCParser(server.URL, 5, "")
	if _, err := p.RetrievePage(context.Background(), "products/test?view=full"); err != nil {
		t.Fatalf("RetrievePage() error = %v", err)
	}

	request := <-requests
	if request.path != "/products/test/" {
		t.Fatalf("request path = %q, want %q", request.path, "/products/test/")
	}
	if request.view != "full" {
		t.Fatalf("view = %q, want %q", request.view, "full")
	}
}

func TestRetrieveProductInfoRequiresHref(t *testing.T) {
	t.Parallel()

	p := NewAGCParser("https://example.com", 5, "")
	_, err := p.RetrieveProductInfo(context.Background(), &models.ProductAgcAttrs{AGCCode: "AGC-1"})
	if err == nil {
		t.Fatal("RetrieveProductInfo() error = nil, want missing Href error")
	}
}

func TestSplitPageRangesCoversEveryPageOnce(t *testing.T) {
	t.Parallel()

	got := splitPageRanges(7, 3)
	want := []pageRange{
		{start: 0, end: 3},
		{start: 3, end: 5},
		{start: 5, end: 7},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("splitPageRanges() = %#v, want %#v", got, want)
	}
}

func TestSplitPageRangesDoesNotCreateEmptyWorkers(t *testing.T) {
	t.Parallel()

	got := splitPageRanges(2, 5)
	want := []pageRange{
		{start: 0, end: 1},
		{start: 1, end: 2},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("splitPageRanges() = %#v, want %#v", got, want)
	}
}

func TestSplitPageRangesRejectsInvalidInput(t *testing.T) {
	t.Parallel()

	if got := splitPageRanges(0, 1); got != nil {
		t.Fatalf("splitPageRanges(0, 1) = %#v, want nil", got)
	}
	if got := splitPageRanges(1, 0); got != nil {
		t.Fatalf("splitPageRanges(1, 0) = %#v, want nil", got)
	}
}

func TestAGCScraperValidateRejectsInvalidWorkerCounts(t *testing.T) {
	t.Parallel()

	p := &AGCParser{SessID: "session"}
	tests := []struct {
		name                    string
		workerCount             int
		dbWorkerCount           int
		discontinuedWorkerCount int
	}{
		{name: "page workers", workerCount: 0, dbWorkerCount: 1, discontinuedWorkerCount: 1},
		{name: "database workers", workerCount: 1, dbWorkerCount: 0, discontinuedWorkerCount: 1},
		{name: "discontinued workers", workerCount: 1, dbWorkerCount: 1, discontinuedWorkerCount: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			scraper := NewAGCScraper(
				p,
				tt.workerCount,
				tt.dbWorkerCount,
				tt.discontinuedWorkerCount,
				"/tmp/images",
			)
			if err := scraper.validate(); err == nil {
				t.Fatal("validate() error = nil, want validation error")
			}
		})
	}
}

func TestRetrieveItemImagesSkipsExistingFileWithFreshParsedImage(t *testing.T) {
	t.Parallel()

	var requestCount atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestCount.Add(1)
		_, _ = w.Write([]byte("image-data"))
	}))
	defer server.Close()

	p := NewAGCParser(server.URL, 5, "")
	imageDir := filepath.Join(t.TempDir(), "nested", "agc")

	firstItem := models.ProductAgcAttrs{
		AGCCode: "AGC-1",
		Images: []models.ProductAgcItemImage{
			{Src: "images/test.jpg"},
		},
	}
	if err := p.RetrieveItemImages(context.Background(), &firstItem, imageDir); err != nil {
		t.Fatalf("first RetrieveItemImages() error = %v", err)
	}
	if requestCount.Load() != 1 {
		t.Fatalf("first request count = %d, want 1", requestCount.Load())
	}
	if p.Stat.downloadedPics.Load() != 1 {
		t.Fatalf("downloaded pictures = %d, want 1", p.Stat.downloadedPics.Load())
	}

	fileName := firstItem.Images[0].FileName
	if fileName == "" {
		t.Fatal("first image file name is empty")
	}
	before, err := os.Stat(fileName)
	if err != nil {
		t.Fatalf("stat first image: %v", err)
	}

	freshItem := models.ProductAgcAttrs{
		AGCCode: "AGC-1",
		Images: []models.ProductAgcItemImage{
			{Src: "images/test.jpg"},
		},
	}
	time.Sleep(10 * time.Millisecond)
	if err := p.RetrieveItemImages(context.Background(), &freshItem, imageDir); err != nil {
		t.Fatalf("second RetrieveItemImages() error = %v", err)
	}
	if requestCount.Load() != 1 {
		t.Fatalf("second request count = %d, want still 1", requestCount.Load())
	}
	if p.Stat.downloadedPics.Load() != 1 {
		t.Fatalf("downloaded pictures after second call = %d, want still 1", p.Stat.downloadedPics.Load())
	}
	if freshItem.Images[0].FileName != fileName {
		t.Fatalf("fresh image file name = %q, want %q", freshItem.Images[0].FileName, fileName)
	}

	after, err := os.Stat(fileName)
	if err != nil {
		t.Fatalf("stat second image: %v", err)
	}
	if !after.ModTime().Equal(before.ModTime()) {
		t.Fatalf("existing image modification time changed from %s to %s", before.ModTime(), after.ModTime())
	}
}

func TestRetrieveItemImagesContinuesAfterIndividualImageError(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/images/bad.jpg" {
			http.Error(w, "failure", http.StatusInternalServerError)
			return
		}
		_, _ = w.Write([]byte("good-image"))
	}))
	defer server.Close()

	p := NewAGCParser(server.URL, 5, "")
	item := models.ProductAgcAttrs{
		AGCCode: "AGC-2",
		Images: []models.ProductAgcItemImage{
			{Src: "images/bad.jpg"},
			{Src: "images/good.jpg"},
		},
	}

	err := p.RetrieveItemImages(context.Background(), &item, t.TempDir())
	if err == nil {
		t.Fatal("RetrieveItemImages() error = nil, want bad image error")
	}
	if item.Images[1].FileName == "" {
		t.Fatal("good image file name is empty")
	}
	if _, statErr := os.Stat(item.Images[1].FileName); statErr != nil {
		t.Fatalf("good image was not written: %v", statErr)
	}
	if p.Stat.downloadedPics.Load() != 1 {
		t.Fatalf("downloaded pictures = %d, want 1", p.Stat.downloadedPics.Load())
	}
}

func TestRetrieveItemImagesDeduplicatesConcurrentDownloads(t *testing.T) {
	t.Parallel()

	var requestCount atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestCount.Add(1)
		time.Sleep(25 * time.Millisecond)
		_, _ = w.Write([]byte("shared-image"))
	}))
	defer server.Close()

	p := NewAGCParser(server.URL, 5, "")
	imageDir := t.TempDir()

	const goroutineCount = 8
	var wg sync.WaitGroup
	errorsCh := make(chan error, goroutineCount)
	for i := 0; i < goroutineCount; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			item := models.ProductAgcAttrs{
				AGCCode: "AGC-3",
				Images: []models.ProductAgcItemImage{
					{Src: "images/shared.jpg"},
				},
			}
			errorsCh <- p.RetrieveItemImages(context.Background(), &item, imageDir)
		}()
	}
	wg.Wait()
	close(errorsCh)

	for err := range errorsCh {
		if err != nil {
			t.Fatalf("RetrieveItemImages() error = %v", err)
		}
	}
	if requestCount.Load() != 1 {
		t.Fatalf("request count = %d, want 1", requestCount.Load())
	}
	if p.Stat.downloadedPics.Load() != 1 {
		t.Fatalf("downloaded pictures = %d, want 1", p.Stat.downloadedPics.Load())
	}
}

func TestRetrievePageStatusReturnsNotFound(t *testing.T) {
	t.Parallel()

	type requestData struct {
		path   string
		method string
		cookie string
	}
	requests := make(chan requestData, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests <- requestData{
			path:   r.URL.Path,
			method: r.Method,
			cookie: r.Header.Get("Cookie"),
		}
		http.NotFound(w, r)
	}))
	defer server.Close()

	p := NewAGCParser(server.URL, 5, "")
	p.SessID = "session-id"
	p.GuestID = "guest-id"
	p.LastVisit = "last-visit"

	statusCode, err := p.RetrievePageStatus(context.Background(), "catalog/product-1")
	if err != nil {
		t.Fatalf("RetrievePageStatus() error = %v", err)
	}
	if statusCode != http.StatusNotFound {
		t.Fatalf("RetrievePageStatus() status = %d, want %d", statusCode, http.StatusNotFound)
	}

	request := <-requests
	if request.method != http.MethodGet {
		t.Fatalf("request method = %q, want %q", request.method, http.MethodGet)
	}
	if request.path != "/catalog/product-1/" {
		t.Fatalf("request path = %q, want %q", request.path, "/catalog/product-1/")
	}
	if !strings.Contains(request.cookie, "PHPSESSID=session-id") {
		t.Fatalf("request cookie = %q, want authenticated PHP session", request.cookie)
	}
}

func TestRetrievePageStatusReturnsServerErrorWithoutConvertingIt(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "failure", http.StatusServiceUnavailable)
	}))
	defer server.Close()

	p := NewAGCParser(server.URL, 5, "")
	statusCode, err := p.RetrievePageStatus(context.Background(), "/catalog/product-2/")
	if err != nil {
		t.Fatalf("RetrievePageStatus() error = %v", err)
	}
	if statusCode != http.StatusServiceUnavailable {
		t.Fatalf("RetrievePageStatus() status = %d, want %d", statusCode, http.StatusServiceUnavailable)
	}
}

func TestParseItemParsesTechnicalDataAndCalibration(t *testing.T) {
	t.Parallel()

	content := []byte(`
		<div class="product-item-property">
			<div class="product-item-property-header">Технические данные</div>
			<div class="product-item-property-text">  технические данные AGC  </div>
		</div>
		<div class="product-item-property">
			<div class="product-item-property-header">Калибровка</div>
			<div class="product-item-property-text">  стационарная и динамическая калибровка  </div>
		</div>
	`)

	parser := NewAGCParser("https://example.com", 5, "")
	item := models.ProductAgcAttrs{}
	if err := parser.ParseItem(context.Background(), content, &item); err != nil {
		t.Fatalf("ParseItem() error = %v", err)
	}

	if item.TechData == nil || *item.TechData != "технические данные AGC" {
		t.Fatalf("TechData = %v", item.TechData)
	}
	if item.Calibration == nil || *item.Calibration != "стационарная и динамическая калибровка" {
		t.Fatalf("Calibration = %v", item.Calibration)
	}
}
