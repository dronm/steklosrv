// Package watermark removes watermarks without changing its source image.
// It has no dependency on application models, database access or HTTP handlers.
package watermark

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	defaultMaxBytes = 20 << 20
	maxPixels       = 64 << 20
	maxDimension    = 32768
)

type Config struct {
	Mode           string
	Prompt         string
	Timeout        time.Duration
	Script         ScriptConfig
	API            APIConfig
	MaxInputBytes  int64
	MaxOutputBytes int64
}

type ScriptConfig struct {
	Path string
	Args []string
}

type APIConfig struct {
	URL          string
	APIKey       string
	APIKeyEnv    string
	Model        string
	ImageField   string
	PromptField  string
	OutputFormat string
	Size         string
	Quality      string
}

// Source identifies local source and destination files. ID, ProductID and
// OriginalName retain compatibility with existing script argument placeholders.
type Source struct {
	InputPath    string
	OutputPath   string
	OriginalName string
	ID           string
	ProductID    int
	QueryID      string
}

type Result struct {
	ContentType string
	SizeBytes   int64
	Width       int
	Height      int
}

type Processor struct {
	config Config
	client *http.Client
}

func New(config Config, client *http.Client) (*Processor, error) {
	config.Mode = strings.ToLower(strings.TrimSpace(config.Mode))
	if config.Mode == "" {
		config.Mode = "api"
	}
	config.Prompt = strings.TrimSpace(config.Prompt)
	if config.Prompt == "" {
		return nil, fmt.Errorf("watermark removal prompt is required")
	}
	if config.Timeout < 0 {
		return nil, fmt.Errorf("watermark removal timeout cannot be negative")
	}
	if config.MaxInputBytes == 0 {
		config.MaxInputBytes = defaultMaxBytes
	}
	if config.MaxOutputBytes == 0 {
		config.MaxOutputBytes = defaultMaxBytes
	}
	if config.MaxInputBytes < 0 || config.MaxOutputBytes < 0 || config.MaxInputBytes > 1<<30 || config.MaxOutputBytes > 1<<30 {
		return nil, fmt.Errorf("watermark removal size limits must be between 1 byte and 1 GiB")
	}
	switch config.Mode {
	case "api":
		apiURL, err := url.Parse(strings.TrimSpace(config.API.URL))
		if err != nil || apiURL.Host == "" || (apiURL.Scheme != "http" && apiURL.Scheme != "https") {
			return nil, fmt.Errorf("watermark removal API URL must use http or https")
		}
		config.API.URL = apiURL.String()
	case "script":
		if strings.TrimSpace(config.Script.Path) == "" {
			return nil, fmt.Errorf("watermark removal script path is required")
		}
		config.Script.Args = append([]string(nil), config.Script.Args...)
	default:
		return nil, fmt.Errorf("unsupported watermark removal mode %q", config.Mode)
	}
	if client == nil {
		client = http.DefaultClient
	}
	return &Processor{config: config, client: client}, nil
}

// Process writes a validated image to OutputPath atomically. The source and an
// existing destination remain untouched if processing or validation fails.
func (p *Processor) Process(ctx context.Context, source Source) (*Result, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("watermark removal canceled: %w", err)
	}
	if p.config.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, p.config.Timeout)
		defer cancel()
	}
	inputPath, outputPath, err := checkedPaths(source)
	if err != nil {
		return nil, err
	}
	inputStat, err := os.Stat(inputPath)
	if err != nil {
		return nil, fmt.Errorf("stat watermark removal source: %w", err)
	}
	if !inputStat.Mode().IsRegular() || inputStat.Size() <= 0 {
		return nil, fmt.Errorf("watermark removal source must be a nonempty regular file")
	}
	if inputStat.Size() > p.config.MaxInputBytes {
		return nil, fmt.Errorf("watermark removal source exceeds %d bytes", p.config.MaxInputBytes)
	}
	if outputStat, err := os.Stat(outputPath); err == nil && os.SameFile(inputStat, outputStat) {
		return nil, fmt.Errorf("watermark removal destination must differ from source")
	}

	temp, err := os.CreateTemp(filepath.Dir(outputPath), ".watermark-*")
	if err != nil {
		return nil, fmt.Errorf("create watermark removal output: %w", err)
	}
	tempPath := temp.Name()
	if err := temp.Close(); err != nil {
		_ = os.Remove(tempPath)
		return nil, fmt.Errorf("close watermark removal output: %w", err)
	}
	defer func() { _ = os.Remove(tempPath) }()
	// A script must actually create its output, rather than inheriting our empty file.
	if err := os.Remove(tempPath); err != nil {
		return nil, fmt.Errorf("prepare watermark removal output: %w", err)
	}
	source.InputPath = inputPath
	source.OutputPath = tempPath
	switch p.config.Mode {
	case "api":
		err = p.processAPI(ctx, source)
	case "script":
		err = p.processScript(ctx, source)
	}
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("watermark removal canceled: %w", err)
	}
	result, err := validateOutput(tempPath, p.config.MaxOutputBytes)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("watermark removal canceled: %w", err)
	}
	if err := os.Rename(tempPath, outputPath); err != nil {
		return nil, fmt.Errorf("store watermark removal output: %w", err)
	}
	return result, nil
}

func checkedPaths(source Source) (string, string, error) {
	if strings.TrimSpace(source.InputPath) == "" || strings.TrimSpace(source.OutputPath) == "" {
		return "", "", fmt.Errorf("watermark removal source and destination paths are required")
	}
	inputPath, err := filepath.Abs(source.InputPath)
	if err != nil {
		return "", "", fmt.Errorf("resolve watermark removal source path: %w", err)
	}
	outputPath, err := filepath.Abs(source.OutputPath)
	if err != nil {
		return "", "", fmt.Errorf("resolve watermark removal destination path: %w", err)
	}
	if inputPath == outputPath {
		return "", "", fmt.Errorf("watermark removal destination must differ from source")
	}
	return inputPath, outputPath, nil
}

func (p *Processor) processScript(ctx context.Context, source Source) error {
	// A configured script may modify its input. Give it a private copy so even
	// script failures or cancellation cannot destroy the caller's original.
	input, err := os.Open(source.InputPath)
	if err != nil {
		return fmt.Errorf("open watermark removal script source: %w", err)
	}
	defer input.Close()
	staged, err := os.CreateTemp(filepath.Dir(source.OutputPath), ".watermark-source-*"+filepath.Ext(source.InputPath))
	if err != nil {
		return fmt.Errorf("stage watermark removal script source: %w", err)
	}
	defer func() { _ = os.Remove(staged.Name()) }()
	written, err := io.Copy(staged, io.LimitReader(input, p.config.MaxInputBytes+1))
	if closeErr := staged.Close(); closeErr != nil && err == nil {
		err = closeErr
	}
	if err != nil {
		return fmt.Errorf("copy watermark removal script source: %w", err)
	}
	if written > p.config.MaxInputBytes {
		return fmt.Errorf("watermark removal script source exceeds %d bytes", p.config.MaxInputBytes)
	}
	source.InputPath = staged.Name()
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("watermark removal script canceled: %w", err)
	}
	args := p.config.Script.Args
	if len(args) == 0 {
		args = []string{"{input}", "{output}", "{prompt}"}
	}
	replacer := strings.NewReplacer(
		"{input}", source.InputPath,
		"{output}", source.OutputPath,
		"{prompt}", p.config.Prompt,
		"{image_id}", source.ID,
		"{product_id}", strconv.Itoa(source.ProductID),
		"{original_name}", source.OriginalName,
	)
	expanded := make([]string, len(args))
	for index, arg := range args {
		expanded[index] = replacer.Replace(arg)
	}
	command := exec.CommandContext(ctx, p.config.Script.Path, expanded...)
	// Shell wrappers may leave descendants holding output pipes after the direct
	// process is canceled. Bound that drain instead of waiting indefinitely.
	command.WaitDelay = time.Second
	output := &limitedLog{limit: 4096}
	command.Stdout = output
	command.Stderr = output
	if err := command.Run(); err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("watermark removal script canceled: %w", ctx.Err())
		}
		return fmt.Errorf("watermark removal script failed: %w: %s", err, strings.TrimSpace(output.buffer.String()))
	}
	return nil
}

func (p *Processor) processAPI(ctx context.Context, source Source) error {
	config := p.config.API
	apiKey := strings.TrimSpace(config.APIKey)
	if apiKey == "" && strings.TrimSpace(config.APIKeyEnv) != "" {
		apiKey = strings.TrimSpace(os.Getenv(strings.TrimSpace(config.APIKeyEnv)))
	}
	if apiKey == "" {
		return fmt.Errorf("watermark removal API key is not configured")
	}
	file, err := os.Open(source.InputPath)
	if err != nil {
		return fmt.Errorf("open watermark removal source: %w", err)
	}
	defer file.Close()
	contentType, err := sniffFile(file)
	if err != nil {
		return err
	}
	switch contentType {
	case "image/jpeg", "image/png", "image/webp":
	default:
		return fmt.Errorf("unsupported watermark removal source content type %q", contentType)
	}

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	fields := [][2]string{
		{"model", withDefault(config.Model, "gpt-image-2")},
		{withDefault(config.PromptField, "prompt"), p.config.Prompt},
		{"output_format", strings.TrimSpace(config.OutputFormat)},
		{"size", strings.TrimSpace(config.Size)},
		{"quality", strings.TrimSpace(config.Quality)},
	}
	for _, field := range fields {
		if field[1] != "" {
			if err := writer.WriteField(field[0], field[1]); err != nil {
				return fmt.Errorf("write watermark removal request field: %w", err)
			}
		}
	}
	name := source.OriginalName
	if strings.TrimSpace(name) == "" {
		name = filepath.Base(source.InputPath)
	}
	escape := strings.NewReplacer("\\", "\\\\", `"`, `\"`).Replace
	header := make(textproto.MIMEHeader)
	header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="%s"; filename="%s"`, escape(withDefault(config.ImageField, "image[]")), escape(name)))
	header.Set("Content-Type", contentType)
	part, err := writer.CreatePart(header)
	if err != nil {
		return fmt.Errorf("create watermark removal image part: %w", err)
	}
	written, err := io.Copy(part, io.LimitReader(file, p.config.MaxInputBytes+1))
	if err != nil {
		return fmt.Errorf("read watermark removal source: %w", err)
	}
	if written > p.config.MaxInputBytes {
		return fmt.Errorf("watermark removal source exceeds %d bytes", p.config.MaxInputBytes)
	}
	if err := writer.Close(); err != nil {
		return fmt.Errorf("close watermark removal request: %w", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, config.URL, &body)
	if err != nil {
		return fmt.Errorf("create watermark removal API request: %w", err)
	}
	request.Header.Set("Authorization", "Bearer "+apiKey)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	request.Header.Set("Accept", "application/json")
	if source.QueryID != "" {
		request.Header.Set("Query-Id", source.QueryID)
	}
	response, err := p.client.Do(request)
	if err != nil {
		return fmt.Errorf("execute watermark removal API request: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		message, _ := io.ReadAll(io.LimitReader(response.Body, 4096))
		return fmt.Errorf("watermark removal API returned status %d: %s", response.StatusCode, strings.TrimSpace(string(message)))
	}
	responseLimit := p.config.MaxOutputBytes*2 + (64 << 10)
	responseBody, err := io.ReadAll(io.LimitReader(response.Body, responseLimit+1))
	if err != nil {
		return fmt.Errorf("read watermark removal API response: %w", err)
	}
	if int64(len(responseBody)) > responseLimit {
		return fmt.Errorf("watermark removal API response exceeds %d bytes", responseLimit)
	}
	var parsed struct {
		Data []struct {
			B64JSON string `json:"b64_json"`
		} `json:"data"`
	}
	if err := json.Unmarshal(responseBody, &parsed); err != nil {
		return fmt.Errorf("parse watermark removal API response: %w", err)
	}
	if len(parsed.Data) == 0 || strings.TrimSpace(parsed.Data[0].B64JSON) == "" {
		return fmt.Errorf("watermark removal API did not return image data")
	}
	decoded, err := base64.StdEncoding.DecodeString(parsed.Data[0].B64JSON)
	if err != nil {
		return fmt.Errorf("decode watermark removal API image: %w", err)
	}
	if int64(len(decoded)) > p.config.MaxOutputBytes {
		return fmt.Errorf("watermark removal output exceeds %d bytes", p.config.MaxOutputBytes)
	}
	if err := os.WriteFile(source.OutputPath, decoded, 0o644); err != nil {
		return fmt.Errorf("write watermark removal API image: %w", err)
	}
	return nil
}

func validateOutput(filePath string, maxBytes int64) (*Result, error) {
	entry, err := os.Lstat(filePath)
	if err != nil {
		return nil, fmt.Errorf("stat watermark removal output: %w", err)
	}
	if !entry.Mode().IsRegular() {
		return nil, fmt.Errorf("watermark removal output must be a regular image file")
	}
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("open watermark removal output: %w", err)
	}
	defer file.Close()
	stat, err := file.Stat()
	if err != nil {
		return nil, fmt.Errorf("stat watermark removal output: %w", err)
	}
	if !stat.Mode().IsRegular() || stat.Size() <= 0 {
		return nil, fmt.Errorf("watermark removal output must be a nonempty regular image file")
	}
	if stat.Size() > maxBytes {
		return nil, fmt.Errorf("watermark removal output exceeds %d bytes", maxBytes)
	}
	contentType, err := sniffFile(file)
	if err != nil {
		return nil, err
	}
	switch contentType {
	case "image/jpeg", "image/png", "image/gif":
	default:
		return nil, fmt.Errorf("unsupported watermark removal output content type %q; use PNG, JPEG or GIF", contentType)
	}
	config, _, err := image.DecodeConfig(file)
	if err != nil {
		return nil, fmt.Errorf("decode watermark removal output dimensions: %w", err)
	}
	if config.Width <= 0 || config.Height <= 0 || config.Width > maxDimension || config.Height > maxDimension || int64(config.Width)*int64(config.Height) > maxPixels {
		return nil, fmt.Errorf("watermark removal output dimensions exceed safe raster limits")
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return nil, fmt.Errorf("rewind watermark removal output: %w", err)
	}
	if _, _, err := image.Decode(file); err != nil {
		return nil, fmt.Errorf("decode watermark removal output image: %w", err)
	}
	return &Result{ContentType: contentType, SizeBytes: stat.Size(), Width: config.Width, Height: config.Height}, nil
}

func sniffFile(file *os.File) (string, error) {
	buffer := make([]byte, 512)
	count, err := file.Read(buffer)
	if err != nil && !errors.Is(err, io.EOF) {
		return "", fmt.Errorf("read watermark removal image header: %w", err)
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return "", fmt.Errorf("rewind watermark removal image: %w", err)
	}
	return http.DetectContentType(buffer[:count]), nil
}

func withDefault(value, fallback string) string {
	if value = strings.TrimSpace(value); value != "" {
		return value
	}
	return fallback
}

type limitedLog struct {
	buffer bytes.Buffer
	limit  int
}

func (log *limitedLog) Write(value []byte) (int, error) {
	count := len(value)
	if remaining := log.limit - log.buffer.Len(); remaining > 0 {
		if len(value) > remaining {
			value = value[:remaining]
		}
		_, _ = log.buffer.Write(value)
	}
	return count, nil
}
