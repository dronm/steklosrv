package services

import (
	"github.com/dronm/steklomarket/internal/config"
	"github.com/dronm/steklomarket/pkg/watermark"
)

func newWatermarkProcessor(images config.ProductImagesConfig) (*watermark.Processor, error) {
	timeout, err := images.RemoveWatermarks.TimeoutDuration()
	if err != nil {
		return nil, err
	}
	remove := images.RemoveWatermarks
	return watermark.New(watermark.Config{
		Mode:           remove.Mode,
		Prompt:         remove.Prompt,
		Timeout:        timeout,
		MaxInputBytes:  images.MaxFileSize,
		MaxOutputBytes: images.MaxFileSize,
		Script: watermark.ScriptConfig{
			Path: remove.Script.Path,
			Args: remove.Script.Args,
		},
		API: watermark.APIConfig{
			URL:          remove.API.URL,
			APIKey:       remove.API.APIKey,
			APIKeyEnv:    remove.API.APIKeyEnv,
			Model:        remove.API.Model,
			ImageField:   remove.API.ImageField,
			PromptField:  remove.API.PromptField,
			OutputFormat: remove.API.OutputFormat,
			Size:         remove.API.Size,
			Quality:      remove.API.Quality,
		},
	}, nil)
}
