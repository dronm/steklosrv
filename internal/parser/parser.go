package parser

import (
	"bytes"
	"compress/flate"
	"compress/gzip"
	"context"
	"crypto/md5"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/dronm/steklomarket/internal/models"
)

const (
	browserHeader         = "Mozilla/5.0 (X11; Ubuntu; Linux x86_64; rv:139.0) Gecko/20100101 Firefox/139.0"
	loggedMarker          = "Лаборатория Автостекла"
	maxAGCCertificateSize = 20 << 20
)

type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}

type keyedMutexEntry struct {
	mu   sync.Mutex
	refs int
}

type keyedMutex struct {
	mu      sync.Mutex
	entries map[string]*keyedMutexEntry
}

func (m *keyedMutex) Lock(key string) func() {
	m.mu.Lock()
	if m.entries == nil {
		m.entries = make(map[string]*keyedMutexEntry)
	}

	entry, ok := m.entries[key]
	if !ok {
		entry = &keyedMutexEntry{}
		m.entries[key] = entry
	}
	entry.refs++
	m.mu.Unlock()

	entry.mu.Lock()

	return func() {
		entry.mu.Unlock()

		m.mu.Lock()
		entry.refs--
		if entry.refs == 0 {
			delete(m.entries, key)
		}
		m.mu.Unlock()
	}
}

type ParserStat struct {
	downloadedItems atomic.Int32
	updatedItems    atomic.Int32
	downloadedPics  atomic.Int32
	mu              sync.Mutex
	startedAt       time.Time
	id              int
	errors          strings.Builder
}

func (p *ParserStat) Start(id int) {
	p.downloadedItems.Store(0)
	p.updatedItems.Store(0)
	p.downloadedPics.Store(0)
	p.mu.Lock()
	p.id = id
	p.errors.Reset()
	p.mu.Unlock()
}

func (p *ParserStat) AddError(err error) {
	if err == nil {
		return
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	if p.errors.Len() > 0 {
		p.errors.WriteByte('\n')
	}
	p.errors.WriteString(err.Error())
}

type AGCParser struct {
	Host           string
	SessID         string
	GuestID        string
	LastVisit      string
	Login          string
	httpClient     HTTPClient
	Stat           ParserStat
	imageFileLocks keyedMutex
}

func NewAGCParser(host string, requestTimeoutSec int, proxyURL string) *AGCParser {
	if len(host) > 0 && host[len(host)-1:] != "/" {
		host = host + "/"
	}
	var transport http.RoundTripper
	if proxyURL != "" {
		// this is for mitmproxy
		// for debugging
		pURL, _ := url.Parse(proxyURL)
		transport = &http.Transport{
			Proxy:           http.ProxyURL(pURL),
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		}
	}
	p := AGCParser{
		Host: host,
		httpClient: &http.Client{
			Transport: transport,
			Timeout:   time.Duration(requestTimeoutSec) * time.Second,
		},
	}
	return &p
}

func (p *AGCParser) RetrieveCatalogPage(ctx context.Context, pageNum int) ([]byte, error) {
	postf := ""
	if pageNum > 1 {
		postf = fmt.Sprintf("?PAGEN_1=%d", pageNum)
	}
	return p.RetrievePage(ctx, "catalog/"+postf)
}

// RetrieveProductInfo fetches extra data on product, like prices
func (p *AGCParser) RetrieveProductInfo(ctx context.Context, item *models.ProductAgcAttrs) ([]byte, error) {
	page := "api/GetPartnerProductInfo.php"

	if item.AGCCode == "" {
		return []byte{}, fmt.Errorf("item.AGCCode is not set")
	}
	if item.Href == "" {
		return []byte{}, fmt.Errorf("item.Href is not set")
	}

	formData := url.Values{}
	formData.Set("codes[0][id]", item.AGCCode)
	formData.Set("codes[0][amount]", "1")
	formData.Set("login", p.Login)
	formData.Set("stock_id", "6")

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.Host+page, bytes.NewBufferString(formData.Encode()))
	if err != nil {
		return []byte{}, fmt.Errorf("RetrieveProductInfo http.NewRequestWithContext: %w, host: %s", err, p.Host+page)
	}

	req.Header.Set("Referer", p.Host+item.Href)
	body, err := p.DoHTTPRequest(req, page, true) // api call
	if err != nil {
		return []byte{}, err
	}

	if bytes.Equal(body, []byte("empty params call")) {
		return nil, fmt.Errorf("RetrieveProductInfo content error for AGCCode: %s, page: %s, login: %s", item.AGCCode, item.Href, p.Login)
	}

	return body, nil
}

func (p *AGCParser) SetRequestHeaders(req *http.Request, isAPI bool) {
	req.Header.Set("User-Agent", browserHeader)
	req.Header.Set("Accept-Language", "ru-RU,ru;q=0.8,en-US;q=0.5,en;q=0.3")
	req.Header.Set("Accept-Encoding", "gzip, deflate")
	req.Header.Set("DNT", "1")
	req.Header.Set("Sec-GPC", "1")
	req.Header.Set("Connection", "keep-alive")
	req.Header.Set("Cookie",
		`PHPSESSID=`+p.SessID+`; BITRIX_SM_GUEST_ID=`+p.GuestID+`; BITRIX_SM_LAST_VISIT=`+p.LastVisit+`; BITRIX_CONVERSION_CONTEXT_s1=%7B%22ID%22%3A36%2C%22EXPIRE%22%3A1748984340%2C%22UNIQUE%22%3A%5B%22conversion_visit_day%22%5D%7D; BITRIX_SM_SOUND_LOGIN_PLAYED=Y`,
	)
	req.Header.Set("Upgrade-Insecure-Requests", "1")
	if isAPI {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded; charset=UTF-8")
		req.Header.Set("Sec-Fetch-Dest", "empty")
		req.Header.Set("Sec-Fetch-Mode", "cors")
		req.Header.Set("X-Requested-With", "XMLHttpRequest")
		req.Header.Set("Accept", "application/json, text/javascript, */*; q=0.01")
	} else {
		req.Header.Set("Referer", p.Host+"catalog/")
		req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
		req.Header.Set("Sec-Fetch-Dest", "document")
		req.Header.Set("Sec-Fetch-Mode", "navigate")
		req.Header.Set("Sec-Fetch-User", "?1")
		req.Header.Set("Priority", "u=0, i")
	}
	req.Header.Set("Sec-Fetch-Site", "same-origin")
}

func (p *AGCParser) DoHTTPRequest(req *http.Request, page string, isAPI bool) ([]byte, error) {
	p.SetRequestHeaders(req, isAPI)

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return []byte{}, fmt.Errorf("DoHTTPRequest client.Do: %w, host: %s", err, p.Host+page)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("DoHTTPRequest StatusCode: %d for query to %s", resp.StatusCode, page)
	}

	var reader io.ReadCloser
	switch resp.Header.Get("Content-Encoding") {
	case "gzip":
		reader, err = gzip.NewReader(resp.Body)
		if err != nil {
			return []byte{}, fmt.Errorf("gzip.NewReader: %w", err)
		}
		defer reader.Close()
	case "deflate":
		reader = flate.NewReader(resp.Body)
	default:
		reader = resp.Body
	}

	bodyBytes, err := io.ReadAll(reader)
	if err != nil {
		return []byte{}, fmt.Errorf("io.ReadAll: %w", err)
	}

	return bodyBytes, nil
}

func (p *AGCParser) resolvePageURL(page string) (*url.URL, *url.URL, error) {
	pageURL, err := url.Parse(page)
	if err != nil {
		return nil, nil, fmt.Errorf("parse page URL %q: %w", page, err)
	}
	if pageURL.Path != "" && !strings.HasSuffix(pageURL.Path, "/") {
		pageURL.Path += "/"
	}

	hostURL, err := url.Parse(p.Host)
	if err != nil {
		return nil, nil, fmt.Errorf("parse host URL %q: %w", p.Host, err)
	}

	return hostURL.ResolveReference(pageURL), pageURL, nil
}

// RetrievePage gets an arbitrary page.
func (p *AGCParser) RetrievePage(ctx context.Context, page string) ([]byte, error) {
	requestURL, pageURL, err := p.resolvePageURL(page)
	if err != nil {
		return nil, fmt.Errorf("RetrievePage: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("RetrievePage http.NewRequestWithContext: %w, host: %s", err, requestURL.String())
	}

	body, err := p.DoHTTPRequest(req, pageURL.String(), false)
	if err != nil {
		return nil, err
	}
	return body, nil
}

// RetrievePageStatus opens an authenticated AGC page and returns its HTTP status.
// The response body is discarded so the HTTP connection can be reused by workers.
func (p *AGCParser) RetrievePageStatus(ctx context.Context, page string) (int, error) {
	requestURL, _, err := p.resolvePageURL(page)
	if err != nil {
		return 0, fmt.Errorf("RetrievePageStatus: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL.String(), nil)
	if err != nil {
		return 0, fmt.Errorf("RetrievePageStatus http.NewRequestWithContext: %w, host: %s", err, requestURL.String())
	}
	p.SetRequestHeaders(req, false)

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("RetrievePageStatus client.Do: %w, url: %s", err, requestURL.String())
	}
	defer resp.Body.Close()

	if _, err := io.Copy(io.Discard, resp.Body); err != nil {
		slog.Warn(
			"AGCParser.RetrievePageStatus could not fully discard response body",
			"url", requestURL.String(),
			"statusCode", resp.StatusCode,
			"error", err,
		)
	}

	return resp.StatusCode, nil
}

// Auth authenticates on server with the given credentials.
func (p *AGCParser) Auth(ctx context.Context, login, password string) error {
	// simple main page call
	mainPageReq, err := http.NewRequestWithContext(ctx, http.MethodGet, p.Host, nil)
	if err != nil {
		return fmt.Errorf("http.NewRequestWithContext: %w, host: %s", err, p.Host)
	}
	mainPageReq.Header.Set("User-Agent", browserHeader)

	mainPageResp, err := p.httpClient.Do(mainPageReq)
	if err != nil {
		return fmt.Errorf("client.Do: %w, host: %s", err, p.Host)
	}
	defer mainPageResp.Body.Close()

	mainPageSessID := ""
	for _, c := range mainPageResp.Cookies() {
		switch c.Name {
		case "PHPSESSID":
			mainPageSessID = c.Value
		case "BITRIX_SM_GUEST_ID":
			p.GuestID = c.Value
		case "BITRIX_SM_LAST_VISIT":
			p.LastVisit = c.Value
		}
	}

	// auth request
	formData := url.Values{}
	formData.Set("login", login)
	formData.Set("password", password)
	formData.Set("form-name", "login-form")

	p.SessID = ""
	authReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.Host+"ajax/order.php", bytes.NewBufferString(formData.Encode()))
	if err != nil {
		return fmt.Errorf("http.NewRequestWithContext: %w", err)
	}

	authReq.Header.Set("User-Agent", browserHeader)
	authReq.Header.Set("Accept", "*/*")
	authReq.Header.Set("X-Requested-With", "XMLHttpRequest")
	authReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	authReq.Header.Set("PHPSESSID", mainPageSessID)
	authReq.Header.Set("BITRIX_SM_GUEST_ID", p.GuestID)
	authReq.Header.Set("BITRIX_SM_LAST_VISIT", p.LastVisit)

	authResp, err := p.httpClient.Do(authReq)
	if err != nil {
		return fmt.Errorf("login client.Do: %w", err)
	}
	defer authResp.Body.Close()

	for _, c := range authResp.Cookies() {
		if c.Name == "PHPSESSID" {
			p.SessID = c.Value
			break
		}
	}
	slog.Debug("AGCParser.Auth", "host", p.Host, "PHPSESSID", p.SessID)

	b, err := io.ReadAll(authResp.Body)
	if err != nil {
		return fmt.Errorf("login io.ReadAll: %w", err)
	}

	if !bytes.Equal(b, []byte("cat_redirect")) {
		return fmt.Errorf("body mark not found, body: %s", string(b))
	}

	p.Login = login // for GetPartnerProductInfo

	// logged
	slog.Info("AGCParser.Auth logged", "sessionID", p.SessID, "guestID", p.GuestID, "lastVisit", p.LastVisit)

	return nil
}

func (p *AGCParser) IsLogged(content []byte) bool {
	return bytes.Contains(content, []byte(loggedMarker))
}

// ParseCatalogPageCount retrieves max page value to start workers.
func (p *AGCParser) ParseCatalogPageCount(ctx context.Context, content []byte) (int, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(content))
	if err != nil {
		return 0, fmt.Errorf("ParseCatalogPageCount NewDocumentFromReader(): %w", err)
	}
	page := ""
	doc.Find(".bx-pagination-container li").Each(func(i int, s *goquery.Selection) {
		text := strings.TrimSpace(s.Find("span").Text())
		if text != "" {
			page = text
		}
	})
	pageNum, err := strconv.Atoi(page)
	if err != nil {
		return 0, fmt.Errorf("ParseCatalogPageCount: %v", err)
	}
	return pageNum, nil
}

// ParseCatalog parses given content with catalog page. Returns CatalogItem array.
func (p *AGCParser) ParseCatalog(ctx context.Context, content []byte) ([]models.ProductAgcAttrs, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(content))
	if err != nil {
		return nil, fmt.Errorf("ParseCatalog NewDocumentFromReader(): %w", err)
	}

	var items []models.ProductAgcAttrs

	doc.Find(`[data-entity="item"]`).Each(func(i int, s *goquery.Selection) {
		item := models.ProductAgcAttrs{
			EuroCode: strings.TrimSpace(s.Find(".product-item__code1").Text()),
			AGCCode:  strings.TrimSpace(s.Find(".product-item__code--agc").Text()),
			OESCode:  strings.TrimSpace(s.Find(".product-item__code--oes").Text()),
			Name:     strings.TrimSpace(s.Find(".product-item__name").Text()),
			Href:     strings.TrimSpace(s.Find(".product-item__name").AttrOr("href", "")),
			Status:   strings.TrimSpace(s.Find(".product-item__status").Text()),
		}
		if item.Href != "" && item.Href[:1] == "/" {
			// remove for consistency
			item.Href = item.Href[1:]
		}

		items = append(items, item)
	})

	return items, nil
}

// ParseItem parses content of one item dialog page, adds missimg parameters.
func (p *AGCParser) ParseItem(ctx context.Context, content []byte, item *models.ProductAgcAttrs) error {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(content))
	if err != nil {
		return fmt.Errorf("ParseItem NewDocumentFromReader(): %w", err)
	}
	item.Certificate = nil
	doc.Find(`[class="product-item-property"]`).Each(func(i int, s *goquery.Selection) {
		propName := strings.TrimSpace(s.Find(".product-item-property-header").Text())
		propVal := strings.TrimSpace(s.Find(".product-item-property-text").Text())
		switch propName {
		case "AGC":
			item.AGCCode = propVal
		case "Высота":
			item.Height = parsePropFloat(propName, propVal)
		case "Длина":
			item.Length = parsePropFloat(propName, propVal)
		case "Вес":
			item.Weight = parsePropFloat(propName, propVal)
		case "Производитель":
			item.Producer = propVal
		case "OES":
			item.OESCode = propVal
		case "Опции":
			vals := strings.Split(propVal, "/")
			item.Options = vals
		case "Тип":
			item.ProductType = propVal
		case "Технические данные":
			if propVal != "" {
				item.TechData = &propVal
			}
		case "Калибровка":
			if propVal != "" {
				item.Calibration = &propVal
			}
		case "Цвет":
			item.Color = propVal
		case "Сертификат":
			link := s.Find(".product-item-property-text a[href]").First()
			href := strings.TrimSpace(link.AttrOr("href", ""))
			if href != "" {
				item.Certificate = &models.ProductAgcItemCertificate{
					Number: strings.TrimSpace(link.Text()),
					Src:    href,
				}
			}
		}
	})

	item.Stock = make(map[string]int)

	// stock
	doc.Find(".stock-info__item").Each(func(i int, s *goquery.Selection) {
		warehouse := getDirectText(s.Find(".stock-item__name").First())
		stat := s.Find(".stock-item__status").First()
		if stat.HasClass("stock-item__status--null") {
			item.Stock[warehouse] = 0
		} else if stat.HasClass("stock-item__status--one") {
			item.Stock[warehouse] = 1
		} else if stat.HasClass("stock-item__status--mnogo") {
			item.Stock[warehouse] = 2
		} else {
			slog.Warn("AGCParser.ParseItem() unknown status", "EuroCode", item.EuroCode)
		}
		// fmt.Println("warehouse:", warehouse, "stat:", stat)
	})

	// vehicles
	doc.Find(".vehicles-table__item").Each(func(i int, s *goquery.Selection) {
		// Skip the header row
		if s.HasClass("vehicles-table__item--header") {
			return
		}

		columns := s.Find("div")
		if columns.Length() >= 3 {
			brand := strings.TrimSpace(columns.Eq(0).Text())
			model := strings.TrimSpace(columns.Eq(1).Text())
			yearBody := strings.TrimSpace(columns.Eq(2).Text())

			item.Vehicles = append(item.Vehicles, models.ProductAgcItemVehicle{Brand: brand, Model: model, YearBodyType: yearBody})
		}
	})

	// images
	doc.Find(`a[data-fancybox="detail-photos"]`).Each(func(i int, s *goquery.Selection) {
		img := s.Find("img")
		src, _ := img.Attr("src")
		alt, _ := img.Attr("alt")
		// remove slash for consistancy
		if len(src) > 1 && src[:1] == "/" {
			src = src[1:]
		}
		item.Images = append(item.Images, models.ProductAgcItemImage{Src: src, Alt: alt})
		// fmt.Printf("Image %d: src=%s, alt=%s\n", i, src, alt)
	})

	return nil
}

// SiteAPIProductInfo from site ajax request
type SiteAPIProductInfo struct {
	Status  string            `json:"status"`
	Data    map[string]string `json:"data"`
	Message string            `json:"message"`
	Stock   string            `json:"stock"`
}

// ParseProductInfo adds prices to the structure. It uses API as the site does.
func (p *AGCParser) ParseProductInfo(ctx context.Context, content []byte, item *models.ProductAgcAttrs) error {
	if item.AGCCode == "" {
		return fmt.Errorf("ParseProductInfo item.AGCCode is not set")
	}
	if bytes.Equal(content, []byte("empty params call")) {
		return fmt.Errorf("ParseProductInfo content error")
	}

	if bytes.Contains(content, []byte(`"data":[]`)) {
		// skeep
		return nil
	}

	var prodInfo SiteAPIProductInfo
	if err := json.Unmarshal(content, &prodInfo); err != nil {
		return fmt.Errorf("ParseProductInfo json.Unmarshal: %v, conent: %s", err, string(content))
	}
	data, ok := prodInfo.Data[item.AGCCode]
	if !ok {
		return fmt.Errorf("ParseProductInfo SiteAPIProductInfo does not contain data[productID]")
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(data))
	if err != nil {
		return fmt.Errorf("ParseProductInfo NewDocumentFromReader(): %w", err)
	}
	priceBaseStr := trimTrailingNonDigits(strings.TrimSpace(doc.Find(".price__base").First().Text()))
	priceBasePtr := parsePropFloat("BasePrice", priceBaseStr)
	if priceBasePtr != nil {
		item.PriceBase = *priceBasePtr
	}
	priceDiv := doc.Find("div.price__partner").First()
	priceParterStr, exists := priceDiv.Attr("data-price")
	if exists {
		priceParterPtr := parsePropFloat("PartnerPrice", priceParterStr)
		if priceParterPtr != nil {
			item.PricePartner = *priceParterPtr
		}
	}

	return nil
}

func (p *AGCParser) RetrieveItemImages(ctx context.Context, item *models.ProductAgcAttrs, dir string) error {
	if item.AGCCode == "" {
		return fmt.Errorf("RetrieveItemImages: AGCCode is required")
	}
	if dir == "" {
		return fmt.Errorf("RetrieveItemImages: image directory is required")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("RetrieveItemImages: create image directory %q: %w", dir, err)
	}

	var imageErrors []error

	for i := range item.Images {
		// A previous parser attempt may have recorded a path without a usable file.
		// Only expose a file name after this attempt confirms the file is ready.
		item.Images[i].FileName = ""
		if ctx.Err() != nil {
			return errors.Join(append(imageErrors, ctx.Err())...)
		}
		if item.Images[i].Src == "" {
			continue
		}

		fileName, err := agcImageFileName(dir, item.Images[i].Src)
		if err != nil {
			imageErrors = append(imageErrors, fmt.Errorf(
				"RetrieveItemImages: resolve image %d for AGC product %q: %w",
				i,
				item.AGCCode,
				err,
			))
			continue
		}
		unlock := p.imageFileLocks.Lock(fileName)
		downloaded, err := p.retrieveItemImage(ctx, item.Images[i].Src, fileName)
		unlock()
		if err != nil {
			imageErrors = append(imageErrors, fmt.Errorf(
				"RetrieveItemImages: download image %d for AGC product %q: %w",
				i,
				item.AGCCode,
				err,
			))
			continue
		}
		item.Images[i].FileName = fileName
		if downloaded {
			p.Stat.downloadedPics.Add(1)
		}
	}

	return errors.Join(imageErrors...)
}

// RetrieveItemCertificate downloads the linked PDF separately from product pictures.
// The source and certificate number remain in attrs even if the download fails.
func (p *AGCParser) RetrieveItemCertificate(ctx context.Context, item *models.ProductAgcAttrs, dir string) error {
	if item == nil || item.Certificate == nil || item.Certificate.Src == "" {
		return nil
	}
	item.Certificate.FileName = ""
	if item.AGCCode == "" {
		return fmt.Errorf("RetrieveItemCertificate: AGCCode is required")
	}
	if dir == "" {
		return fmt.Errorf("RetrieveItemCertificate: certificate directory is required")
	}

	certificateURL, err := p.resolveCertificateURL(item.Certificate.Src)
	if err != nil {
		return fmt.Errorf("RetrieveItemCertificate: AGC product %q: %w", item.AGCCode, err)
	}

	hash := sha256.Sum256([]byte(certificateURL.String()))
	fileName := filepath.Join(dir, hex.EncodeToString(hash[:])+".pdf")
	unlock := p.imageFileLocks.Lock(fileName)
	defer unlock()

	usable, err := usablePDFFile(fileName)
	if err != nil {
		return fmt.Errorf("RetrieveItemCertificate: inspect target file %q: %w", fileName, err)
	}
	if !usable {
		if err := p.downloadCertificate(ctx, certificateURL, fileName); err != nil {
			return fmt.Errorf("RetrieveItemCertificate: AGC product %q: %w", item.AGCCode, err)
		}
	}

	item.Certificate.FileName = fileName
	return nil
}

func (p *AGCParser) resolveCertificateURL(src string) (*url.URL, error) {
	baseURL, err := url.Parse(p.Host)
	if err != nil || baseURL.Host == "" || (baseURL.Scheme != "https" && baseURL.Scheme != "http") {
		return nil, fmt.Errorf("invalid AGC host %q", p.Host)
	}
	linkURL, err := url.Parse(src)
	if err != nil {
		return nil, fmt.Errorf("parse certificate URL %q: %w", src, err)
	}
	if linkURL.User != nil {
		return nil, fmt.Errorf("certificate URL contains user information")
	}
	certificateURL := baseURL.ResolveReference(linkURL)
	if !sameAGCOrigin(baseURL, certificateURL) || !strings.HasPrefix(path.Clean(certificateURL.Path), "/upload/") {
		return nil, fmt.Errorf("certificate URL must be under /upload/ on the AGC host: %q", src)
	}
	certificateURL.Fragment = ""
	return certificateURL, nil
}

func sameAGCOrigin(baseURL, candidate *url.URL) bool {
	return baseURL.Scheme == candidate.Scheme && strings.EqualFold(baseURL.Host, candidate.Host)
}

func (p *AGCParser) downloadCertificate(ctx context.Context, certificateURL *url.URL, fileName string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, certificateURL.String(), nil)
	if err != nil {
		return fmt.Errorf("create certificate request: %w", err)
	}
	p.SetRequestHeaders(req, false)
	req.Header.Set("Accept", "application/pdf")
	req.Header.Set("Accept-Encoding", "identity")

	client := p.httpClient
	if httpClient, ok := client.(*http.Client); ok {
		copy := *httpClient
		copy.CheckRedirect = func(redirect *http.Request, via []*http.Request) error {
			if redirect.URL.User != nil || !sameAGCOrigin(certificateURL, redirect.URL) || !strings.HasPrefix(path.Clean(redirect.URL.Path), "/upload/") {
				return fmt.Errorf("certificate redirect left AGC /upload/ path")
			}
			if len(via) >= 10 {
				return fmt.Errorf("too many certificate redirects")
			}
			return nil
		}
		client = &copy
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("download certificate: %w", err)
	}
	defer resp.Body.Close()

	if resp.Request == nil || !sameAGCOrigin(certificateURL, resp.Request.URL) || !strings.HasPrefix(path.Clean(resp.Request.URL.Path), "/upload/") {
		return fmt.Errorf("certificate redirect left AGC /upload/ path")
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("certificate download returned HTTP %d", resp.StatusCode)
	}
	var reader io.Reader = resp.Body
	switch strings.ToLower(strings.TrimSpace(resp.Header.Get("Content-Encoding"))) {
	case "", "identity":
	case "gzip":
		gzipReader, err := gzip.NewReader(resp.Body)
		if err != nil {
			return fmt.Errorf("decompress certificate: %w", err)
		}
		defer gzipReader.Close()
		reader = gzipReader
	case "deflate":
		deflateReader := flate.NewReader(resp.Body)
		defer deflateReader.Close()
		reader = deflateReader
	default:
		return fmt.Errorf("unsupported certificate encoding %q", resp.Header.Get("Content-Encoding"))
	}
	content, err := io.ReadAll(io.LimitReader(reader, maxAGCCertificateSize+1))
	if err != nil {
		return fmt.Errorf("read certificate: %w", err)
	}
	if len(content) > maxAGCCertificateSize {
		return fmt.Errorf("certificate exceeds %d bytes", maxAGCCertificateSize)
	}
	if !bytes.HasPrefix(content, []byte("%PDF-")) {
		return fmt.Errorf("certificate response is not a PDF")
	}
	if err := writeFileAtomic(fileName, content, 0o644); err != nil {
		return fmt.Errorf("save certificate: %w", err)
	}
	return nil
}

func usablePDFFile(fileName string) (bool, error) {
	usable, err := usableRegularFile(fileName)
	if err != nil || !usable {
		return usable, err
	}
	file, err := os.Open(fileName)
	if err != nil {
		return false, err
	}
	defer file.Close()
	header := make([]byte, len("%PDF-"))
	if _, err := io.ReadFull(file, header); err != nil {
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			return false, nil
		}
		return false, err
	}
	return bytes.Equal(header, []byte("%PDF-")), nil
}

func (p *AGCParser) retrieveItemImage(ctx context.Context, src string, fileName string) (bool, error) {
	exists, err := usableRegularFile(fileName)
	if err != nil {
		return false, fmt.Errorf("inspect target file %q: %w", fileName, err)
	}
	if exists {
		return false, nil
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.Host+src, nil)
	if err != nil {
		return false, fmt.Errorf("create request for %q: %w", p.Host+src, err)
	}

	imgData, err := p.DoHTTPRequest(req, src, false)
	if err != nil {
		return false, err
	}
	if len(imgData) == 0 {
		return false, fmt.Errorf("downloaded image is empty")
	}

	if err := writeFileAtomic(fileName, imgData, 0o644); err != nil {
		return false, fmt.Errorf("write image file %q: %w", fileName, err)
	}

	return true, nil
}

func agcImageFileName(dir string, src string) (string, error) {
	parsedURL, err := url.Parse(src)
	if err != nil {
		return "", fmt.Errorf("parse source URL %q: %w", src, err)
	}

	ext := filepath.Ext(parsedURL.Path)
	imgHashBytes := md5.Sum([]byte(src))
	imgHash := hex.EncodeToString(imgHashBytes[:])

	return filepath.Join(dir, imgHash+ext), nil
}

func usableRegularFile(fileName string) (bool, error) {
	info, err := os.Stat(fileName)
	if err == nil {
		if !info.Mode().IsRegular() {
			return false, fmt.Errorf("path exists but is not a regular file")
		}
		return info.Size() > 0, nil
	}
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}

	return false, err
}

func writeFileAtomic(fileName string, data []byte, perm fs.FileMode) error {
	dir := filepath.Dir(fileName)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create target directory: %w", err)
	}

	tempFile, err := os.CreateTemp(dir, "."+filepath.Base(fileName)+".tmp-*")
	if err != nil {
		return fmt.Errorf("create temporary file: %w", err)
	}
	tempName := tempFile.Name()
	tempClosed := false
	defer func() {
		if !tempClosed {
			_ = tempFile.Close()
		}
		if removeErr := os.Remove(tempName); removeErr != nil && !errors.Is(removeErr, fs.ErrNotExist) {
			slog.Warn("parser.writeFileAtomic failed to remove temporary file", "file", tempName, "error", removeErr)
		}
	}()

	if _, err := tempFile.Write(data); err != nil {
		return fmt.Errorf("write temporary file: %w", err)
	}
	if err := tempFile.Sync(); err != nil {
		return fmt.Errorf("sync temporary file: %w", err)
	}
	if err := tempFile.Chmod(perm); err != nil {
		return fmt.Errorf("change temporary file permissions: %w", err)
	}
	if err := tempFile.Close(); err != nil {
		return fmt.Errorf("close temporary file before rename: %w", err)
	}
	tempClosed = true
	if err := os.Rename(tempName, fileName); err != nil {
		return fmt.Errorf("rename temporary file: %w", err)
	}

	return nil
}
