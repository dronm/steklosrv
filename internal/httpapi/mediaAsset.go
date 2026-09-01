package httpapi

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/steklomarket/internal/services"
	"github.com/dronm/webapp"
)

func mediaAssetRoutes(api *webapp.Group) {
	api.POST(
		"/media-assets",
		webapp.WithName("mediaAsset.create"),
		webapp.WithPermission("mediaAsset.create"),
		webapp.WithService("MediaAsset", "UploadFile"),
		webapp.WithBinder(mediaAssetUploadFileBinder()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/media-assets",
		webapp.WithName("mediaAsset.list"),
		webapp.WithPermission("mediaAsset.list"),
		webapp.WithService("MediaAsset", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/media-assets/{id}",
		webapp.WithName("mediaAsset.detail"),
		webapp.WithPermission("mediaAsset.detail"),
		webapp.WithService("MediaAsset", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[string]("id")),
	)

	api.PATCH(
		"/media-assets/{id}",
		webapp.WithName("mediaAsset.update"),
		webapp.WithPermission("mediaAsset.update"),
		webapp.WithService("MediaAsset", "Update"),
		webapp.WithBinder(webapp.UpdateByPathKeysBinder[*models.MediaAssetKey, *models.MediaAssetPatch]("id")),
	)

	api.POST(
		"/media-assets/{id}/file",
		webapp.WithName("mediaAsset.replaceFile"),
		webapp.WithPermission("mediaAsset.update"),
		webapp.WithService("MediaAsset", "ReplaceFile"),
		webapp.WithBinder(mediaAssetReplaceFileBinder()),
	)

	api.DELETE(
		"/media-assets/{id}",
		webapp.WithName("mediaAsset.delete"),
		webapp.WithPermission("mediaAsset.delete"),
		webapp.WithService("MediaAsset", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[string]("id")),
	)
}

func mediaAssetUploadFileBinder() webapp.Binder {
	return func(r *http.Request) (any, error) {
		file, header, err := r.FormFile("file")
		if err != nil {
			return nil, fmt.Errorf("read media asset multipart file field: %w", err)
		}

		isActive, err := mediaAssetFormBool(r.FormValue("is_active"), true)
		if err != nil {
			_ = file.Close()
			return nil, err
		}

		fileName := ""
		contentType := ""
		sizeBytes := int64(0)
		if header != nil {
			fileName = header.Filename
			contentType = header.Header.Get("Content-Type")
			sizeBytes = header.Size
		}

		return services.MediaAssetUploadFileInput{
			Name:        strings.TrimSpace(r.FormValue("name")),
			Description: strings.TrimSpace(r.FormValue("description")),
			IsActive:   isActive,
			FileName:    fileName,
			ContentType: contentType,
			SizeBytes:   sizeBytes,
			Reader:      file,
			Metadata: map[string]any{
				"upload_method": "multipart",
			},
		}, nil
	}
}

func mediaAssetReplaceFileBinder() webapp.Binder {
	return func(r *http.Request) (any, error) {
		id := strings.TrimSpace(r.PathValue("id"))
		if id == "" {
			return nil, fmt.Errorf("media asset id path value is required")
		}

		file, header, err := r.FormFile("file")
		if err != nil {
			return nil, fmt.Errorf("read media asset replacement file field: %w", err)
		}

		fileName := ""
		contentType := ""
		sizeBytes := int64(0)
		if header != nil {
			fileName = header.Filename
			contentType = header.Header.Get("Content-Type")
			sizeBytes = header.Size
		}

		return services.MediaAssetReplaceFileInput{
			ID:          id,
			FileName:    fileName,
			ContentType: contentType,
			SizeBytes:   sizeBytes,
			Reader:      file,
			Metadata: map[string]any{
				"upload_method": "multipart",
			},
		}, nil
	}
}

func mediaAssetFormBool(value string, fallback bool) (bool, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return fallback, nil
	}

	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("is_active form value should be boolean: %w", err)
	}

	return parsed, nil
}
