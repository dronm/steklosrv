package services

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/dronm/ds/v4"

	"github.com/dronm/steklomarket/internal/apperrors"
	"github.com/dronm/steklomarket/internal/config"
	"github.com/dronm/steklomarket/internal/models"

	"github.com/dronm/session"
	"github.com/dronm/webapp"
)

const proxyAIBalanceURL = "https://api.proxyapi.ru/proxyapi/balance"

type ProxyAIService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
	Config  config.ProductImagesConfig
}

func NewProxyAIService(cfg config.ProductImagesConfig) func(ctx webapp.ServiceContext) any {
	return func(ctx webapp.ServiceContext) any {
		return &ProxyAIService{
			DB:      ctx.DB,
			Session: ctx.Session,
			QueryID: ctx.QueryID,
			Config:  cfg,
		}
	}
}

func RegisterProxyAIService(cfg config.ProductImagesConfig) {
	webapp.MustRegisterService(
		"ProxyAI",
		&ProxyAIService{},
		NewProxyAIService(cfg),
		webapp.WithCRUDNotifications(),
	)
}

func (s *ProxyAIService) Balance(ctx context.Context) (models.ProxyAIBalance, error) {
	if s.Session == nil {
		return models.ProxyAIBalance{}, apperrors.SessionRequired()
	}

	resp := models.ProxyAIBalance{}

	apiConfig := s.Config.RemoveWatermarks.API
	apiURL := strings.TrimSpace(apiConfig.URL)
	if apiURL == "" {
		return resp, webapp.Internal("product image watermark removal api url is not configured", nil)
	}

	apiKey := strings.TrimSpace(apiConfig.APIKey)
	if apiKey == "" && strings.TrimSpace(apiConfig.APIKeyEnv) != "" {
		apiKey = strings.TrimSpace(os.Getenv(strings.TrimSpace(apiConfig.APIKeyEnv)))
	}
	if apiKey == "" {
		return resp, webapp.Internal("proxyAI key is not set", map[string]any{
			"api_key_env": apiConfig.APIKeyEnv,
		})
	}

	balCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(balCtx, http.MethodGet, proxyAIBalanceURL, nil)
	if err != nil {
		return resp, fmt.Errorf("NewRequestWithContext(): %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	response, err := http.DefaultClient.Do(req)
	if err != nil {
		return resp, fmt.Errorf(
			"ProxyAIBalance request error: %w",
			err,
		)
	}
	defer response.Body.Close()

	responseBody, err := io.ReadAll(io.LimitReader(response.Body, 512))
	if err != nil {
		return resp, fmt.Errorf("read balance response: %w", err)
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return resp, fmt.Errorf("balance api returned status %d: %s", response.StatusCode, strings.TrimSpace(string(limitBytes(responseBody, 4096))))
	}

	if err := json.Unmarshal(responseBody, &resp); err != nil {
		return resp, fmt.Errorf("Unmarshal() api response :%w", err)
	}

	return resp, nil
}

/*
func (s *ProxyAIService) requireDB() error {
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}
*/
