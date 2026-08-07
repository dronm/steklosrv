package httpapi

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/dronm/modelbind"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/steklomarket/internal/services"
	"github.com/dronm/webapp"
)

func productImageRoutes(api *webapp.Group) {
	api.POST(
		"/products/{productID}/images",
		webapp.WithName("productImage.uploadFile"),
		webapp.WithPermission("productImage.create"),
		webapp.WithService("ProductImage", "UploadFile"),
		webapp.WithBinder(productImageUploadFileBinder()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.POST(
		"/products/{productID}/images/from-url",
		webapp.WithName("productImage.uploadFromURL"),
		webapp.WithPermission("productImage.create"),
		webapp.WithService("ProductImage", "UploadFromURL"),
		webapp.WithBinder(productImageUploadFromURLBinder()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/products/{productID}/images",
		webapp.WithName("productImage.list"),
		webapp.WithPermission("productImage.list"),
		webapp.WithService("ProductImage", "List"),
		webapp.WithBinder(webapp.PathValueBinder[int]("productID")),
	)

	api.DELETE(
		"/product-images/{imageID}",
		webapp.WithName("productImage.delete"),
		webapp.WithPermission("productImage.delete"),
		webapp.WithService("ProductImage", "DeleteByImageID"),
		webapp.WithBinder(webapp.PathValueBinder[string]("imageID")),
	)

	api.PATCH(
		"/product-images/{imageID}/move-up",
		webapp.WithName("productImage.moveUp"),
		webapp.WithPermission("productImage.order"),
		webapp.WithService("ProductImage", "MoveUpByImageID"),
		webapp.WithBinder(webapp.PathValueBinder[string]("imageID")),
	)

	api.PATCH(
		"/product-images/{imageID}/move-down",
		webapp.WithName("productImage.moveDown"),
		webapp.WithPermission("productImage.order"),
		webapp.WithService("ProductImage", "MoveDownByImageID"),
		webapp.WithBinder(webapp.PathValueBinder[string]("imageID")),
	)

	api.PATCH(
		"/product-images/{imageID}/remove-watermarks",
		webapp.WithName("productImage.removeWatermarks"),
		webapp.WithPermission("productImage.removeWatermarks"),
		webapp.WithTimeout(240 * time.Second),
		webapp.WithService("ProductImage", "RemoveWatermarksByImageID"),
		webapp.WithBinder(webapp.PathValueBinder[string]("imageID")),
	)
}

func productImageUploadFileBinder() webapp.Binder {
	return func(r *http.Request) (any, error) {
		productID, err := productImageProductIDFromRequest(r)
		if err != nil {
			return nil, err
		}

		file, fileHeader, err := r.FormFile("file")
		if err != nil {
			return nil, fmt.Errorf("read product image multipart file field: %w", err)
		}

		if err := validateProductIDFormValue(r, productID); err != nil {
			_ = file.Close()
			return nil, err
		}

		name := strings.TrimSpace(r.FormValue("name"))
		if name == "" && fileHeader != nil {
			name = fileHeader.Filename
		}

		contentType := ""
		sizeBytes := int64(0)
		if fileHeader != nil {
			contentType = fileHeader.Header.Get("Content-Type")
			sizeBytes = fileHeader.Size
		}

		return services.ProductImageUploadFileInput{
			ProductID:   productID,
			Name:        name,
			ContentType: contentType,
			SizeBytes:   sizeBytes,
			Reader:      file,
			Metadata: map[string]any{
				"upload_method": "multipart",
			},
		}, nil
	}
}

func productImageUploadFromURLBinder() webapp.Binder {
	return func(r *http.Request) (any, error) {
		productID, err := productImageProductIDFromRequest(r)
		if err != nil {
			return nil, err
		}

		bodyInput, err := modelbind.DecodeRequestInput[*models.ProductImageURLUploadInput](r)
		if err != nil {
			return nil, fmt.Errorf("decode product image url upload request: %w", err)
		}
		if bodyInput.Model == nil {
			return nil, fmt.Errorf("product image url upload request is empty")
		}

		if bodyInput.Model.ProductID > 0 && bodyInput.Model.ProductID != productID {
			return nil, fmt.Errorf("product_id body value does not match productID path value")
		}

		bodyInput.Model.ProductID = productID
		if err := bodyInput.Validate(false); err != nil {
			return nil, fmt.Errorf("validate product image url upload request: %w", err)
		}

		return *bodyInput.Model, nil
	}
}

func productImageProductIDFromRequest(r *http.Request) (int, error) {
	value := strings.TrimSpace(r.PathValue("productID"))
	if value == "" {
		return 0, fmt.Errorf("productID path value is required")
	}

	productID, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("productID path value should be integer: %w", err)
	}
	if productID <= 0 {
		return 0, fmt.Errorf("productID path value should be positive")
	}

	return productID, nil
}

func validateProductIDFormValue(r *http.Request, productID int) error {
	value := strings.TrimSpace(r.FormValue("product_id"))
	if value == "" {
		return nil
	}

	formProductID, err := strconv.Atoi(value)
	if err != nil {
		return fmt.Errorf("product_id form value should be integer: %w", err)
	}
	if formProductID != productID {
		return fmt.Errorf("product_id form value does not match productID path value")
	}

	return nil
}
