// Package config contains application configuration parameters.
package config

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/dronm/webapp"
	websession "github.com/dronm/webapp/session"
)

const DefaultConfigPath = "config.json"

type Config struct {
	HTTP          HTTPConfig          `json:"http"`
	Database      DatabaseConfig      `json:"database"`
	CORS          CORSConfig          `json:"cors"`
	Session       SessionConfig       `json:"session"`
	Debug         DebugConfig         `json:"debug"`
	AGC           AGC                 `json:"agc"`
	ProductImages ProductImagesConfig `json:"product_images"`
	MainMenu      MainMenuConfig      `json:"main_menu"`
	InitParsers   bool                `json:"init_parsers"`
}

type HTTPConfig struct {
	Addr           string `json:"addr"`
	ReadTimeout    string `json:"read_timeout"`
	WriteTimeout   string `json:"write_timeout"`
	IdleTimeout    string `json:"idle_timeout"`
	RequestTimeout string `json:"request_timeout"`
}

type DatabaseConfig struct {
	Primary     string            `json:"primary"`
	Secondaries map[string]string `json:"secondaries"`
}

type CORSConfig struct {
	AllowedOrigins   []string `json:"allowed_origins"`
	AllowedMethods   []string `json:"allowed_methods"`
	AllowedHeaders   []string `json:"allowed_headers"`
	ExposedHeaders   []string `json:"exposed_headers"`
	AllowCredentials bool     `json:"allow_credentials"`
	MaxAgeSeconds    int      `json:"max_age_seconds"`
}

type SessionConfig struct {
	Enabled        bool        `json:"enabled"`
	CookieName     string      `json:"cookie_name"`
	CookieDomain   string      `json:"cookie_domain"`
	Secure         bool        `json:"secure"`
	SameSite       string      `json:"same_site"`
	MaxLifeTime    int64       `json:"max_life_time"`
	MaxIdleTime    int64       `json:"max_idle_time"`
	DestroyAllTime string      `json:"destroy_all_time"`
	Redis          RedisConfig `json:"redis"`
}

type RedisConfig struct {
	Connect   string `json:"connect"`
	Namespace string `json:"namespace"`
}

type MainMenuConfig struct {
	CacheEnabled bool   `json:"cache_enabled"`
	CacheTTL     string `json:"cache_ttl"`
}

type DebugConfig struct {
	LogConfig  bool   `json:"log_config"`
	LogLevel   string `json:"log_level"`
	LogFormat  string `json:"log_format"`
	SQLQueries bool   `json:"sql_queries"`
}

type ProductImagesConfig struct {
	RootDir             string                             `json:"root_dir"`
	PublicURLPrefix     string                             `json:"public_url_prefix"`
	ServeStatic         bool                               `json:"serve_static"`
	DownloadTimeout     string                             `json:"download_timeout"`
	MaxFileSize         int64                              `json:"max_file_size"`
	AllowedContentTypes []string                           `json:"allowed_content_types"`
	Preview             ProductImagePreviewConfig          `json:"preview"`
	RemoveWatermarks    ProductImageRemoveWatermarksConfig `json:"remove_watermarks"`
	VehicleGroupPhotos  VehicleGroupPhotosConfig           `json:"vehicle_group_photos"`
}

// VehicleGroupPhotosConfig assigns permanent photo-bank codes and shared
// rendering settings to vehicle-group photo workflows.
type VehicleGroupPhotosConfig struct {
	ComparisonCode            string                           `json:"comparison_code"`
	PackagingCategory         string                           `json:"packaging_category"`
	CertificateVerticalCode   string                           `json:"certificate_vertical_code"`
	CertificateHorizontalCode string                           `json:"certificate_horizontal_code"`
	PhotoRendering            VehicleGroupPhotoRenderingConfig `json:"photo_rendering"`
	Output                    VehicleGroupPhotoOutputConfig    `json:"output"`
}

// VehicleGroupPhotoOutputConfig is the fixed canvas used for newly processed photos.
type VehicleGroupPhotoOutputConfig struct {
	Width      int    `json:"width"`
	Height     int    `json:"height"`
	Background string `json:"background"`
}

func (c VehicleGroupPhotoOutputConfig) WithDefaults() VehicleGroupPhotoOutputConfig {
	if c == (VehicleGroupPhotoOutputConfig{}) {
		return VehicleGroupPhotoOutputConfig{Width: 1200, Height: 1600, Background: "#FFFFFF"}
	}
	return c
}

func (c VehicleGroupPhotoOutputConfig) Validate() error {
	c = c.WithDefaults()
	if c.Width < 1 || c.Height < 1 || c.Width > 6000 || c.Height > 6000 || int64(c.Width)*int64(c.Height) > 40_000_000 {
		return fmt.Errorf("product_images.vehicle_group_photos.output dimensions must be positive, at most 6000 per side and 40 million pixels")
	}
	if len(c.Background) != 7 || c.Background[0] != '#' {
		return fmt.Errorf("product_images.vehicle_group_photos.output.background must be #RRGGBB")
	}
	for _, value := range c.Background[1:] {
		if !(value >= '0' && value <= '9' || value >= 'a' && value <= 'f' || value >= 'A' && value <= 'F') {
			return fmt.Errorf("product_images.vehicle_group_photos.output.background must be #RRGGBB")
		}
	}
	return nil
}

// UnmarshalJSON accepts the previous rendering key so existing deployment
// overrides survive the rename. Explicit photo_rendering fields take priority.
func (c *VehicleGroupPhotosConfig) UnmarshalJSON(data []byte) error {
	type plain VehicleGroupPhotosConfig
	next := plain(*c)
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	if legacy, ok := fields["subgroup_rendering"]; ok {
		if err := json.Unmarshal(legacy, &next.PhotoRendering); err != nil {
			return fmt.Errorf("subgroup_rendering: %w", err)
		}
	}
	if err := json.Unmarshal(data, &next); err != nil {
		return err
	}
	*c = VehicleGroupPhotosConfig(next)
	return nil
}

// VehicleGroupPhotoRenderingConfig runs deterministic, local Python/ImageMagick composition.
type VehicleGroupPhotoRenderingConfig struct {
	PythonPath     string `json:"python_path"`
	ScriptsDir     string `json:"scripts_dir"`
	MagickPath     string `json:"magick_path"`
	Timeout        string `json:"timeout"`
	MainLayoutPath string `json:"main_layout_path"`
	CarLayoutPath  string `json:"car_layout_path"`
}

type ProductImagePreviewConfig struct {
	Enabled    bool   `json:"enabled"`
	DirName    string `json:"dir_name"`
	Width      int    `json:"width"`
	Height     int    `json:"height"`
	Quality    int    `json:"quality"`
	Format     string `json:"format"`
	MagickPath string `json:"magick_path"`
}

type ProductImageRemoveWatermarksConfig struct {
	Enabled       bool                                     `json:"enabled"`
	Mode          string                                   `json:"mode"`
	Timeout       string                                   `json:"timeout"`
	Prompt        string                                   `json:"prompt"`
	Script        ProductImageRemoveWatermarksScriptConfig `json:"script"`
	API           ProductImageRemoveWatermarksAPIConfig    `json:"api"`
	MethodTimeout string                                   `json:"method_timeout"`
}

type ProductImageRemoveWatermarksScriptConfig struct {
	Path string   `json:"path"`
	Args []string `json:"args"`
}

type ProductImageRemoveWatermarksAPIConfig struct {
	URL          string `json:"url"`
	APIKey       string `json:"api_key"`
	APIKeyEnv    string `json:"api_key_env"`
	Model        string `json:"model"`
	ImageField   string `json:"image_field"`
	PromptField  string `json:"prompt_field"`
	OutputFormat string `json:"output_format"`
	Size         string `json:"size"`
	Quality      string `json:"quality"`
}

type AGC struct {
	URL                     string `json:"url"`
	Login                   string `json:"login"`
	Password                string `json:"password"`
	ReqTimeoutSec           int    `json:"requestTimeoutSec"`
	ImageDir                string `json:"imageDir"`
	CertificateDir          string `json:"certificateDir"`
	WorkerCount             int    `json:"workerCount"`
	DBWorkerCount           int    `json:"dbWorkerCount"`
	DiscontinuedWorkerCount int    `json:"discontinuedWorkerCount"`
	DBBatchSize             int    `json:"dbBatchSize"`
	DBBatchTimeoutSec       int    `json:"dbBatchTimeoutSec"`
}

func Load(path string) (Config, error) {
	if path == "" {
		path = DefaultConfigPath
	}

	body, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config %q: %w", path, err)
	}

	cfg := defaultConfig()
	if err := json.Unmarshal(body, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse config %q: %w", path, err)
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func defaultConfig() Config {
	return Config{
		HTTP: HTTPConfig{
			Addr:           "127.0.0.1:8080",
			ReadTimeout:    "15s",
			WriteTimeout:   "15s",
			IdleTimeout:    "60s",
			RequestTimeout: "120s",
		},
		CORS: CORSConfig{
			AllowedOrigins: []string{"http://localhost:3000"},
			AllowedMethods: []string{
				http.MethodGet,
				http.MethodPost,
				http.MethodPatch,
				http.MethodDelete,
				http.MethodOptions,
			},
			AllowedHeaders: []string{
				"Content-Type",
				"Authorization",
				webapp.DefaultQueryIDHeader,
			},
			ExposedHeaders: []string{
				webapp.DefaultQueryIDHeader,
			},
			AllowCredentials: true,
			MaxAgeSeconds:    86400,
		},
		Debug: DebugConfig{
			LogLevel:  "info",
			LogFormat: "text",
		},
		Session: SessionConfig{
			CookieName:     "_s",
			SameSite:       "lax",
			MaxLifeTime:    86400,
			MaxIdleTime:    3600,
			DestroyAllTime: "03:00",
			Redis: RedisConfig{
				Connect:   "127.0.0.1:6379",
				Namespace: "supplier-test",
			},
		},
		MainMenu: MainMenuConfig{
			CacheEnabled: true,
			CacheTTL:     "15m",
		},
		AGC: AGC{
			DiscontinuedWorkerCount: 5,
		},
		InitParsers: false,
		ProductImages: ProductImagesConfig{
			RootDir:         "data/product-images",
			PublicURLPrefix: "/media/product-images",
			ServeStatic:     true,
			DownloadTimeout: "30s",
			MaxFileSize:     20 * 1024 * 1024,
			AllowedContentTypes: []string{
				"image/jpeg",
				"image/png",
				"image/webp",
				"image/gif",
			},
			Preview: ProductImagePreviewConfig{
				Enabled:    true,
				DirName:    "preview",
				Width:      320,
				Height:     320,
				Quality:    85,
				Format:     "jpg",
				MagickPath: "convert",
			},
			VehicleGroupPhotos: VehicleGroupPhotosConfig{
				Output: VehicleGroupPhotoOutputConfig{Width: 1200, Height: 1600, Background: "#FFFFFF"},
				PhotoRendering: VehicleGroupPhotoRenderingConfig{
					PythonPath: "python3",
					ScriptsDir: "scripts/vehicle_group_photos",
					Timeout:    "120s",
				},
			},
			RemoveWatermarks: ProductImageRemoveWatermarksConfig{
				Enabled:       false,
				Mode:          "api",
				Timeout:       "300s",
				MethodTimeout: "400s",
				Prompt:        "Remove all repeated translucent watermark letters from the entire image. Preserve the product exactly: shape, edges, glass tint, reflections, shadows, and clean catalog background. Do not change product geometry. Do not add new text or logos. Final result must look like a clean unwatermarked product photo.",
				API: ProductImageRemoveWatermarksAPIConfig{
					URL:          "https://api.openai.com/v1/images/edits",
					APIKeyEnv:    "OPENAI_API_KEY",
					Model:        "gpt-image-2",
					ImageField:   "image[]",
					PromptField:  "prompt",
					OutputFormat: "png",
				},
			},
		},
	}
}

func (c Config) Validate() error {
	if c.HTTP.Addr == "" {
		return fmt.Errorf("http.addr is required")
	}
	if c.Database.Primary == "" {
		return fmt.Errorf("database.primary is required")
	}
	if _, err := c.HTTPReadTimeout(); err != nil {
		return err
	}
	if _, err := c.HTTPWriteTimeout(); err != nil {
		return err
	}
	if _, err := c.HTTPIdleTimeout(); err != nil {
		return err
	}
	if _, err := c.RequestTimeout(); err != nil {
		return err
	}
	if c.MainMenu.CacheEnabled {
		cacheTTL, err := c.MainMenu.CacheTTLDuration()
		if err != nil {
			return err
		}
		if cacheTTL <= 0 {
			return fmt.Errorf("main_menu.cache_ttl should be positive")
		}
	}
	if c.ProductImages.RootDir == "" {
		return fmt.Errorf("product_images.root_dir is required")
	}
	if _, err := c.ProductImages.DownloadTimeoutDuration(); err != nil {
		return err
	}
	if c.ProductImages.MaxFileSize <= 0 {
		return fmt.Errorf("product_images.max_file_size should be positive")
	}
	if _, err := c.ProductImages.VehicleGroupPhotos.PhotoRendering.TimeoutDuration(); err != nil {
		return err
	}
	if err := c.ProductImages.VehicleGroupPhotos.Output.Validate(); err != nil {
		return err
	}
	if c.ProductImages.Preview.Enabled {
		if c.ProductImages.Preview.Width <= 0 {
			return fmt.Errorf("product_images.preview.width should be positive")
		}
		if c.ProductImages.Preview.Height <= 0 {
			return fmt.Errorf("product_images.preview.height should be positive")
		}
		if c.ProductImages.Preview.Format == "" {
			return fmt.Errorf("product_images.preview.format is required")
		}
		if c.ProductImages.Preview.MagickPath == "" {
			return fmt.Errorf("product_images.preview.magick_path is required")
		}
	}
	if c.ProductImages.RemoveWatermarks.Enabled {
		if _, err := c.ProductImages.RemoveWatermarks.TimeoutDuration(); err != nil {
			return err
		}
		mode := c.ProductImages.RemoveWatermarks.Mode
		if mode == "" {
			mode = "api"
		}
		switch mode {
		case "api":
			if c.ProductImages.RemoveWatermarks.API.URL == "" {
				return fmt.Errorf("product_images.remove_watermarks.api.url is required")
			}
		case "script":
			if c.ProductImages.RemoveWatermarks.Script.Path == "" {
				return fmt.Errorf("product_images.remove_watermarks.script.path is required")
			}
		default:
			return fmt.Errorf("product_images.remove_watermarks.mode should be api or script")
		}
	}
	return nil
}

func (c DatabaseConfig) GetPrimary() string {
	return c.Primary
}

func (c DatabaseConfig) GetSecondaries() map[string]string {
	return c.Secondaries
}

func (c Config) HTTPReadTimeout() (time.Duration, error) {
	return parseDuration("http.read_timeout", c.HTTP.ReadTimeout)
}

func (c Config) HTTPWriteTimeout() (time.Duration, error) {
	return parseDuration("http.write_timeout", c.HTTP.WriteTimeout)
}

func (c Config) HTTPIdleTimeout() (time.Duration, error) {
	return parseDuration("http.idle_timeout", c.HTTP.IdleTimeout)
}

func (c Config) RequestTimeout() (time.Duration, error) {
	return parseDuration("http.request_timeout", c.HTTP.RequestTimeout)
}

func (c MainMenuConfig) CacheTTLDuration() (time.Duration, error) {
	return parseDuration("main_menu.cache_ttl", c.CacheTTL)
}

func (c ProductImagesConfig) DownloadTimeoutDuration() (time.Duration, error) {
	return parseDuration("product_images.download_timeout", c.DownloadTimeout)
}

func (c ProductImageRemoveWatermarksConfig) TimeoutDuration() (time.Duration, error) {
	return parseDuration("product_images.remove_watermarks.timeout", c.Timeout)
}

func (c VehicleGroupPhotoRenderingConfig) TimeoutDuration() (time.Duration, error) {
	if strings.TrimSpace(c.Timeout) == "" {
		return 120 * time.Second, nil
	}
	duration, err := parseDuration("product_images.vehicle_group_photos.photo_rendering.timeout", c.Timeout)
	if err != nil {
		return 0, err
	}
	if duration <= 0 {
		return 0, fmt.Errorf("product_images.vehicle_group_photos.photo_rendering.timeout must be positive")
	}
	return duration, nil
}

func (c ProductImageRemoveWatermarksConfig) MethodTimeoutDuration() (time.Duration, error) {
	return parseDuration("product_images.remove_watermarks.method_timeout", c.MethodTimeout)
}

func (c CORSConfig) WebappConfig() webapp.CORSConfig {
	return webapp.CORSConfig{
		AllowedOrigins:   c.AllowedOrigins,
		AllowedMethods:   c.AllowedMethods,
		AllowedHeaders:   c.AllowedHeaders,
		ExposedHeaders:   c.ExposedHeaders,
		AllowCredentials: c.AllowCredentials,
		MaxAgeSeconds:    c.MaxAgeSeconds,
	}
}

func (c SessionConfig) WebappConfig() websession.Config {
	return websession.Config{
		CookieName:     c.CookieName,
		CookieDomain:   c.CookieDomain,
		Secure:         c.Secure,
		HTTPOnly:       true,
		SameSite:       parseSameSite(c.SameSite),
		MaxLifeTime:    c.MaxLifeTime,
		MaxIdleTime:    c.MaxIdleTime,
		DestroyAllTime: c.DestroyAllTime,
	}
}

func (c RedisConfig) WebappConfig() websession.RedisConfig {
	return websession.RedisConfig{
		Connect:   c.Connect,
		Namespace: c.Namespace,
	}
}

func parseDuration(name string, value string) (time.Duration, error) {
	if value == "" {
		return 0, nil
	}

	duration, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", name, err)
	}

	return duration, nil
}

func parseSameSite(value string) http.SameSite {
	switch value {
	case "strict":
		return http.SameSiteStrictMode
	case "none":
		return http.SameSiteNoneMode
	case "lax", "":
		return http.SameSiteLaxMode
	default:
		return http.SameSiteLaxMode
	}
}
