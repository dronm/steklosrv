package services

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/dronm/webapp"
)

func (s *ProductImageService) createPreview(ctx context.Context, productID int, imageID string, storedAbs string) (string, error) {
	format := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(s.Config.Preview.Format)), ".")
	if format == "jpeg" {
		format = "jpg"
	}
	if format == "" {
		return "", webapp.Internal("product image preview format is empty", nil)
	}

	previewDirRel := path.Join("products", strconv.Itoa(productID), s.previewDirName())
	previewDirAbs := filepath.Join(s.Config.RootDir, filepath.FromSlash(previewDirRel))
	if err := os.MkdirAll(previewDirAbs, 0o755); err != nil {
		return "", fmt.Errorf("create product image preview directory: %w", err)
	}

	previewRel := path.Join(previewDirRel, imageID+"."+format)
	previewAbs := filepath.Join(s.Config.RootDir, filepath.FromSlash(previewRel))

	thumbSize := fmt.Sprintf("%dx%d>", s.Config.Preview.Width, s.Config.Preview.Height)
	quality := strconv.Itoa(s.Config.Preview.Quality)
	args := []string{
		storedAbs,
		"-auto-orient",
		"-thumbnail", thumbSize,
		"-strip",
	}
	if format == "jpg" {
		args = append(args, "-background", "white", "-alpha", "remove", "-alpha", "off")
	}
	args = append(args, "-quality", quality, previewAbs)

	cmd := exec.CommandContext(ctx, s.Config.Preview.MagickPath, args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("generate product image preview: %w: %s", err, strings.TrimSpace(string(output)))
	}

	return previewRel, nil
}

func (s *ProductImageService) previewDirName() string {
	if s.Config.Preview.DirName == "" {
		return "preview"
	}
	return s.Config.Preview.DirName
}

