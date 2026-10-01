package parser

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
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

func TestRetrieveItemImagesClearsFailedDownloadFileName(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/images/missing.jpg" {
			http.Error(w, "unavailable", http.StatusNotFound)
			return
		}
		_, _ = w.Write([]byte("image-data"))
	}))
	defer server.Close()

	dir := t.TempDir()
	item := models.ProductAgcAttrs{
		AGCCode: "AGC-4",
		Images: []models.ProductAgcItemImage{
			{Src: "images/missing.jpg", FileName: filepath.Join(dir, "stale.jpg")},
			{Src: "images/present.jpg"},
		},
	}
	if err := NewAGCParser(server.URL, 5, "").RetrieveItemImages(context.Background(), &item, dir); err == nil {
		t.Fatal("RetrieveItemImages() error = nil, want missing image error")
	}
	if item.Images[0].FileName != "" {
		t.Fatalf("failed image file name = %q, want empty", item.Images[0].FileName)
	}
	if item.Images[1].FileName == "" {
		t.Fatal("downloaded image file name is empty")
	}
	if _, err := os.Stat(item.Images[1].FileName); err != nil {
		t.Fatalf("downloaded image unavailable: %v", err)
	}
	encoded, err := json.Marshal(item)
	if err != nil {
		t.Fatalf("marshal product attrs: %v", err)
	}
	var stored struct {
		Images []models.ProductAgcItemImage `json:"image"`
	}
	if err := json.Unmarshal(encoded, &stored); err != nil {
		t.Fatalf("decode product attrs: %v", err)
	}
	if len(stored.Images) != 2 || stored.Images[0].FileName != "" || stored.Images[1].FileName == "" {
		t.Fatalf("stored image file names = %+v", stored.Images)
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

func TestParseItemParsesCertificateSeparateFromImages(t *testing.T) {
	t.Parallel()

	content := []byte(`
		<div class="product-item-property">
			<div class="product-item-property-header">Сертификат</div>
			<div class="product-item-property-text">
				<a href="/upload/iblock/523/certificate.pdf" target="_blank"> B.00484_24 </a>
			</div>
		</div>
	`)
	parser := NewAGCParser("https://example.com", 5, "")
	item := models.ProductAgcAttrs{}
	if err := parser.ParseItem(context.Background(), content, &item); err != nil {
		t.Fatalf("ParseItem() error = %v", err)
	}
	if item.Certificate == nil || item.Certificate.Number != "B.00484_24" || item.Certificate.Src != "/upload/iblock/523/certificate.pdf" {
		t.Fatalf("certificate = %#v", item.Certificate)
	}
	if len(item.Images) != 0 {
		t.Fatalf("product images = %#v, want none", item.Images)
	}

	encoded, err := json.Marshal(item)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	if !bytes.Contains(encoded, []byte(`"certificate":{"number":"B.00484_24"`)) {
		t.Fatalf("certificate missing from attrs JSON: %s", encoded)
	}
}

func TestParseItemSkipsCertificateWithoutLink(t *testing.T) {
	t.Parallel()

	content := []byte(`<div class="product-item-property"><div class="product-item-property-header">Сертификат</div><div class="product-item-property-text">B.00484_24</div></div>`)
	parser := NewAGCParser("https://example.com", 5, "")
	item := models.ProductAgcAttrs{Certificate: &models.ProductAgcItemCertificate{Src: "/upload/old.pdf"}}
	if err := parser.ParseItem(context.Background(), content, &item); err != nil {
		t.Fatalf("ParseItem() error = %v", err)
	}
	if item.Certificate != nil {
		t.Fatalf("certificate without link = %#v, want nil", item.Certificate)
	}
}

func TestRetrieveItemCertificateDownloadsPDFOnce(t *testing.T) {
	t.Parallel()

	const pdf = "%PDF-1.4\ncertificate content"
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.URL.Path != "/upload/iblock/523/certificate.pdf" || r.URL.Query().Get("version") != "1" {
			t.Errorf("requested URL = %q", r.URL.String())
		}
		if !strings.Contains(r.Header.Get("Cookie"), "PHPSESSID=session-id") {
			t.Errorf("missing parser session cookie: %q", r.Header.Get("Cookie"))
		}
		w.Header().Set("Content-Type", "application/pdf")
		_, _ = w.Write([]byte(pdf))
	}))
	defer server.Close()

	parser := NewAGCParser(server.URL, 5, "")
	parser.SessID = "session-id"
	certificateDir := filepath.Join(t.TempDir(), "agc-certificates")
	newItem := func() models.ProductAgcAttrs {
		return models.ProductAgcAttrs{
			AGCCode: "4128659",
			Certificate: &models.ProductAgcItemCertificate{
				Number: "B.00484_24",
				Src:    "/upload/iblock/523/certificate.pdf?version=1",
			},
		}
	}
	first := newItem()
	if err := parser.RetrieveItemCertificate(context.Background(), &first, certificateDir); err != nil {
		t.Fatalf("first RetrieveItemCertificate() error = %v", err)
	}
	if filepath.Dir(first.Certificate.FileName) != certificateDir {
		t.Fatalf("certificate directory = %q, want %q", filepath.Dir(first.Certificate.FileName), certificateDir)
	}
	content, err := os.ReadFile(first.Certificate.FileName)
	if err != nil || string(content) != pdf {
		t.Fatalf("saved certificate = %q, error = %v", content, err)
	}

	second := newItem()
	if err := parser.RetrieveItemCertificate(context.Background(), &second, certificateDir); err != nil {
		t.Fatalf("cached RetrieveItemCertificate() error = %v", err)
	}
	if requests.Load() != 1 || second.Certificate.FileName != first.Certificate.FileName {
		t.Fatalf("cached request count = %d, file names = %q and %q", requests.Load(), first.Certificate.FileName, second.Certificate.FileName)
	}
}

func TestRetrieveItemCertificateRejectsNonPDFAndForeignHosts(t *testing.T) {
	t.Parallel()

	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		_, _ = w.Write([]byte("<html>not a certificate</html>"))
	}))
	defer server.Close()

	parser := NewAGCParser(server.URL, 5, "")
	for _, src := range []string{
		"https://example.net/upload/certificate.pdf",
		"//example.net/upload/certificate.pdf",
		"/upload/../admin/secret.pdf",
	} {
		item := models.ProductAgcAttrs{AGCCode: "4128659", Certificate: &models.ProductAgcItemCertificate{Src: src}}
		if err := parser.RetrieveItemCertificate(context.Background(), &item, t.TempDir()); err == nil || item.Certificate.FileName != "" {
			t.Fatalf("unsafe certificate %q: error = %v, file = %q", src, err, item.Certificate.FileName)
		}
	}
	if requests.Load() != 0 {
		t.Fatalf("unsafe URLs caused %d HTTP requests", requests.Load())
	}

	item := models.ProductAgcAttrs{AGCCode: "4128659", Certificate: &models.ProductAgcItemCertificate{Src: "/upload/certificate.pdf"}}
	if err := parser.RetrieveItemCertificate(context.Background(), &item, t.TempDir()); err == nil || item.Certificate.FileName != "" {
		t.Fatalf("non-PDF response: error = %v, file = %q", err, item.Certificate.FileName)
	}
	if requests.Load() != 1 {
		t.Fatalf("non-PDF request count = %d, want 1", requests.Load())
	}
}

func TestRetrieveItemCertificateHandlesGzipResponse(t *testing.T) {
	t.Parallel()

	const pdf = "%PDF-1.7\ngzipped certificate"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Encoding", "gzip")
		writer := gzip.NewWriter(w)
		_, _ = writer.Write([]byte(pdf))
		_ = writer.Close()
	}))
	defer server.Close()

	parser := NewAGCParser(server.URL, 5, "")
	item := models.ProductAgcAttrs{AGCCode: "4128659", Certificate: &models.ProductAgcItemCertificate{Src: "/upload/certificate.pdf"}}
	if err := parser.RetrieveItemCertificate(context.Background(), &item, t.TempDir()); err != nil {
		t.Fatalf("RetrieveItemCertificate() error = %v", err)
	}
	content, err := os.ReadFile(item.Certificate.FileName)
	if err != nil || string(content) != pdf {
		t.Fatalf("decompressed certificate = %q, error = %v", content, err)
	}
}

func TestRetrieveItemCertificateRejectsRedirectOutsideAGCUpload(t *testing.T) {
	t.Parallel()

	var foreignRequests atomic.Int32
	foreignServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		foreignRequests.Add(1)
		_, _ = w.Write([]byte("%PDF-1.4\nforeign PDF"))
	}))
	defer foreignServer.Close()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, foreignServer.URL+"/upload/certificate.pdf", http.StatusFound)
	}))
	defer server.Close()

	parser := NewAGCParser(server.URL, 5, "")
	item := models.ProductAgcAttrs{AGCCode: "4128659", Certificate: &models.ProductAgcItemCertificate{Src: "/upload/certificate.pdf"}}
	if err := parser.RetrieveItemCertificate(context.Background(), &item, t.TempDir()); err == nil || item.Certificate.FileName != "" {
		t.Fatalf("foreign redirect: error = %v, file = %q", err, item.Certificate.FileName)
	}
	if foreignRequests.Load() != 0 {
		t.Fatalf("foreign redirect sent %d HTTP requests", foreignRequests.Load())
	}
}

func TestRetrieveItemCertificateRejectsHTTPFailure(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "not available", http.StatusNotFound)
	}))
	defer server.Close()

	parser := NewAGCParser(server.URL, 5, "")
	item := models.ProductAgcAttrs{AGCCode: "4128659", Certificate: &models.ProductAgcItemCertificate{Src: "/upload/certificate.pdf"}}
	if err := parser.RetrieveItemCertificate(context.Background(), &item, t.TempDir()); err == nil || item.Certificate.FileName != "" {
		t.Fatalf("HTTP failure: error = %v, file = %q", err, item.Certificate.FileName)
	}
}
