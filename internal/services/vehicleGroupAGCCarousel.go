package services

import (
	"compress/flate"
	"compress/gzip"
	"context"
	"crypto/md5"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/dronm/ds/v4"
	"github.com/dronm/session"
	"github.com/dronm/steklomarket/internal/apperrors"
	"github.com/dronm/steklomarket/internal/config"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/steklomarket/internal/parser"
	"github.com/dronm/webapp"
)

// Carousels belong to a vehicle group and an AGC source code. Source images
// are copied to media_assets, independent of product bindings and parser files.
type VehicleGroupAGCCarouselService struct {
	DB         ds.Provider
	Session    session.Session
	AGC        config.AGC
	Assets     *MediaAssetService
	Watermarks agcCarouselWatermarkProcessor
}

func RegisterVehicleGroupAGCCarouselService(images config.ProductImagesConfig, agc config.AGC) {
	webapp.MustRegisterService("VehicleGroupAGCCarousel", &VehicleGroupAGCCarouselService{}, func(ctx webapp.ServiceContext) any {
		return &VehicleGroupAGCCarouselService{
			DB: ctx.DB, Session: ctx.Session, AGC: agc,
			Assets: &MediaAssetService{DB: ctx.DB, Session: ctx.Session, QueryID: ctx.QueryID, Config: images},
		}
	})
}

func (s *VehicleGroupAGCCarouselService) ready() error {
	if s.Session == nil {
		return apperrors.SessionRequired()
	}
	if s.DB == nil || s.Assets == nil {
		return webapp.Internal("AGC carousel service is not initialized", nil)
	}
	return nil
}

func (s *VehicleGroupAGCCarouselService) Detail(ctx context.Context, groupID int) (*models.VehicleGroupAGCCarousel, error) {
	if err := s.ready(); err != nil {
		return nil, err
	}
	if groupID <= 0 {
		return nil, webapp.BadRequest("vehicle group id is required", nil)
	}
	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, fmt.Errorf("get AGC carousel connection: %w", err)
	}
	defer s.DB.Release(poolConn, connID)
	conn := poolConn.Conn()
	state := &models.VehicleGroupAGCCarousel{VehicleGroupID: groupID, Carousels: make([]models.VehicleGroupAGCCarouselArticle, 0)}
	if err := conn.QueryRow(ctx, `
		SELECT COALESCE(settings.selected_carousel_id, 0)
		FROM public.vehicle_groups AS group_row
		LEFT JOIN public.vehicle_group_photo_settings AS settings ON settings.vehicle_group_id = group_row.id
		WHERE group_row.id = $1
	`, groupID).Scan(&state.SelectedCarouselID); err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("vehicle group not found", map[string]any{"id": groupID})
		}
		return nil, fmt.Errorf("load AGC carousel selection: %w", err)
	}
	rows, err := conn.Query(ctx, `
		SELECT carousel.id, COALESCE(product.id, 0), carousel.article, carousel.agc_code
		FROM public.vehicle_group_agc_carousels AS carousel
		LEFT JOIN public.products AS product
			ON product.product_source = 'agc_catalogue'
			AND product.product_source_code = carousel.agc_code
		WHERE carousel.vehicle_group_id = $1
		ORDER BY carousel.article, carousel.id
	`, groupID)
	if err != nil {
		return nil, fmt.Errorf("load AGC carousel bindings: %w", err)
	}
	indices := make(map[int64]int)
	for rows.Next() {
		var carousel models.VehicleGroupAGCCarouselArticle
		if err := rows.Scan(&carousel.ID, &carousel.ProductID, &carousel.Article, &carousel.AGCCode); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan AGC carousel article: %w", err)
		}
		carousel.Items = make([]models.VehicleGroupAGCCarouselItem, 0)
		indices[carousel.ID] = len(state.Carousels)
		state.Carousels = append(state.Carousels, carousel)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("read AGC carousel articles: %w", err)
	}
	rows.Close()
	rows, err = conn.Query(ctx, `
		SELECT item.carousel_id, item.id, item.position, item.media_asset_id,
			item.meaning_code, item.meaning_source, item.source_index, item.source_url,
			asset.stored_path, COALESCE(NULLIF(asset.preview_path, ''), asset.stored_path),
			item.original_media_asset_id, original.stored_path,
			COALESCE(item.watermark_removed_media_asset_id, ''), COALESCE(cleaned.stored_path, '')
		FROM public.vehicle_group_agc_carousel_items AS item
		JOIN public.vehicle_group_agc_carousels AS carousel ON carousel.id = item.carousel_id
		JOIN public.media_assets AS asset ON asset.id = item.media_asset_id
		JOIN public.media_assets AS original ON original.id = item.original_media_asset_id
		LEFT JOIN public.media_assets AS cleaned ON cleaned.id = item.watermark_removed_media_asset_id
		WHERE carousel.vehicle_group_id = $1
		ORDER BY item.carousel_id, item.position
	`, groupID)
	if err != nil {
		return nil, fmt.Errorf("load AGC carousel items: %w", err)
	}
	for rows.Next() {
		var item models.VehicleGroupAGCCarouselItem
		var carouselID int64
		var storedPath, previewPath, originalPath, cleanedPath string
		if err := rows.Scan(&carouselID, &item.ID, &item.Position, &item.MediaAssetID, &item.MeaningCode,
			&item.MeaningSource, &item.SourceIndex, &item.SourceURL, &storedPath, &previewPath,
			&item.OriginalMediaAssetID, &originalPath, &item.WatermarkRemovedMediaAssetID, &cleanedPath); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan AGC carousel item: %w", err)
		}
		item.ImageURL = s.Assets.publicURL(storedPath)
		item.PreviewURL = s.Assets.publicURL(previewPath)
		item.OriginalImageURL = s.Assets.publicURL(originalPath)
		if cleanedPath != "" {
			item.WatermarkRemovedImageURL = s.Assets.publicURL(cleanedPath)
		}
		item.HasWatermarkRemovedImage = item.WatermarkRemovedMediaAssetID != ""
		item.WatermarksRemoved = item.HasWatermarkRemovedImage && item.MediaAssetID == item.WatermarkRemovedMediaAssetID
		if index, ok := indices[carouselID]; ok {
			state.Carousels[index].Items = append(state.Carousels[index].Items, item)
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("read AGC carousel items: %w", err)
	}
	rows.Close()
	return state, nil
}

type agcCarouselSource struct {
	ProductID int
	Article   string
	AGCCode   string
	Images    []models.ProductAgcItemImage
	Features  map[string]bool
	Moulding  bool
}

var (
	errAGCPhotoTooLarge = errors.New("AGC photo exceeds the media size limit")
	errAGCPhotoInvalid  = errors.New("AGC photo is not a supported image")
	errAGCPhotoRedirect = errors.New("AGC photo redirects outside its origin")
)

type agcPhotoHTTPStatus int

func (status agcPhotoHTTPStatus) Error() string {
	return fmt.Sprintf("AGC photo returned HTTP %d", status)
}

func agcPhotoDownloadMessage(index int, err error) string {
	switch {
	case errors.Is(err, errAGCPhotoTooLarge):
		return fmt.Sprintf("AGC photo %d exceeds the media size limit", index)
	case errors.Is(err, errAGCPhotoInvalid):
		return fmt.Sprintf("AGC photo %d is not a supported image", index)
	case errors.Is(err, errAGCPhotoRedirect):
		return fmt.Sprintf("AGC photo %d redirected outside AGC", index)
	default:
		var status agcPhotoHTTPStatus
		if errors.As(err, &status) {
			return fmt.Sprintf("AGC photo %d returned HTTP %d", index, status)
		}
		return fmt.Sprintf("Could not download AGC photo %d", index)
	}
}

func (s *VehicleGroupAGCCarouselService) importSource(ctx context.Context, article string) (agcCarouselSource, error) {
	var source agcCarouselSource
	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return source, fmt.Errorf("get AGC article connection: %w", err)
	}
	defer s.DB.Release(poolConn, connID)
	rows, err := poolConn.Conn().Query(ctx, `
		SELECT agc.agc_code, COALESCE(product.id, 0),
			COALESCE(NULLIF(btrim(product.article_num), ''), agc.agc_code),
			COALESCE(agc.attrs->'image', '[]'::jsonb),
			COALESCE(product.features, '[]'::jsonb),
			EXISTS (
				SELECT 1 FROM public.product_feature_parameter_values AS value
				JOIN public.glass_feature_parameter_values AS catalogue ON catalogue.id = value.catalogue_value_id
				WHERE value.product_id = product.id AND value.parameter_code = 'moulding_type'
					AND catalogue.code <> 'unknown'
			)
		FROM public.products_agc AS agc
		LEFT JOIN public.products AS product
			ON product.product_source = 'agc_catalogue'
			AND product.product_source_code = agc.agc_code
		WHERE agc.agc_code = $1 OR (
			product.article_num = $1
			AND NOT EXISTS (SELECT 1 FROM public.products_agc WHERE agc_code = $1)
		)
		ORDER BY agc.agc_code
		LIMIT 2
	`, article)
	if err != nil {
		return source, fmt.Errorf("find AGC article: %w", err)
	}
	defer rows.Close()
	var count int
	for rows.Next() {
		count++
		if count > 1 {
			return source, webapp.BadRequest("article matches multiple AGC products; use an AGC code", map[string]any{"article": article})
		}
		var imagesRaw, featuresRaw []byte
		if err := rows.Scan(&source.AGCCode, &source.ProductID, &source.Article, &imagesRaw, &featuresRaw, &source.Moulding); err != nil {
			return source, fmt.Errorf("scan AGC article: %w", err)
		}
		if err := json.Unmarshal(imagesRaw, &source.Images); err != nil {
			return source, fmt.Errorf("decode AGC images: %w", err)
		}
		source.Features, err = decodeProductOfferFeatures(featuresRaw)
		if err != nil {
			return source, fmt.Errorf("decode effective product features: %w", err)
		}
	}
	if err := rows.Err(); err != nil {
		return source, fmt.Errorf("read AGC article: %w", err)
	}
	if count == 0 {
		return source, webapp.NotFound("AGC article not found", map[string]any{"article": article})
	}
	if len(source.Images) == 0 {
		return source, webapp.BadRequest("AGC article has no photos", map[string]any{"article": article})
	}
	if len(source.Images) > 10 {
		source.Images = source.Images[:10]
	}
	return source, nil
}

func agcCarouselMeanings(features map[string]bool, moulding bool, photoCount int) []string {
	candidates := []string{"F", "R", "O"}
	if features["antenna"] || features["era_glonass_antenna"] || features["gps_antenna"] || features["tv_antenna"] {
		candidates = append(candidates, "A")
	}
	if features["camera_heat"] {
		candidates = append(candidates, "OK")
	}
	if features["wiper_heat"] {
		candidates = append(candidates, "OSH")
	}
	if features["full_heat_wire"] || features["full_heat_film"] {
		candidates = append(candidates, "PO1", "PO2")
	}
	if moulding {
		candidates = append(candidates, "M1", "M2", "M3")
	}
	if photoCount > 10 {
		photoCount = 10
	}
	result := make([]string, photoCount)
	copy(result, candidates)
	// F1/F2 need evidence of other fittings, which the parsed model cannot reliably supply.
	return result
}

type agcCarouselStored struct {
	ID                int64
	Position          int
	AssetID           string
	Meaning           string
	MeaningSource     string
	SourceIndex       int
	SourceURL         string
	OriginalAssetID   string
	CleanedAssetID    string
	OriginalChecksum  string
	WatermarkRevision int64
}

func orderAGCCarouselSources(images []models.ProductAgcItemImage, old []agcCarouselStored, defaults []string) []agcCarouselStored {
	previous := make(map[string][]agcCarouselStored, len(old))
	for _, item := range old {
		previous[item.SourceURL] = append(previous[item.SourceURL], item)
	}
	for key := range previous {
		sort.Slice(previous[key], func(i, j int) bool { return previous[key][i].SourceIndex < previous[key][j].SourceIndex })
	}
	items := make([]agcCarouselStored, 0, len(images))
	for i, image := range images {
		item := agcCarouselStored{SourceIndex: i + 1, SourceURL: image.Src, Meaning: defaults[i], MeaningSource: "automatic"}
		if matches := previous[image.Src]; len(matches) != 0 {
			matched := matches[0]
			item.ID, item.AssetID, item.Position = matched.ID, matched.AssetID, matched.Position
			item.OriginalAssetID, item.CleanedAssetID = matched.OriginalAssetID, matched.CleanedAssetID
			item.OriginalChecksum, item.WatermarkRevision = matched.OriginalChecksum, matched.WatermarkRevision
			if matches[0].MeaningSource == "manual" {
				item.Meaning, item.MeaningSource = matches[0].Meaning, "manual"
			}
			previous[image.Src] = matches[1:]
		}
		items = append(items, item)
	}
	// Retain exact manually chosen box numbers, including empty boxes. Newly
	// imported images occupy the first unoccupied boxes in AGC source order.
	occupied := make(map[int]bool, len(items))
	for i := range items {
		if items[i].Position >= 1 && items[i].Position <= 10 && !occupied[items[i].Position] {
			occupied[items[i].Position] = true
		} else {
			items[i].Position = 0
		}
	}
	for i := range items {
		if items[i].Position != 0 {
			continue
		}
		for position := 1; position <= 10; position++ {
			if !occupied[position] {
				items[i].Position = position
				occupied[position] = true
				break
			}
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Position < items[j].Position })
	used := make(map[string]bool)
	for i := range items {
		if items[i].MeaningSource == "manual" && items[i].Meaning != "" {
			used[items[i].Meaning] = true
		}
	}
	for i := range items {
		if items[i].MeaningSource == "manual" || items[i].Meaning == "" {
			continue
		}
		if used[items[i].Meaning] {
			items[i].Meaning = ""
		} else {
			used[items[i].Meaning] = true
		}
	}
	return items
}

func (s *VehicleGroupAGCCarouselService) safeAGCImage(fileName string) (string, error) {
	if s.AGC.ImageDir == "" || fileName == "" {
		return "", webapp.BadRequest("AGC image has not been downloaded", nil)
	}
	root, err := filepath.Abs(s.AGC.ImageDir)
	if err != nil {
		return "", err
	}
	file, err := filepath.Abs(fileName)
	if err != nil {
		return "", err
	}
	if !pathInside(root, file) {
		return "", webapp.BadRequest("AGC image is outside configured image directory", nil)
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return "", fmt.Errorf("inspect AGC image directory: %w", err)
	}
	file, err = filepath.EvalSymlinks(file)
	if err != nil {
		return "", webapp.BadRequest("AGC image file is unavailable", nil)
	}
	if !pathInside(root, file) {
		return "", webapp.BadRequest("AGC image leaves configured image directory", nil)
	}
	info, err := os.Stat(file)
	if err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
		return "", webapp.BadRequest("AGC image file is unavailable", nil)
	}
	return file, nil
}

// The path in attrs.image.file_name describes the parser's filesystem at the
// time of the scrape. Derive the cache path from the source URL on this server.
func agcCarouselImageSource(src, root string) (string, string, error) {
	if src == "" || strings.HasPrefix(src, "//") {
		return "", "", fmt.Errorf("image source must be a path on the AGC site")
	}
	u, err := url.Parse(src)
	if err != nil || u.IsAbs() || u.Host != "" || u.User != nil || u.Opaque != "" || u.Fragment != "" {
		return "", "", fmt.Errorf("image source must be a path on the AGC site")
	}
	imagePath := strings.TrimPrefix(u.Path, "/")
	if imagePath == "" || strings.HasPrefix(imagePath, "/") || (strings.ContainsRune(imagePath, '\\') || strings.IndexByte(imagePath, 0) >= 0) {
		return "", "", fmt.Errorf("image source path is invalid")
	}
	for _, segment := range strings.Split(imagePath, "/") {
		if segment == "" || segment == "." || segment == ".." {
			return "", "", fmt.Errorf("image source path is invalid")
		}
	}
	// ParseItem normally removes one leading slash. Normalize older rows in
	// the same way so the parser and this importer use the same cache key.
	normalized := strings.TrimPrefix(src, "/")
	hash := md5.Sum([]byte(normalized))
	fileName := filepath.Join(root, fmt.Sprintf("%x%s", hash, filepath.Ext(u.Path)))
	if !pathInside(root, fileName) {
		return "", "", fmt.Errorf("image cache path is outside configured directory")
	}
	return normalized, fileName, nil
}

func (s *VehicleGroupAGCCarouselService) resolveAGCImages(ctx context.Context, source agcCarouselSource, article string) ([]string, error) {
	if s.AGC.ImageDir == "" {
		return nil, webapp.Internal("AGC image directory is not configured", nil)
	}
	root, err := filepath.Abs(s.AGC.ImageDir)
	if err != nil {
		return nil, fmt.Errorf("resolve AGC image directory: %w", err)
	}
	type pendingImage struct {
		index int
		src   string
	}
	paths := make([]string, len(source.Images))
	sources := make([]string, len(source.Images))
	for i, image := range source.Images {
		sources[i], paths[i], err = agcCarouselImageSource(image.Src, root)
		if err != nil {
			return nil, webapp.BadRequest(fmt.Sprintf("AGC photo %d has an invalid source URL", i+1), map[string]any{
				"article": article, "image_number": i + 1, "reason": err.Error(),
			})
		}
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, fmt.Errorf("create AGC image directory: %w", err)
	}
	pending := make([]pendingImage, 0, len(paths))
	for i, fileName := range paths {
		info, err := os.Lstat(fileName)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, webapp.BadRequest(fmt.Sprintf("AGC photo %d cache could not be inspected", i+1), map[string]any{
				"article": article, "image_number": i + 1,
			})
		}
		if err == nil {
			if !info.Mode().IsRegular() {
				return nil, webapp.BadRequest(fmt.Sprintf("AGC photo %d cache contains an unsafe file", i+1), map[string]any{
					"article": article, "image_number": i + 1,
				})
			}
			if info.Size() > 0 {
				resolved, safeErr := s.safeAGCImage(fileName)
				if safeErr != nil {
					return nil, webapp.BadRequest(fmt.Sprintf("AGC photo %d cache is outside its configured directory", i+1), map[string]any{
						"article": article, "image_number": i + 1,
					})
				}
				if _, validationErr := s.validateAGCCarouselImage(resolved); validationErr == nil {
					paths[i] = resolved
					continue
				}
				// A previous parser run may have cached an HTTP 200 login page.
				if err := os.Remove(resolved); err != nil {
					return nil, fmt.Errorf("remove invalid AGC image %d: %w", i+1, err)
				}
			}
		}
		pending = append(pending, pendingImage{index: i, src: sources[i]})
	}
	if len(pending) == 0 {
		return paths, nil
	}
	if s.AGC.URL == "" || s.AGC.ReqTimeoutSec <= 0 {
		return nil, webapp.Internal("AGC photo download is not configured", map[string]any{
			"article": article, "image_number": pending[0].index + 1,
		})
	}
	p := parser.NewAGCParser(s.AGC.URL, s.AGC.ReqTimeoutSec, "")
	if err := p.Auth(ctx, s.AGC.Login, s.AGC.Password); err != nil {
		return nil, webapp.BadRequest(fmt.Sprintf("Could not authenticate with AGC to download photo %d", pending[0].index+1), map[string]any{
			"article": article, "image_number": pending[0].index + 1,
		})
	}
	for _, image := range pending {
		if err := s.downloadAGCCarouselImage(ctx, p, image.src, paths[image.index]); err != nil {
			return nil, webapp.BadRequest(agcPhotoDownloadMessage(image.index+1, err), map[string]any{
				"article": article, "image_number": image.index + 1, "stage": "download",
			})
		}
		resolved, err := s.safeAGCImage(paths[image.index])
		if err != nil {
			return nil, webapp.BadRequest(fmt.Sprintf("Downloaded AGC photo %d is unavailable", image.index+1), map[string]any{
				"article": article, "image_number": image.index + 1, "stage": "verify",
			})
		}
		if _, err := s.validateAGCCarouselImage(resolved); err != nil {
			_ = os.Remove(resolved)
			return nil, webapp.BadRequest(fmt.Sprintf("AGC photo %d is not a supported image", image.index+1), map[string]any{
				"article": article, "image_number": image.index + 1, "stage": "verify",
			})
		}
		paths[image.index] = resolved
	}
	return paths, nil
}

// Use the parser's AGC session without its unbounded, redirect-following image
// downloader. Decode and check size/MIME before atomically publishing the cache.
func (s *VehicleGroupAGCCarouselService) downloadAGCCarouselImage(
	ctx context.Context, p *parser.AGCParser, src, target string,
) error {
	origin, err := url.Parse(p.Host)
	if err != nil || origin.Scheme == "" || origin.Host == "" {
		return fmt.Errorf("invalid AGC image host")
	}
	requestURL, err := url.Parse(p.Host + src)
	if err != nil || !sameAGCCarouselOrigin(origin, requestURL) {
		return fmt.Errorf("AGC image URL has a different origin")
	}
	client := &http.Client{
		Timeout: time.Duration(s.AGC.ReqTimeoutSec) * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 || !sameAGCCarouselOrigin(origin, req.URL) {
				return errAGCPhotoRedirect
			}
			p.SetRequestHeaders(req, false)
			return nil
		},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL.String(), nil)
	if err != nil {
		return fmt.Errorf("create AGC image request: %w", err)
	}
	p.SetRequestHeaders(req, false)
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("request AGC image: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return agcPhotoHTTPStatus(resp.StatusCode)
	}
	var body io.Reader = resp.Body
	switch strings.ToLower(strings.TrimSpace(resp.Header.Get("Content-Encoding"))) {
	case "", "identity":
	case "gzip":
		compressed, err := gzip.NewReader(resp.Body)
		if err != nil {
			return fmt.Errorf("decode AGC gzip image: %w", err)
		}
		defer compressed.Close()
		body = compressed
	case "deflate":
		compressed := flate.NewReader(resp.Body)
		defer compressed.Close()
		body = compressed
	default:
		return fmt.Errorf("AGC image uses unsupported content encoding")
	}
	maxBytes := s.Assets.Config.MaxFileSize
	if maxBytes <= 0 {
		maxBytes = 20 << 20
	}
	tmp, err := os.CreateTemp(filepath.Dir(target), ".agc-carousel-*")
	if err != nil {
		return fmt.Errorf("create AGC image cache file: %w", err)
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	written, err := io.Copy(tmp, io.LimitReader(body, maxBytes+1))
	if err != nil {
		return fmt.Errorf("read AGC image: %w", err)
	}
	if written == 0 {
		return errAGCPhotoInvalid
	}
	if written > maxBytes {
		return errAGCPhotoTooLarge
	}
	if err := tmp.Sync(); err != nil {
		return fmt.Errorf("sync AGC image: %w", err)
	}
	if _, err := s.validateAGCCarouselImage(tmp.Name()); err != nil {
		return fmt.Errorf("%w: %v", errAGCPhotoInvalid, err)
	}
	if err := tmp.Chmod(0o644); err != nil {
		return fmt.Errorf("set AGC image permissions: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close AGC image cache file: %w", err)
	}
	if err := os.Rename(tmp.Name(), target); err != nil {
		return fmt.Errorf("store AGC image cache file: %w", err)
	}
	return nil
}

func sameAGCCarouselOrigin(origin, candidate *url.URL) bool {
	return strings.EqualFold(origin.Scheme, candidate.Scheme) && strings.EqualFold(origin.Host, candidate.Host)
}

func (s *VehicleGroupAGCCarouselService) validateAGCCarouselImage(fileName string) (string, error) {
	contentType, err := detectMediaAssetContentType(fileName, "")
	if err != nil {
		return "", err
	}
	if err := s.Assets.validateContentType(contentType); err != nil {
		return "", err
	}
	return contentType, nil
}

func (s *VehicleGroupAGCCarouselService) Import(ctx context.Context, input models.VehicleGroupAGCCarouselImportRequest) (*models.VehicleGroupAGCCarousel, error) {
	if err := s.ready(); err != nil {
		return nil, err
	}
	article := strings.TrimSpace(input.Article)
	if input.VehicleGroupID <= 0 || article == "" {
		return nil, webapp.BadRequest("vehicle group id and article are required", nil)
	}
	source, err := s.importSource(ctx, article)
	if err != nil {
		return nil, err
	}
	paths, err := s.resolveAGCImages(ctx, source, article)
	if err != nil {
		return nil, err
	}

	// Stage managed copies first. A failure cannot remove the previously saved carousel.
	created := make([]string, 0, len(paths))
	staged := make([]*models.MediaAsset, 0, len(paths))
	committed := false
	defer func() {
		if !committed {
			cleanupContext, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			for _, id := range created {
				s.tryDeleteAsset(cleanupContext, id)
			}
		}
	}()
	for i, imagePath := range paths {
		file, err := os.Open(imagePath)
		if err != nil {
			return nil, fmt.Errorf("open AGC image %d: %w", i+1, err)
		}
		header := make([]byte, 512)
		read, err := file.Read(header)
		if err != nil && !errors.Is(err, io.EOF) {
			file.Close()
			return nil, fmt.Errorf("read AGC image %d: %w", i+1, err)
		}
		if _, err := file.Seek(0, io.SeekStart); err != nil {
			file.Close()
			return nil, err
		}
		asset, err := s.Assets.UploadFile(ctx, MediaAssetUploadFileInput{
			Name: fmt.Sprintf("AGC %s photo %d", source.Article, i+1), IsActive: true,
			FileName: filepath.Base(imagePath), ContentType: http.DetectContentType(header[:read]), Reader: file,
			Metadata: map[string]any{"origin": "vehicle_group_agc_carousel", "vehicle_group_id": input.VehicleGroupID,
				"article": source.Article, "agc_code": source.AGCCode,
				"source_index": i + 1, "source_url": source.Images[i].Src},
		})
		_ = file.Close()
		if err != nil {
			return nil, fmt.Errorf("import AGC image %d: %w", i+1, err)
		}
		created = append(created, asset.ID)
		staged = append(staged, asset)
	}
	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, fmt.Errorf("get AGC carousel save connection: %w", err)
	}
	defer s.DB.Release(poolConn, connID)
	tx, err := poolConn.Conn().Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin AGC carousel import: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var groupID int
	if err := tx.QueryRow(ctx, `SELECT id FROM public.vehicle_groups WHERE id = $1 FOR UPDATE`, input.VehicleGroupID).Scan(&groupID); err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("vehicle group not found", nil)
		}
		return nil, err
	}
	var currentImagesRaw []byte
	if err := tx.QueryRow(ctx, `
		SELECT COALESCE(attrs->'image', '[]'::jsonb)
		FROM public.products_agc WHERE agc_code = $1 FOR UPDATE
	`, source.AGCCode).Scan(&currentImagesRaw); err != nil {
		return nil, webapp.BadRequest("AGC source has changed; import again", map[string]any{"article": article})
	}
	var currentImages []models.ProductAgcItemImage
	if err := json.Unmarshal(currentImagesRaw, &currentImages); err != nil {
		return nil, fmt.Errorf("decode current AGC images: %w", err)
	}
	if len(currentImages) > 10 {
		currentImages = currentImages[:10]
	}
	if !sameAGCCarouselImages(currentImages, source.Images) {
		return nil, webapp.BadRequest("AGC source photos changed; import again", map[string]any{"article": article})
	}
	var carouselID int64
	if err := tx.QueryRow(ctx, `
		INSERT INTO public.vehicle_group_agc_carousels(vehicle_group_id, agc_code, article, imported_at)
		VALUES ($1, $2, $3, now())
		ON CONFLICT (vehicle_group_id, agc_code) DO UPDATE
		SET article = EXCLUDED.article, imported_at = now()
		RETURNING id
	`, groupID, source.AGCCode, source.Article).Scan(&carouselID); err != nil {
		return nil, fmt.Errorf("save AGC carousel article: %w", err)
	}
	old, err := loadAGCCarouselStored(ctx, tx, carouselID)
	if err != nil {
		return nil, err
	}
	items := orderAGCCarouselSources(source.Images, old, agcCarouselMeanings(source.Features, source.Moulding, len(source.Images)))
	for i := range items {
		items[i] = reconcileAGCCarouselAsset(items[i], staged[items[i].SourceIndex-1])
	}
	if _, err := tx.Exec(ctx, `DELETE FROM public.vehicle_group_agc_carousel_items WHERE carousel_id = $1`, carouselID); err != nil {
		return nil, fmt.Errorf("replace AGC carousel items: %w", err)
	}
	for _, item := range items {
		if _, err := tx.Exec(ctx, `
			INSERT INTO public.vehicle_group_agc_carousel_items
			(id, carousel_id, position, media_asset_id, meaning_code, meaning_source, source_index, source_url,
				original_media_asset_id, watermark_removed_media_asset_id, watermark_revision)
			VALUES (COALESCE(NULLIF($1, 0), nextval(pg_get_serial_sequence('public.vehicle_group_agc_carousel_items', 'id'))),
				$2, $3, $4, $5, $6, $7, $8, $9, NULLIF($10, ''), $11)
		`, item.ID, carouselID, item.Position, item.AssetID, item.Meaning, item.MeaningSource, item.SourceIndex,
			item.SourceURL, item.OriginalAssetID, item.CleanedAssetID, item.WatermarkRevision); err != nil {
			return nil, fmt.Errorf("save AGC carousel item %d: %w", item.SourceIndex, err)
		}
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO public.vehicle_group_photo_settings
			(vehicle_group_id, selected_carousel_id, selected_carousel_binding_id)
		SELECT $1, carousel.id, carousel.legacy_binding_id
		FROM public.vehicle_group_agc_carousels AS carousel WHERE carousel.id = $2
		ON CONFLICT (vehicle_group_id) DO UPDATE
		SET selected_carousel_id = EXCLUDED.selected_carousel_id,
			selected_carousel_binding_id = EXCLUDED.selected_carousel_binding_id
	`, groupID, carouselID); err != nil {
		return nil, fmt.Errorf("select imported AGC carousel: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit AGC carousel import: %w", err)
	}
	committed = true
	cleanupContext, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	// Matched unchanged originals keep both versions. Delete only assets which are
	// no longer referenced, including the redundant staged copies of those photos.
	cleanupIDs := append([]string(nil), created...)
	for _, item := range old {
		cleanupIDs = append(cleanupIDs, item.assetIDs()...)
	}
	s.tryDeleteAssets(cleanupContext, cleanupIDs...)
	return s.Detail(ctx, groupID)
}

func sameAGCCarouselImages(left, right []models.ProductAgcItemImage) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		if left[i].Src != right[i].Src || left[i].FileName != right[i].FileName {
			return false
		}
	}
	return true
}

func loadAGCCarouselStored(ctx context.Context, tx ds.Tx, carouselID int64) ([]agcCarouselStored, error) {
	rows, err := tx.Query(ctx, `
		SELECT item.id, item.position, item.media_asset_id, item.meaning_code, item.meaning_source,
			item.source_index, item.source_url, item.original_media_asset_id,
			COALESCE(item.watermark_removed_media_asset_id, ''), original.checksum_sha256, item.watermark_revision
		FROM public.vehicle_group_agc_carousel_items AS item
		JOIN public.media_assets AS original ON original.id = item.original_media_asset_id
		WHERE item.carousel_id = $1 ORDER BY item.position
	`, carouselID)
	if err != nil {
		return nil, fmt.Errorf("load saved AGC carousel: %w", err)
	}
	defer rows.Close()
	result := make([]agcCarouselStored, 0, 10)
	for rows.Next() {
		var item agcCarouselStored
		if err := rows.Scan(&item.ID, &item.Position, &item.AssetID, &item.Meaning, &item.MeaningSource,
			&item.SourceIndex, &item.SourceURL, &item.OriginalAssetID, &item.CleanedAssetID,
			&item.OriginalChecksum, &item.WatermarkRevision); err != nil {
			return nil, fmt.Errorf("scan saved AGC carousel: %w", err)
		}
		result = append(result, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

func (s *VehicleGroupAGCCarouselService) tryDeleteAsset(ctx context.Context, id string) {
	_, _ = s.Assets.Delete(ctx, id)
}

func (s *VehicleGroupAGCCarouselService) tryDeleteAssets(ctx context.Context, ids ...string) {
	seen := make(map[string]bool, len(ids))
	for _, id := range ids {
		if id != "" && !seen[id] {
			seen[id] = true
			s.tryDeleteAsset(ctx, id)
		}
	}
}

func (item agcCarouselStored) assetIDs() []string {
	return []string{item.AssetID, item.OriginalAssetID, item.CleanedAssetID}
}

func reconcileAGCCarouselAsset(item agcCarouselStored, staged *models.MediaAsset) agcCarouselStored {
	if item.OriginalAssetID != "" && item.OriginalChecksum != "" && item.OriginalChecksum == staged.ChecksumSHA256 {
		return item
	}
	// A changed source image is a new original; a previous cleaned result cannot
	// be applied to it. Position and meanings stay attached to the matching URL.
	item.ID, item.WatermarkRevision = 0, 0
	item.AssetID, item.OriginalAssetID = staged.ID, staged.ID
	item.CleanedAssetID, item.OriginalChecksum = "", staged.ChecksumSHA256
	return item
}

func (s *VehicleGroupAGCCarouselService) Selection(ctx context.Context, input models.VehicleGroupAGCCarouselSelectionRequest) (*models.VehicleGroupAGCCarousel, error) {
	if err := s.ready(); err != nil {
		return nil, err
	}
	if input.VehicleGroupID <= 0 || input.CarouselID <= 0 {
		return nil, webapp.BadRequest("vehicle group id and carousel_id are required", nil)
	}
	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, err
	}
	defer s.DB.Release(poolConn, connID)
	var selected int64
	if err := poolConn.Conn().QueryRow(ctx, `
		WITH saved AS (
			INSERT INTO public.vehicle_group_photo_settings
				(vehicle_group_id, selected_carousel_id, selected_carousel_binding_id)
			SELECT carousel.vehicle_group_id, carousel.id, carousel.legacy_binding_id
			FROM public.vehicle_group_agc_carousels AS carousel
			WHERE carousel.vehicle_group_id = $1 AND carousel.id = $2
			ON CONFLICT (vehicle_group_id) DO UPDATE
			SET selected_carousel_id = EXCLUDED.selected_carousel_id,
				selected_carousel_binding_id = EXCLUDED.selected_carousel_binding_id
			RETURNING selected_carousel_id
		) SELECT selected_carousel_id FROM saved
	`, input.VehicleGroupID, input.CarouselID).Scan(&selected); err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("AGC carousel not found in vehicle group", nil)
		}
		return nil, fmt.Errorf("select AGC carousel article: %w", err)
	}
	return s.Detail(ctx, input.VehicleGroupID)
}

var validAGCCarouselMeanings = map[string]bool{
	"": true, "F": true, "R": true, "O": true, "A": true, "OK": true, "OSH": true,
	"PO1": true, "PO2": true, "M1": true, "M2": true, "M3": true, "F1": true, "F2": true,
}

func (s *VehicleGroupAGCCarouselService) Items(ctx context.Context, input models.VehicleGroupAGCCarouselItemsRequest) (*models.VehicleGroupAGCCarousel, error) {
	if err := s.ready(); err != nil {
		return nil, err
	}
	if input.VehicleGroupID <= 0 || input.CarouselID <= 0 || input.Items == nil {
		return nil, webapp.BadRequest("vehicle group id, carousel_id and items are required", nil)
	}
	if len(input.Items) > 10 {
		return nil, webapp.BadRequest("carousel supports at most ten photos", nil)
	}
	ids, positions, meanings := make(map[int64]bool), make(map[int]bool), make(map[string]bool)
	for _, item := range input.Items {
		if item.ID <= 0 || item.Position < 1 || item.Position > 10 || ids[item.ID] || positions[item.Position] || !validAGCCarouselMeanings[item.MeaningCode] || (item.MeaningCode != "" && meanings[item.MeaningCode]) {
			return nil, webapp.BadRequest("invalid carousel item id, position, or meaning", nil)
		}
		ids[item.ID], positions[item.Position] = true, true
		if item.MeaningCode != "" {
			meanings[item.MeaningCode] = true
		}
	}
	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, err
	}
	defer s.DB.Release(poolConn, connID)
	tx, err := poolConn.Conn().Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var groupID int
	if err := tx.QueryRow(ctx, `SELECT id FROM public.vehicle_groups WHERE id = $1 FOR UPDATE`, input.VehicleGroupID).Scan(&groupID); err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("vehicle group not found", nil)
		}
		return nil, err
	}
	var carouselID int64
	if err := tx.QueryRow(ctx, `
		SELECT carousel.id FROM public.vehicle_group_agc_carousels AS carousel
		WHERE carousel.vehicle_group_id = $1 AND carousel.id = $2
	`, groupID, input.CarouselID).Scan(&carouselID); err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("AGC carousel not found in vehicle group", nil)
		}
		return nil, err
	}
	current, err := loadAGCCarouselStored(ctx, tx, carouselID)
	if err != nil {
		return nil, err
	}
	if len(current) != len(input.Items) {
		return nil, webapp.BadRequest("save all current carousel items together; reload after import", nil)
	}
	oldByID := make(map[int64]agcCarouselStored, len(current))
	for _, item := range current {
		oldByID[item.ID] = item
	}
	for _, item := range input.Items {
		if _, ok := oldByID[item.ID]; !ok {
			return nil, webapp.BadRequest("carousel item does not belong to this article", nil)
		}
	}
	if _, err := tx.Exec(ctx, `SET CONSTRAINTS vehicle_group_agc_carousel_position_uq DEFERRED`); err != nil {
		return nil, err
	}
	// The partial unique meaning index is immediate; clear codes before swapping labels.
	if _, err := tx.Exec(ctx, `UPDATE public.vehicle_group_agc_carousel_items SET meaning_code = '' WHERE carousel_id = $1`, carouselID); err != nil {
		return nil, err
	}
	for _, item := range input.Items {
		source := oldByID[item.ID].MeaningSource
		if oldByID[item.ID].Meaning != item.MeaningCode {
			source = "manual"
		}
		if _, err := tx.Exec(ctx, `
			UPDATE public.vehicle_group_agc_carousel_items SET position = $3, meaning_code = $4, meaning_source = $5
			WHERE carousel_id = $1 AND id = $2
		`, carouselID, item.ID, item.Position, item.MeaningCode, source); err != nil {
			return nil, fmt.Errorf("save AGC carousel item: %w", err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit AGC carousel items: %w", err)
	}
	return s.Detail(ctx, groupID)
}

// ShiftRight leaves the requested occupied slot empty, moving every photo from
// that slot through slot nine one place to the right. Slot ten is discarded.
func (s *VehicleGroupAGCCarouselService) ShiftRight(ctx context.Context, input models.VehicleGroupAGCCarouselShiftRightRequest) (*models.VehicleGroupAGCCarousel, error) {
	if err := s.ready(); err != nil {
		return nil, err
	}
	if input.VehicleGroupID <= 0 || input.CarouselID <= 0 || input.Position < 1 || input.Position > 10 {
		return nil, webapp.BadRequest("vehicle group id, carousel_id and position from 1 to 10 are required", nil)
	}
	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, err
	}
	defer s.DB.Release(poolConn, connID)
	tx, err := poolConn.Conn().Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var groupID int
	if err := tx.QueryRow(ctx, `SELECT id FROM public.vehicle_groups WHERE id = $1 FOR UPDATE`, input.VehicleGroupID).Scan(&groupID); err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("vehicle group not found", nil)
		}
		return nil, err
	}
	var carouselID int64
	if err := tx.QueryRow(ctx, `
		SELECT id FROM public.vehicle_group_agc_carousels
		WHERE vehicle_group_id = $1 AND id = $2
	`, groupID, input.CarouselID).Scan(&carouselID); err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("AGC carousel not found in vehicle group", nil)
		}
		return nil, err
	}
	var itemID int64
	if err := tx.QueryRow(ctx, `
		SELECT id FROM public.vehicle_group_agc_carousel_items
		WHERE carousel_id = $1 AND position = $2
	`, carouselID, input.Position).Scan(&itemID); err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.BadRequest("AGC carousel slot is empty", map[string]any{"position": input.Position})
		}
		return nil, err
	}
	if _, err := tx.Exec(ctx, `SET CONSTRAINTS vehicle_group_agc_carousel_position_uq DEFERRED`); err != nil {
		return nil, err
	}
	var discardedAssetID, discardedOriginalID, discardedCleanedID string
	if err := tx.QueryRow(ctx, `
		DELETE FROM public.vehicle_group_agc_carousel_items
		WHERE carousel_id = $1 AND position = 10
		RETURNING media_asset_id, original_media_asset_id, COALESCE(watermark_removed_media_asset_id, '')
	`, carouselID).Scan(&discardedAssetID, &discardedOriginalID, &discardedCleanedID); err != nil && !errors.Is(err, ds.ErrNoRows) {
		return nil, fmt.Errorf("discard AGC carousel photo in slot ten: %w", err)
	}
	if input.Position < 10 {
		if _, err := tx.Exec(ctx, `
			UPDATE public.vehicle_group_agc_carousel_items
			SET position = position + 1
			WHERE carousel_id = $1 AND position >= $2 AND position < 10
		`, carouselID, input.Position); err != nil {
			return nil, fmt.Errorf("shift AGC carousel photos: %w", err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit AGC carousel shift: %w", err)
	}
	if discardedAssetID != "" {
		cleanupContext, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		s.tryDeleteAssets(cleanupContext, discardedAssetID, discardedOriginalID, discardedCleanedID)
	}
	return s.Detail(ctx, groupID)
}
