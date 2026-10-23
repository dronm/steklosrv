package services

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/dronm/ds/v4"
	"github.com/dronm/session"
	"github.com/dronm/steklomarket/internal/apperrors"
	"github.com/dronm/steklomarket/internal/config"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

const (
	vehicleGroupComparisonCodeDefault        = "comparison_manufacturers"
	vehicleGroupPackagingCategoryDefault     = "packed_glass"
	vehicleGroupCertificateVerticalDefault   = "certificate_vertical"
	vehicleGroupCertificateHorizontalDefault = "certificate_horizontal"
)

type VehicleGroupPhotoService struct {
	DB           ds.Provider
	Session      session.Session
	ImagesConfig config.ProductImagesConfig
	AGCConfig    config.AGC
	Assets       *MediaAssetService
}

func RegisterVehicleGroupPhotoService(images config.ProductImagesConfig, agc config.AGC) {
	webapp.MustRegisterService(
		"VehicleGroupPhoto",
		&VehicleGroupPhotoService{},
		func(ctx webapp.ServiceContext) any {
			return &VehicleGroupPhotoService{
				DB:           ctx.DB,
				Session:      ctx.Session,
				ImagesConfig: images,
				AGCConfig:    agc,
				Assets: &MediaAssetService{
					DB:      ctx.DB,
					Session: ctx.Session,
					QueryID: ctx.QueryID,
					Config:  images,
				},
			}
		},
	)
}

func (s *VehicleGroupPhotoService) ready() error {
	if s.Session == nil {
		return apperrors.SessionRequired()
	}
	if s.DB == nil || s.Assets == nil {
		return webapp.Internal("vehicle group photo service is not initialized", nil)
	}
	return nil
}

func (s *VehicleGroupPhotoService) Detail(ctx context.Context, groupID int) (*models.VehicleGroupPhotos, error) {
	if err := s.ready(); err != nil {
		return nil, err
	}
	if groupID <= 0 {
		return nil, webapp.BadRequest("vehicle group id is required", nil)
	}
	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, fmt.Errorf("get photo detail connection: %w", err)
	}
	defer s.DB.Release(poolConn, connID)
	conn := poolConn.Conn()

	result := &models.VehicleGroupPhotos{
		VehicleGroupID:      groupID,
		CertificateBindings: make([]models.VehicleGroupCertificateBinding, 0),
	}
	if err := conn.QueryRow(ctx, `
		SELECT COALESCE(settings.logo, false) AS logo
		FROM public.vehicle_groups AS group_row
		LEFT JOIN public.vehicle_group_photo_settings AS settings
			ON settings.vehicle_group_id = group_row.id
		WHERE group_row.id = $1
	`, groupID).Scan(&result.Logo); err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("vehicle group not found", map[string]any{"id": groupID})
		}
		return nil, fmt.Errorf("load photo settings: %w", err)
	}

	rows, err := conn.Query(ctx, `
		SELECT slot.slot, slot.media_asset_id, slot.source_code,
			slot.source_kind, slot.generated_at,
			asset.stored_path,
			COALESCE(NULLIF(asset.preview_path, ''), asset.stored_path)
		FROM public.vehicle_group_photo_slots AS slot
		JOIN public.media_assets AS asset ON asset.id = slot.media_asset_id
		WHERE slot.vehicle_group_id = $1
	`, groupID)
	if err != nil {
		return nil, fmt.Errorf("load group photo slots: %w", err)
	}
	for rows.Next() {
		var slotName, storedPath, previewPath string
		var slot models.VehicleGroupPhotoSlot
		if err := rows.Scan(&slotName, &slot.MediaAssetID, &slot.SourceCode,
			&slot.SourceKind, &slot.GeneratedAt, &storedPath, &previewPath); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan group photo slot: %w", err)
		}
		slot.ImageURL = s.Assets.publicURL(storedPath)
		slot.PreviewURL = s.Assets.publicURL(previewPath)
		switch slotName {
		case "comparison":
			result.Comparison = &slot
		case "packaging":
			result.Packaging = &slot
		case "certificate":
			result.Certificate = &slot
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("read group photo slots: %w", err)
	}
	rows.Close()

	rows, err = conn.Query(ctx, `
		SELECT binding.id, product.id, product.article_num,
			CASE WHEN product.product_source = 'agc_catalogue'
				THEN product.product_source_code ELSE '' END,
			COALESCE(NULLIF(btrim(agc.attrs #>> '{certificate,src}'), ''), '') <> '',
			photo.media_asset_id, photo.source_code, photo.source_kind,
			photo.generated_at,
			asset.stored_path,
			COALESCE(NULLIF(asset.preview_path, ''), asset.stored_path)
		FROM public.product_vehicle_groups AS binding
		JOIN public.products AS product ON product.id = binding.product_id
		LEFT JOIN public.products_agc AS agc
			ON product.product_source = 'agc_catalogue'
			AND agc.agc_code = product.product_source_code
		LEFT JOIN public.vehicle_group_certificate_photos AS photo
			ON photo.binding_id = binding.id
		LEFT JOIN public.media_assets AS asset ON asset.id = photo.media_asset_id
		WHERE binding.vehicle_group_id = $1
		ORDER BY product.article_num, product.id, binding.id
	`, groupID)
	if err != nil {
		return nil, fmt.Errorf("load certificate candidates: %w", err)
	}
	for rows.Next() {
		var item models.VehicleGroupCertificateBinding
		var assetID, sourceCode, sourceKind, storedPath, previewPath *string
		var generatedAtValue *time.Time
		if err := rows.Scan(&item.BindingID, &item.ProductID, &item.Article, &item.AGCCode,
			&item.HasCertificate, &assetID, &sourceCode, &sourceKind,
			&generatedAtValue, &storedPath, &previewPath); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan certificate candidate: %w", err)
		}
		if assetID != nil && sourceCode != nil && sourceKind != nil && generatedAtValue != nil && storedPath != nil && previewPath != nil {
			item.Photo = &models.VehicleGroupPhotoSlot{
				MediaAssetID: *assetID,
				ImageURL:     s.Assets.publicURL(*storedPath),
				PreviewURL:   s.Assets.publicURL(*previewPath),
				SourceCode:   *sourceCode,
				SourceKind:   *sourceKind,
				GeneratedAt:  *generatedAtValue,
			}
		}
		result.CertificateBindings = append(result.CertificateBindings, item)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("read certificate candidates: %w", err)
	}
	rows.Close()
	return result, nil
}

func (s *VehicleGroupPhotoService) Settings(ctx context.Context, input models.VehicleGroupPhotoSettingsRequest) (*models.VehicleGroupPhotos, error) {
	if err := s.ready(); err != nil {
		return nil, err
	}
	if _, err := s.Detail(ctx, input.VehicleGroupID); err != nil {
		return nil, err
	}
	if input.Logo == nil {
		return nil, webapp.BadRequest("logo setting is required", nil)
	}
	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, fmt.Errorf("get settings connection: %w", err)
	}
	// Release this connection before Detail acquires another one.
	err = s.savePhotoSettings(ctx, poolConn.Conn(), input)
	s.DB.Release(poolConn, connID)
	if err != nil {
		return nil, fmt.Errorf("save photo settings: %w", err)
	}
	return s.Detail(ctx, input.VehicleGroupID)
}

type vehiclePhotoBankSource struct {
	Code       string
	AssetID    string
	StoredPath string
}

type vehiclePhotoBindingSource struct {
	CertificateSrc      string
	CertificateNumber   string
	CertificateFileName string
}

func (s *VehicleGroupPhotoService) Process(ctx context.Context, input models.VehicleGroupPhotoActionRequest) (*models.VehicleGroupPhotos, error) {
	if err := s.ready(); err != nil {
		return nil, err
	}
	if err := validateVehicleGroupPhotoAction(input); err != nil {
		return nil, err
	}
	state, err := s.Detail(ctx, input.VehicleGroupID)
	if err != nil {
		return nil, err
	}

	var source vehiclePhotoBankSource
	var sourceKind string
	var certificateFileName string
	var certificateNumber, certificateSrc string
	if input.Slot == "certificate" {
		if input.BindingID == 0 && len(state.CertificateBindings) > 0 {
			return nil, webapp.BadRequest("Выберите артикул для загрузки сертификата.", nil)
		}
		var binding vehiclePhotoBindingSource
		var loadErr error
		if input.BindingID > 0 {
			binding, loadErr = s.binding(ctx, input.VehicleGroupID, input.BindingID)
		}
		if loadErr != nil {
			return nil, loadErr
		}
		if binding.CertificateSrc != "" {
			certificateNumber, certificateSrc = binding.CertificateNumber, binding.CertificateSrc
			if binding.CertificateFileName == "" {
				return nil, webapp.BadRequest("AGC certificate is known but has not been downloaded", map[string]any{"binding_id": input.BindingID})
			}
			certificateFileName, err = s.safeCertificateFile(binding.CertificateFileName)
			if err != nil {
				return nil, err
			}
			source, err = s.fixedBankSource(ctx, photoCode(s.ImagesConfig.VehicleGroupPhotos.CertificateVerticalCode, vehicleGroupCertificateVerticalDefault))
			sourceKind = "agc_certificate"
		} else {
			source, err = s.fixedBankSource(ctx, photoCode(s.ImagesConfig.VehicleGroupPhotos.CertificateHorizontalCode, vehicleGroupCertificateHorizontalDefault))
			sourceKind = "fallback"
		}
	} else if input.Slot == "comparison" {
		source, err = s.fixedBankSource(ctx, photoCode(s.ImagesConfig.VehicleGroupPhotos.ComparisonCode, vehicleGroupComparisonCodeDefault))
		sourceKind = "photo_bank"
	} else {
		source, err = s.packagingBankSource(ctx, input.VehicleGroupID)
		sourceKind = "photo_bank"
	}
	if err != nil {
		return nil, err
	}

	assetID := source.AssetID
	createdAssetID := ""
	var packagingInputs *packagingPhotoInputs
	if input.Slot == "packaging" && state.Logo {
		var upload MediaAssetUploadFileInput
		upload, packagingInputs, err = s.composePackagingPhoto(ctx, input.VehicleGroupID, source)
		if err != nil {
			return nil, err
		}
		asset, err := s.Assets.UploadFile(ctx, upload)
		if err != nil {
			return nil, fmt.Errorf("save framed packaging photo: %w", err)
		}
		assetID, createdAssetID, sourceKind = asset.ID, asset.ID, "framed_photo_bank"
	}
	if sourceKind == "agc_certificate" {
		backgroundPath, err := safeVehiclePhotoFile(s.ImagesConfig.RootDir, source.StoredPath)
		if err != nil {
			return nil, err
		}
		composed, err := composeVehicleGroupCertificate(ctx, s.ImagesConfig.Preview.MagickPath, backgroundPath, certificateFileName)
		if err != nil {
			return nil, fmt.Errorf("compose AGC certificate: %w", err)
		}
		upload := MediaAssetUploadFileInput{
			Name:        fmt.Sprintf("Certificate for vehicle group %d binding %d", input.VehicleGroupID, input.BindingID),
			IsActive:    true,
			FileName:    "certificate.png",
			ContentType: "image/png",
			SizeBytes:   int64(len(composed)),
			Reader:      bytes.NewReader(composed),
			Metadata: map[string]any{
				"origin":             "vehicle_group_photo",
				"bank_code":          source.Code,
				"binding_id":         input.BindingID,
				"certificate_number": certificateNumber,
				"certificate_src":    certificateSrc,
			},
		}
		upload, err = s.normalizeGroupPhotoUpload(ctx, upload)
		if err != nil {
			return nil, err
		}
		asset, err := s.Assets.UploadFile(ctx, upload)
		if err != nil {
			return nil, fmt.Errorf("save composed certificate: %w", err)
		}
		assetID, createdAssetID = asset.ID, asset.ID
	}
	if createdAssetID == "" {
		upload, err := s.normalizedBankPhotoUpload(ctx, input.VehicleGroupID, source)
		if err != nil {
			return nil, err
		}
		asset, err := s.Assets.UploadFile(ctx, upload)
		if err != nil {
			return nil, err
		}
		assetID, createdAssetID = asset.ID, asset.ID
	}
	var previousID, previousKind string
	if input.Slot == "certificate" && input.BindingID > 0 {
		previousID, previousKind, err = s.saveCertificateSlot(ctx, input.BindingID, assetID, source.Code, sourceKind, certificateNumber, certificateSrc)
	} else {
		previousID, previousKind, err = s.saveGroupSlot(ctx, input.VehicleGroupID, input.Slot, assetID, source.Code, sourceKind, packagingInputs)
	}
	if err != nil {
		if createdAssetID != "" {
			s.cleanupGeneratedPhotoAsset(createdAssetID)
		}
		return nil, err
	}
	if previousID != assetID {
		s.cleanupGroupPhotoAsset(previousID, previousKind)
	}
	return s.Detail(ctx, input.VehicleGroupID)
}

func (s *VehicleGroupPhotoService) Delete(ctx context.Context, input models.VehicleGroupPhotoActionRequest) (*models.VehicleGroupPhotos, error) {
	if err := s.ready(); err != nil {
		return nil, err
	}
	if err := validateVehicleGroupPhotoAction(input); err != nil {
		return nil, err
	}
	if _, err := s.Detail(ctx, input.VehicleGroupID); err != nil {
		return nil, err
	}
	if input.Slot == "certificate" && input.BindingID > 0 {
		if _, err := s.binding(ctx, input.VehicleGroupID, input.BindingID); err != nil {
			return nil, err
		}
	}
	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, fmt.Errorf("get photo delete connection: %w", err)
	}
	var oldID, oldKind string
	if input.Slot == "certificate" && input.BindingID > 0 {
		err = poolConn.Conn().QueryRow(ctx, `
			DELETE FROM public.vehicle_group_certificate_photos
			WHERE binding_id = $1
			RETURNING media_asset_id, source_kind
		`, input.BindingID).Scan(&oldID, &oldKind)
	} else {
		err = poolConn.Conn().QueryRow(ctx, `
			DELETE FROM public.vehicle_group_photo_slots
			WHERE vehicle_group_id = $1 AND slot = $2
			RETURNING media_asset_id, source_kind
		`, input.VehicleGroupID, input.Slot).Scan(&oldID, &oldKind)
	}
	s.DB.Release(poolConn, connID)
	if err != nil && !errors.Is(err, ds.ErrNoRows) {
		return nil, fmt.Errorf("clear photo slot: %w", err)
	}
	s.cleanupGroupPhotoAsset(oldID, oldKind)
	return s.Detail(ctx, input.VehicleGroupID)
}

func validateVehicleGroupPhotoAction(input models.VehicleGroupPhotoActionRequest) error {
	if input.VehicleGroupID <= 0 {
		return webapp.BadRequest("vehicle group id is required", nil)
	}
	switch input.Slot {
	case "comparison", "packaging":
		if input.BindingID != 0 {
			return webapp.BadRequest("binding_id is only valid for certificate", nil)
		}
	case "certificate":
		if input.BindingID < 0 {
			return webapp.BadRequest("binding_id cannot be negative", nil)
		}
	default:
		return webapp.BadRequest("unknown photo slot", map[string]any{"slot": input.Slot})
	}
	return nil
}

func photoCode(value, fallback string) string {
	if value = strings.TrimSpace(value); value != "" {
		return value
	}
	return fallback
}

func (s *VehicleGroupPhotoService) fixedBankSource(ctx context.Context, code string) (vehiclePhotoBankSource, error) {
	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return vehiclePhotoBankSource{}, fmt.Errorf("get bank source connection: %w", err)
	}
	defer s.DB.Release(poolConn, connID)
	var source vehiclePhotoBankSource
	err = poolConn.Conn().QueryRow(ctx, `
		SELECT entry.code, asset.id, asset.stored_path
		FROM public.media_bank_entries AS entry
		JOIN public.media_assets AS asset ON asset.id = entry.media_asset_id
		WHERE entry.code = $1 AND entry.is_active AND asset.is_active
	`, code).Scan(&source.Code, &source.AssetID, &source.StoredPath)
	if errors.Is(err, ds.ErrNoRows) {
		return source, webapp.BadRequest("required active photo-bank entry is missing", map[string]any{"code": code})
	}
	if err != nil {
		return source, fmt.Errorf("resolve photo-bank code %s: %w", code, err)
	}
	return source, nil
}

func (s *VehicleGroupPhotoService) packagingBankSource(ctx context.Context, groupID int) (vehiclePhotoBankSource, error) {
	category := photoCode(s.ImagesConfig.VehicleGroupPhotos.PackagingCategory, vehicleGroupPackagingCategoryDefault)
	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return vehiclePhotoBankSource{}, fmt.Errorf("get packaging source connection: %w", err)
	}
	defer s.DB.Release(poolConn, connID)
	var source vehiclePhotoBankSource
	err = poolConn.Conn().QueryRow(ctx, `
		SELECT entry.code, asset.id, asset.stored_path
		FROM public.media_bank_entries AS entry
		JOIN public.media_assets AS asset ON asset.id = entry.media_asset_id
		LEFT JOIN public.vehicle_group_photo_slots AS previous
			ON previous.vehicle_group_id = $1 AND previous.slot = 'packaging'
		JOIN public.media_bank_entry_categories AS category ON category.id = entry.media_bank_entry_category_id
		WHERE category.code = $2 AND entry.is_active AND asset.is_active
		ORDER BY entry.code = previous.source_code, random()
		LIMIT 1
	`, groupID, category).Scan(&source.Code, &source.AssetID, &source.StoredPath)
	if errors.Is(err, ds.ErrNoRows) {
		return source, webapp.BadRequest("no active packaging photos in photo bank", map[string]any{"category_code": category})
	}
	if err != nil {
		return source, fmt.Errorf("select packaging photo: %w", err)
	}
	return source, nil
}

func (s *VehicleGroupPhotoService) binding(ctx context.Context, groupID, bindingID int) (vehiclePhotoBindingSource, error) {
	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return vehiclePhotoBindingSource{}, fmt.Errorf("get binding connection: %w", err)
	}
	defer s.DB.Release(poolConn, connID)
	var source vehiclePhotoBindingSource
	err = poolConn.Conn().QueryRow(ctx, `
		SELECT COALESCE(NULLIF(btrim(agc.attrs #>> '{certificate,src}'), ''), ''),
			COALESCE(NULLIF(btrim(agc.attrs #>> '{certificate,number}'), ''), ''),
			COALESCE(NULLIF(btrim(agc.attrs #>> '{certificate,file_name}'), ''), '')
		FROM public.product_vehicle_groups AS binding
		JOIN public.products AS product ON product.id = binding.product_id
		LEFT JOIN public.products_agc AS agc
			ON product.product_source = 'agc_catalogue'
			AND agc.agc_code = product.product_source_code
		WHERE binding.id = $1 AND binding.vehicle_group_id = $2
	`, bindingID, groupID).Scan(&source.CertificateSrc, &source.CertificateNumber, &source.CertificateFileName)
	if errors.Is(err, ds.ErrNoRows) {
		return source, webapp.NotFound("product binding not found in vehicle group", map[string]any{"binding_id": bindingID, "vehicle_group_id": groupID})
	}
	if err != nil {
		return source, fmt.Errorf("load bound product certificate: %w", err)
	}
	return source, nil
}

func (s *VehicleGroupPhotoService) saveGroupSlot(ctx context.Context, groupID int, slotName, assetID, sourceCode, sourceKind string, inputs *packagingPhotoInputs) (string, string, error) {
	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return "", "", fmt.Errorf("get group slot connection: %w", err)
	}
	defer s.DB.Release(poolConn, connID)
	tx, err := poolConn.Conn().Begin(ctx)
	if err != nil {
		return "", "", err
	}
	defer tx.Rollback(ctx)
	var id int
	if err := tx.QueryRow(ctx, `SELECT id FROM public.vehicle_groups WHERE id = $1 FOR UPDATE`, groupID).Scan(&id); err != nil {
		return "", "", err
	}
	if slotName == "certificate" {
		var hasBindings bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM public.product_vehicle_groups WHERE vehicle_group_id = $1)`, groupID).Scan(&hasBindings); err != nil {
			return "", "", err
		}
		if hasBindings {
			return "", "", webapp.BadRequest("Выберите артикул для загрузки сертификата.", nil)
		}
	}
	if inputs != nil {
		if err := s.verifyPackagingInputs(ctx, tx, inputs); err != nil {
			return "", "", err
		}
	}
	if slotName == "packaging" {
		var logo bool
		if err := tx.QueryRow(ctx, `SELECT COALESCE((SELECT logo FROM public.vehicle_group_photo_settings WHERE vehicle_group_id = $1), false)`, groupID).Scan(&logo); err != nil {
			return "", "", err
		}
		if logo != (inputs != nil) {
			return "", "", webapp.BadRequest("Настройка логотипа изменилась во время обработки. Повторите загрузку.", nil)
		}
	}
	var previousID, previousKind string
	err = tx.QueryRow(ctx, `
		WITH previous AS (
			SELECT media_asset_id, source_kind
			FROM public.vehicle_group_photo_slots
			WHERE vehicle_group_id = $1 AND slot = $2
		), saved AS (
			INSERT INTO public.vehicle_group_photo_slots
				(vehicle_group_id, slot, media_asset_id, source_code, source_kind)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (vehicle_group_id, slot) DO UPDATE
			SET media_asset_id = EXCLUDED.media_asset_id,
				source_code = EXCLUDED.source_code,
				source_kind = EXCLUDED.source_kind,
				generated_at = now()
			RETURNING 1
		)
		SELECT COALESCE((SELECT media_asset_id FROM previous), '') AS previous_id,
			COALESCE((SELECT source_kind FROM previous), '') AS previous_kind
		FROM saved
	`, groupID, slotName, assetID, sourceCode, sourceKind).Scan(&previousID, &previousKind)
	if err != nil {
		return "", "", fmt.Errorf("save group photo slot: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return "", "", err
	}
	return previousID, previousKind, nil
}

func (s *VehicleGroupPhotoService) saveCertificateSlot(ctx context.Context, bindingID int, assetID, sourceCode, sourceKind, certificateNumber, certificateSrc string) (string, string, error) {
	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return "", "", fmt.Errorf("get certificate slot connection: %w", err)
	}
	defer s.DB.Release(poolConn, connID)
	var previousID, previousKind string
	err = poolConn.Conn().QueryRow(ctx, `
		WITH previous AS (
			SELECT media_asset_id, source_kind
			FROM public.vehicle_group_certificate_photos
			WHERE binding_id = $1
		), saved AS (
			INSERT INTO public.vehicle_group_certificate_photos
				(binding_id, media_asset_id, source_code, source_kind, certificate_number, certificate_src)
			VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (binding_id) DO UPDATE
			SET media_asset_id = EXCLUDED.media_asset_id,
				source_code = EXCLUDED.source_code,
				source_kind = EXCLUDED.source_kind,
				certificate_number = EXCLUDED.certificate_number,
				certificate_src = EXCLUDED.certificate_src,
				generated_at = now()
			RETURNING 1
		)
		SELECT COALESCE((SELECT media_asset_id FROM previous), ''),
			COALESCE((SELECT source_kind FROM previous), '')
		FROM saved
	`, bindingID, assetID, sourceCode, sourceKind, certificateNumber, certificateSrc).Scan(&previousID, &previousKind)
	if err != nil {
		return "", "", fmt.Errorf("save certificate photo slot: %w", err)
	}
	return previousID, previousKind, nil
}

func (s *VehicleGroupPhotoService) tryDeleteGeneratedAsset(ctx context.Context, id string) {
	// Referenced images remain intact. The asset service enforces usage checks.
	_, _ = s.Assets.Delete(ctx, id)
}

func (s *VehicleGroupPhotoService) safeCertificateFile(fileName string) (string, error) {
	dir := s.AGCConfig.CertificateDir
	if dir == "" {
		dir = filepath.Join(filepath.Dir(s.AGCConfig.ImageDir), "agc-certificates")
	}
	if dir == "" || fileName == "" {
		return "", webapp.BadRequest("AGC certificate file is unavailable", nil)
	}
	root, err := filepath.Abs(dir)
	if err != nil {
		return "", fmt.Errorf("resolve certificate directory: %w", err)
	}
	filename, err := filepath.Abs(fileName)
	if err != nil {
		return "", fmt.Errorf("resolve certificate file: %w", err)
	}
	if !pathInside(root, filename) {
		return "", webapp.BadRequest("AGC certificate path is outside configured directory", nil)
	}
	rootReal, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", fmt.Errorf("inspect certificate directory: %w", err)
	}
	fileReal, err := filepath.EvalSymlinks(filename)
	if err != nil {
		return "", webapp.BadRequest("AGC certificate file is unavailable", nil)
	}
	if !pathInside(rootReal, fileReal) {
		return "", webapp.BadRequest("AGC certificate path leaves configured directory", nil)
	}
	info, err := os.Stat(fileReal)
	if err != nil || !info.Mode().IsRegular() {
		return "", webapp.BadRequest("AGC certificate file is unavailable", nil)
	}
	file, err := os.Open(fileReal)
	if err != nil {
		return "", fmt.Errorf("open AGC certificate file: %w", err)
	}
	defer file.Close()
	header := make([]byte, 5)
	if _, err := io.ReadFull(file, header); err != nil || !bytes.Equal(header, []byte("%PDF-")) {
		return "", webapp.BadRequest("AGC certificate file is not a PDF", nil)
	}
	return fileReal, nil
}

func safeVehiclePhotoFile(root, storedPath string) (string, error) {
	if storedPath == "" || filepath.IsAbs(storedPath) ||
		filepath.Clean(storedPath) != storedPath || strings.HasPrefix(storedPath, "..") {
		return "", webapp.BadRequest("photo-bank asset has an invalid storage path", nil)
	}
	rootAbs, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	filename := filepath.Join(rootAbs, filepath.FromSlash(storedPath))
	if !pathInside(rootAbs, filename) {
		return "", webapp.BadRequest("photo-bank asset path is outside media root", nil)
	}
	rootReal, err := filepath.EvalSymlinks(rootAbs)
	if err != nil {
		return "", fmt.Errorf("inspect media root: %w", err)
	}
	fileReal, err := filepath.EvalSymlinks(filename)
	if err != nil {
		return "", webapp.BadRequest("photo-bank asset file is unavailable", nil)
	}
	if !pathInside(rootReal, fileReal) {
		return "", webapp.BadRequest("photo-bank asset path leaves media root", nil)
	}
	info, err := os.Stat(fileReal)
	if err != nil || !info.Mode().IsRegular() {
		return "", webapp.BadRequest("photo-bank asset file is unavailable", nil)
	}
	return fileReal, nil
}

func pathInside(root, filename string) bool {
	rel, err := filepath.Rel(root, filename)
	return err == nil && rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
