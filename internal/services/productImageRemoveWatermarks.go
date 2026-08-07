package services

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/dronm/ds/v4"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func (s *ProductImageService) RemoveWatermarks(ctx context.Context, input models.ProductImageRemoveWatermarkInput) (*models.ProductImage, error) {
	if err := s.requireSession(); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if input.ProductID <= 0 {
		return nil, webapp.BadRequest("product id is required", nil)
	}
	if input.ImageID == "" {
		return nil, webapp.BadRequest("image id is required", nil)
	}
	if !s.Config.RemoveWatermarks.Enabled {
		return nil, webapp.BadRequest("product image watermark removal is disabled", nil)
	}

	image, err := s.fetchImage(ctx, input.ProductID, input.ImageID)
	if err != nil {
		return nil, err
	}

	storedAbs := filepath.Join(s.Config.RootDir, filepath.FromSlash(image.StoredPath))
	if _, err := os.Stat(storedAbs); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, webapp.NotFound("product image file not found", map[string]any{
				"image_id":    image.ID,
				"stored_path": image.StoredPath,
			})
		}
		return nil, fmt.Errorf("stat product image file: %w", err)
	}

	processingTimeout, err := s.Config.RemoveWatermarks.TimeoutDuration()
	if err != nil {
		return nil, err
	}
	processingCtx := ctx
	cancel := func() {}
	if processingTimeout > 0 {
		processingCtx, cancel = context.WithTimeout(ctx, processingTimeout)
	}
	defer cancel()

	productDirRel := path.Join("products", strconv.Itoa(input.ProductID))
	productDirAbs := filepath.Join(s.Config.RootDir, filepath.FromSlash(productDirRel))
	if err := os.MkdirAll(productDirAbs, 0o755); err != nil {
		return nil, fmt.Errorf("create product image directory: %w", err)
	}

	processedFile, err := os.CreateTemp(productDirAbs, ".remove-watermarks-*")
	if err != nil {
		return nil, fmt.Errorf("create temporary processed image file: %w", err)
	}
	processedAbs := processedFile.Name()
	if err := processedFile.Close(); err != nil {
		_ = os.Remove(processedAbs)
		return nil, fmt.Errorf("close temporary processed image file: %w", err)
	}
	defer func() { _ = os.Remove(processedAbs) }()

	prompt := strings.TrimSpace(s.Config.RemoveWatermarks.Prompt)
	if prompt == "" {
		return nil, fmt.Errorf("prompt is not set")
	}

	if err := s.processWatermarkRemoval(processingCtx, image, storedAbs, processedAbs, prompt); err != nil {
		return nil, err
	}

	contentType, err := detectFileContentType(processedAbs, "")
	if err != nil {
		return nil, err
	}
	if err := s.validateContentType(contentType); err != nil {
		return nil, err
	}

	ext := extensionByContentType(contentType)
	if ext == "" {
		return nil, webapp.BadRequest("could not determine processed image extension", map[string]any{
			"content_type": contentType,
		})
	}

	stat, err := os.Stat(processedAbs)
	if err != nil {
		return nil, fmt.Errorf("stat processed product image file: %w", err)
	}
	if stat.Size() <= 0 {
		return nil, webapp.Internal("processed product image is empty", nil)
	}
	if stat.Size() > s.Config.MaxFileSize {
		return nil, webapp.BadRequest("processed image is too large", map[string]any{
			"max_file_size": s.Config.MaxFileSize,
		})
	}

	width, height := imageSize(processedAbs)
	newStoredRel := path.Join(productDirRel, image.ID+ext)
	newStoredAbs := filepath.Join(s.Config.RootDir, filepath.FromSlash(newStoredRel))

	metadataPatch := map[string]any{
		"watermarks_removed":       true,
		"watermark_removal_mode":   s.watermarkRemovalMode(),
		"watermark_removal_prompt": prompt,
		"detected_content_type":    contentType,
	}

	updatedImage, err := s.replaceProductImageFile(ctx, image, processedAbs, newStoredRel, newStoredAbs, contentType, stat.Size(), width, height, metadataPatch)
	if err != nil {
		return nil, err
	}

	return updatedImage, nil
}

func (s *ProductImageService) processWatermarkRemoval(ctx context.Context, image models.ProductImage, inputAbs string, outputAbs string, prompt string) error {
	switch s.watermarkRemovalMode() {
	case "api":
		return s.removeWatermarksWithAPI(ctx, image, inputAbs, outputAbs, prompt)
	case "script":
		return s.removeWatermarksWithScript(ctx, image, inputAbs, outputAbs, prompt)
	default:
		return webapp.Internal("unsupported product image watermark removal mode", map[string]any{
			"mode": s.Config.RemoveWatermarks.Mode,
		})
	}
}

func (s *ProductImageService) watermarkRemovalMode() string {
	mode := strings.TrimSpace(s.Config.RemoveWatermarks.Mode)
	if mode == "" {
		return "api"
	}
	return mode
}

func (s *ProductImageService) removeWatermarksWithScript(ctx context.Context, image models.ProductImage, inputAbs string, outputAbs string, prompt string) error {
	path := strings.TrimSpace(s.Config.RemoveWatermarks.Script.Path)
	if path == "" {
		return webapp.Internal("product image watermark removal script path is not configured", nil)
	}

	args := s.Config.RemoveWatermarks.Script.Args
	if len(args) == 0 {
		args = []string{"{input}", "{output}", "{prompt}"}
	}

	expandedArgs := make([]string, len(args))
	for index, arg := range args {
		expandedArgs[index] = strings.NewReplacer(
			"{input}", inputAbs,
			"{output}", outputAbs,
			"{prompt}", prompt,
			"{image_id}", image.ID,
			"{product_id}", strconv.Itoa(image.ProductID),
			"{original_name}", image.OriginalName,
		).Replace(arg)
	}

	cmd := exec.CommandContext(ctx, path, expandedArgs...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf(
			"remove product image watermarks with script: ctx_err=%v: %w: %s",
			ctx.Err(),
			err,
			strings.TrimSpace(string(output)),
		)
	}

	if stat, err := os.Stat(outputAbs); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return webapp.Internal("product image watermark removal script did not create output file", map[string]any{
				"output": outputAbs,
			})
		}
		return fmt.Errorf("stat watermark removal script output: %w", err)
	} else if stat.Size() == 0 {
		return webapp.Internal("product image watermark removal script created an empty output file", map[string]any{
			"output": outputAbs,
		})
	}

	return nil
}

func (s *ProductImageService) removeWatermarksWithAPI(ctx context.Context, image models.ProductImage, inputAbs string, outputAbs string, prompt string) error {
	apiConfig := s.Config.RemoveWatermarks.API
	apiURL := strings.TrimSpace(apiConfig.URL)
	if apiURL == "" {
		return webapp.Internal("product image watermark removal api url is not configured", nil)
	}

	apiKey := strings.TrimSpace(apiConfig.APIKey)
	if apiKey == "" && strings.TrimSpace(apiConfig.APIKeyEnv) != "" {
		apiKey = strings.TrimSpace(os.Getenv(strings.TrimSpace(apiConfig.APIKeyEnv)))
	}
	if apiKey == "" {
		return webapp.Internal("product image watermark removal api key is not configured", map[string]any{
			"api_key_env": apiConfig.APIKeyEnv,
		})
	}

	model := strings.TrimSpace(apiConfig.Model)
	if model == "" {
		model = "gpt-image-2"
	}
	imageField := strings.TrimSpace(apiConfig.ImageField)
	if imageField == "" {
		imageField = "image[]"
	}
	promptField := apiConfig.PromptField
	if promptField == "" {
		promptField = "prompt"
	}

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writer.WriteField("model", model); err != nil {
		return fmt.Errorf("write watermark removal model field: %w", err)
	}
	if err := writer.WriteField(promptField, prompt); err != nil {
		return fmt.Errorf("write watermark removal prompt field: %w", err)
	}
	if strings.TrimSpace(apiConfig.OutputFormat) != "" {
		if err := writer.WriteField("output_format", strings.TrimSpace(apiConfig.OutputFormat)); err != nil {
			return fmt.Errorf("write watermark removal output_format field: %w", err)
		}
	}
	if strings.TrimSpace(apiConfig.Size) != "" {
		if err := writer.WriteField("size", strings.TrimSpace(apiConfig.Size)); err != nil {
			return fmt.Errorf("write watermark removal size field: %w", err)
		}
	}
	if strings.TrimSpace(apiConfig.Quality) != "" {
		if err := writer.WriteField("quality", strings.TrimSpace(apiConfig.Quality)); err != nil {
			return fmt.Errorf("write watermark removal quality field: %w", err)
		}
	}

	file, err := os.Open(inputAbs)
	if err != nil {
		return fmt.Errorf("open product image for watermark removal: %w", err)
	}
	defer file.Close()

	fileName := image.OriginalName
	if strings.TrimSpace(fileName) == "" {
		fileName = filepath.Base(inputAbs)
	}

	contentType, err := detectImageContentType(file)
	if err != nil {
		return fmt.Errorf("detect product image content type for watermark removal: %w", err)
	}

	part, err := createMultipartImagePart(writer, imageField, fileName, contentType)
	if err != nil {
		return fmt.Errorf("create watermark removal image form file: %w", err)
	}

	if _, err := io.Copy(part, file); err != nil {
		return fmt.Errorf("write product image to watermark removal request: %w", err)
	}
	if err := writer.Close(); err != nil {
		return fmt.Errorf("close watermark removal multipart writer: %w", err)
	}

	dur, err := s.Config.RemoveWatermarks.TimeoutDuration()
	if err != nil {
		return fmt.Errorf("RemoveWatermarks.TimeoutDuration(): %w", err)
	}

	apiCtx := ctx
	cancel := func() {}
	if dur > 0 {
		apiCtx, cancel = context.WithTimeout(ctx, dur)
	}
	defer cancel()

	request, err := http.NewRequestWithContext(apiCtx, http.MethodPost, apiURL, &body)
	if err != nil {
		return fmt.Errorf("create watermark removal request: %w", err)
	}
	request.Header.Set("Authorization", "Bearer "+apiKey)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	request.Header.Set("Accept", "application/json")
	if s.QueryID != "" {
		request.Header.Set(webapp.DefaultQueryIDHeader, s.QueryID)
	}

	if err := ctx.Err(); err != nil {
		return fmt.Errorf("watermark removal parent context already canceled before api request: %w", err)
	}
	if err := apiCtx.Err(); err != nil {
		return fmt.Errorf("watermark removal api context already canceled before api request: timeout=%s: %w", dur, err)
	}

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return fmt.Errorf(
			"execute watermark removal request: parent_ctx_err=%v api_ctx_err=%v configured_timeout=%s: %w",
			ctx.Err(),
			apiCtx.Err(),
			dur,
			err,
		)
	}
	defer response.Body.Close()

	responseBody, err := io.ReadAll(io.LimitReader(response.Body, 64*1024*1024))
	if err != nil {
		return fmt.Errorf("read watermark removal response: %w", err)
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("watermark removal api returned status %d: %s", response.StatusCode, strings.TrimSpace(string(limitBytes(responseBody, 4096))))
	}

	var parsed struct {
		Data []struct {
			B64JSON string `json:"b64_json"`
		} `json:"data"`
	}
	if err := json.Unmarshal(responseBody, &parsed); err != nil {
		return fmt.Errorf("parse watermark removal response json: %w", err)
	}
	if len(parsed.Data) == 0 || strings.TrimSpace(parsed.Data[0].B64JSON) == "" {
		return webapp.Internal("watermark removal api did not return image data", nil)
	}

	decoded, err := base64.StdEncoding.DecodeString(parsed.Data[0].B64JSON)
	if err != nil {
		return fmt.Errorf("decode watermark removal image data: %w", err)
	}
	if len(decoded) == 0 {
		return webapp.Internal("watermark removal api returned an empty image", nil)
	}
	if int64(len(decoded)) > s.Config.MaxFileSize {
		return webapp.BadRequest("processed image is too large", map[string]any{
			"max_file_size": s.Config.MaxFileSize,
		})
	}
	if err := os.WriteFile(outputAbs, decoded, 0o644); err != nil {
		return fmt.Errorf("write processed product image file: %w", err)
	}

	return nil
}

func (s *ProductImageService) replaceProductImageFile(
	ctx context.Context,
	image models.ProductImage,
	processedAbs string,
	newStoredRel string,
	newStoredAbs string,
	contentType string,
	sizeBytes int64,
	width *int,
	height *int,
	metadataPatch map[string]any,
) (*models.ProductImage, error) {
	oldStoredAbs := filepath.Join(s.Config.RootDir, filepath.FromSlash(image.StoredPath))
	oldPreviewAbs := ""
	if image.PreviewPath != "" {
		oldPreviewAbs = filepath.Join(s.Config.RootDir, filepath.FromSlash(image.PreviewPath))
	}

	oldStoredBackup := oldStoredAbs + ".bak"
	oldPreviewBackup := ""
	if oldPreviewAbs != "" {
		oldPreviewBackup = oldPreviewAbs + ".bak"
	}

	_ = os.Remove(oldStoredBackup)
	if oldPreviewBackup != "" {
		_ = os.Remove(oldPreviewBackup)
	}

	if err := os.Rename(oldStoredAbs, oldStoredBackup); err != nil {
		return nil, fmt.Errorf("backup product image before watermark removal: %w", err)
	}
	storedReplaced := false
	previewReplaced := false
	rollback := func() {
		if storedReplaced {
			_ = os.Remove(newStoredAbs)
		}
		_ = os.Rename(oldStoredBackup, oldStoredAbs)
		if previewReplaced && oldPreviewAbs != "" {
			_ = os.Remove(oldPreviewAbs)
		}
		if oldPreviewBackup != "" {
			_ = os.Rename(oldPreviewBackup, oldPreviewAbs)
		}
	}

	if err := os.Rename(processedAbs, newStoredAbs); err != nil {
		rollback()
		return nil, fmt.Errorf("replace product image file after watermark removal: %w", err)
	}
	storedReplaced = true

	if oldPreviewAbs != "" {
		if err := os.Rename(oldPreviewAbs, oldPreviewBackup); err != nil && !errors.Is(err, os.ErrNotExist) {
			rollback()
			return nil, fmt.Errorf("backup product image preview before watermark removal: %w", err)
		}
	}

	newPreviewRel := ""
	if s.Config.Preview.Enabled {
		previewRel, err := s.createPreview(ctx, image.ProductID, image.ID, newStoredAbs)
		if err != nil {
			rollback()
			return nil, err
		}
		newPreviewRel = previewRel
		previewReplaced = true
	}

	metadataPatch = cloneMetadata(metadataPatch)
	metadataPatch["watermark_removed_at"] = time.Now().UTC().Format(time.RFC3339)
	metadataJSON, err := json.Marshal(metadataPatch)
	if err != nil {
		rollback()
		return nil, fmt.Errorf("marshal product image watermark removal metadata: %w", err)
	}

	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		rollback()
		return nil, fmt.Errorf("GetPrimary(): %w", err)
	}
	defer s.DB.Release(poolConn, connID)
	conn := poolConn.Conn()

	row := conn.QueryRow(ctx,
		`UPDATE public.product_images
		SET stored_path = $3,
			preview_path = NULLIF($4, ''),
			content_type = $5,
			size_bytes = $6,
			width = $7,
			height = $8,
			metadata = COALESCE(metadata, '{}'::jsonb) || $9::jsonb,
			updated_at = now()
		WHERE product_id = $1 AND id = $2
		RETURNING
			id,
			product_id,
			sort_order,
			original_name,
			stored_path,
			preview_path,
			content_type,
			size_bytes,
			width,
			height,
			metadata,
			created_at,
			updated_at`,
		image.ProductID,
		image.ID,
		newStoredRel,
		newPreviewRel,
		contentType,
		sizeBytes,
		nullableInt(width),
		nullableInt(height),
		metadataJSON,
	)

	updatedImage, err := s.scanProductImage(row)
	if err != nil {
		rollback()
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("product image not found", map[string]any{
				"product_id": image.ProductID,
				"image_id":   image.ID,
			})
		}
		return nil, fmt.Errorf("update product image after watermark removal: %w", err)
	}

	_ = os.Remove(oldStoredBackup)
	if oldPreviewBackup != "" {
		_ = os.Remove(oldPreviewBackup)
	}
	if image.StoredPath != "" && image.StoredPath != newStoredRel {
		_ = os.Remove(oldStoredAbs)
	}

	return &updatedImage, nil
}

func detectImageContentType(file *os.File) (string, error) {
	buffer := make([]byte, 512)

	n, err := file.Read(buffer)
	if err != nil && err != io.EOF {
		return "", fmt.Errorf("read image header: %w", err)
	}

	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return "", fmt.Errorf("seek image after content type detection: %w", err)
	}

	contentType := http.DetectContentType(buffer[:n])

	switch contentType {
	case "image/jpeg", "image/png", "image/webp":
		return contentType, nil
	default:
		return "", fmt.Errorf("unsupported image content type: %s", contentType)
	}
}

func createMultipartImagePart(writer *multipart.Writer, fieldName string, fileName string, contentType string) (io.Writer, error) {
	escape := strings.NewReplacer("\\", "\\\\", `"`, `\"`).Replace

	header := make(textproto.MIMEHeader)
	header.Set("Content-Disposition", fmt.Sprintf(
		`form-data; name="%s"; filename="%s"`,
		escape(fieldName),
		escape(fileName),
	))
	header.Set("Content-Type", contentType)

	return writer.CreatePart(header)
}
