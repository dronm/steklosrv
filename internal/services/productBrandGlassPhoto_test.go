package services

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/dronm/steklomarket/internal/config"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestProductBrandGlassPhotoDuplicateIsConflict(t *testing.T) {
	dbError := &pgconn.PgError{Code: "23505", ConstraintName: "product_brand_glass_photos_options_uidx"}
	err := productBrandGlassPhotoWriteError("insert", fmt.Errorf("database insert: %w", dbError))
	var httpError webapp.HTTPError
	if !errors.As(err, &httpError) || httpError.StatusCode() != http.StatusConflict {
		t.Fatalf("duplicate options must report HTTP 409: %v", err)
	}
	other := &pgconn.PgError{Code: "23503"}
	if err := productBrandGlassPhotoWriteError("update", other); !errors.Is(err, other) {
		t.Fatalf("other database errors must retain their cause: %v", err)
	}
}

func TestProductBrandGlassPhotoResponseOptionalMedia(t *testing.T) {
	service := ProductBrandGlassPhotoService{Config: config.ProductImagesConfig{PublicURLPrefix: "/images/"}}
	empty := service.toResponse(&models.ProductBrandGlassPhotoList{ID: 1, PhotoColor: models.PhotoColorAthermal})
	if empty.MediaAssetID != nil || empty.StoredURL != "" || empty.PreviewURL != "" || empty.MediaAssetIsActive {
		t.Fatalf("record without an asset must preserve null and omit URLs: %#v", empty)
	}
	assetID := "shared_image"
	preview := "assets/shared_image/preview.png"
	loaded := service.toResponse(&models.ProductBrandGlassPhotoList{
		ID: 2, MediaAssetID: &assetID, StoredPath: "assets/shared_image/original.png",
		PreviewPath: &preview, MediaAssetIsActive: true,
	})
	if loaded.StoredURL != "/images/assets/shared_image/original.png" || loaded.PreviewURL != "/images/assets/shared_image/preview.png" {
		t.Fatalf("image URLs must use the configured public prefix: %#v", loaded)
	}
}
