package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/dronm/ds/v4"
	"github.com/dronm/steklomarket/pkg/photocompose"
	"github.com/dronm/steklomarket/pkg/photoframe"
	"github.com/dronm/webapp"
)

func (s *VehicleGroupPhotoService) photoOutputFormat() photoframe.Format {
	output := s.ImagesConfig.VehicleGroupPhotos.Output.WithDefaults()
	return photoframe.Format{Width: output.Width, Height: output.Height, Background: output.Background}
}

type PhotoFrameSize struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

type PhotoOutputFormatResponse struct {
	photoframe.Format
	MainFrame *PhotoFrameSize `json:"main_frame,omitempty"`
}

func (s *VehicleGroupPhotoService) mainPhotoFrameFormat() (photoframe.Format, error) {
	rendering := s.ImagesConfig.VehicleGroupPhotos.PhotoRendering
	filename := rendering.MainLayoutPath
	if filename == "" {
		directory := rendering.ScriptsDir
		if directory == "" {
			directory = "scripts/vehicle_group_photos"
		}
		filename = filepath.Join(directory, "main-layout.json")
	}
	file, err := os.Open(filename)
	if err != nil {
		return photoframe.Format{}, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return photoframe.Format{}, err
	}
	if !info.Mode().IsRegular() || info.Size() < 1 || info.Size() > 1<<20 {
		return photoframe.Format{}, fmt.Errorf("invalid main layout file size")
	}
	data, err := io.ReadAll(io.LimitReader(file, (1<<20)+1))
	if err != nil || len(data) > 1<<20 {
		return photoframe.Format{}, fmt.Errorf("cannot read main layout")
	}
	var layout struct {
		Version int            `json:"version"`
		Canvas  PhotoFrameSize `json:"canvas"`
		Subject struct {
			X      int `json:"x"`
			Y      int `json:"y"`
			Width  int `json:"width"`
			Height int `json:"height"`
		} `json:"subject"`
	}
	if err := json.Unmarshal(data, &layout); err != nil {
		return photoframe.Format{}, err
	}
	box := layout.Subject
	if layout.Version != 1 || layout.Canvas.Width != 1200 || layout.Canvas.Height != 1600 || box.X < 0 || box.Y < 0 || box.Width < 1 || box.Height < 1 || box.X > layout.Canvas.Width-box.Width || box.Y > layout.Canvas.Height-box.Height {
		return photoframe.Format{}, fmt.Errorf("invalid main layout photo rectangle")
	}
	format := s.photoOutputFormat()
	format.Width, format.Height = box.Width, box.Height
	return format, nil
}

func (s *VehicleGroupPhotoService) sourcePhotoFormat(slot string) (photoframe.Format, error) {
	if slot != "main" {
		return s.photoOutputFormat(), nil
	}
	format, err := s.mainPhotoFrameFormat()
	if err != nil {
		return photoframe.Format{}, webapp.BadRequest("Не удалось загрузить область фото главного шаблона. Проверьте main-layout.json на сервере.", nil)
	}
	return format, nil
}

// Format describes the server-owned canvas; reading it never regenerates a photo.
func (s *VehicleGroupPhotoService) Format(_ context.Context, groupID int) (*PhotoOutputFormatResponse, error) {
	if err := s.ready(); err != nil {
		return nil, err
	}
	if groupID <= 0 {
		return nil, webapp.BadRequest("vehicle group id is required", nil)
	}
	format := s.photoOutputFormat()
	if err := photoframe.Validate(format, photoframe.Default("contain")); err != nil {
		return nil, err
	}
	response := &PhotoOutputFormatResponse{Format: format}
	if main, err := s.mainPhotoFrameFormat(); err == nil {
		response.MainFrame = &PhotoFrameSize{Width: main.Width, Height: main.Height}
	}
	return response, nil
}

func ValidatePhotoFraming(framing photoframe.Framing) error {
	if err := photoframe.ValidateFraming(framing); err != nil {
		return webapp.BadRequest("Некорректные параметры кадрирования.", nil)
	}
	return nil
}

func sourceFraming(framing *photoframe.Framing, fromBank bool) photoframe.Framing {
	if framing != nil {
		return *framing
	}
	if fromBank {
		return photoframe.Default("contain")
	}
	return photoframe.Default("crop")
}

func (s *VehicleGroupPhotoService) framePhoto(ctx context.Context, filename string, framing photoframe.Framing) (*photoframe.Result, error) {
	return s.framePhotoWithFormat(ctx, filename, framing, s.photoOutputFormat())
}

func (s *VehicleGroupPhotoService) framePhotoWithFormat(ctx context.Context, filename string, framing photoframe.Framing, format photoframe.Format) (*photoframe.Result, error) {
	rendering := s.ImagesConfig.VehicleGroupPhotos.PhotoRendering
	timeout, err := rendering.TimeoutDuration()
	if err != nil {
		return nil, err
	}
	magick := rendering.MagickPath
	if magick == "" {
		magick = s.ImagesConfig.Preview.MagickPath
	}
	result, err := photoframe.Frame(ctx, filename, format, framing, magick, timeout)
	if err != nil {
		return nil, fmt.Errorf("frame vehicle group photo: %w", err)
	}
	return result, nil
}

func (s *VehicleGroupPhotoService) normalizePhotoBytes(ctx context.Context, work string, data []byte) (*photoframe.Result, error) {
	filename := filepath.Join(work, "normalize-source")
	if err := os.WriteFile(filename, data, 0o600); err != nil {
		return nil, err
	}
	return s.framePhoto(ctx, filename, photoframe.Default("contain"))
}

func framedPhotoSettings(input *VehicleGroupEditablePhotoInput, framing photoframe.Framing, format photoframe.Format, sourceFormat photoframe.Format, sourceIDs []string, sourceURLs []string) error {
	settings := make(map[string]any)
	if len(input.Settings) > 0 {
		if err := json.Unmarshal(input.Settings, &settings); err != nil {
			return err
		}
	}
	if settings == nil {
		settings = make(map[string]any)
	}
	settings["framing"], settings["output_format"], settings["source_frame_format"] = framing, format, sourceFormat
	if len(input.Components) > 0 {
		framings := make([]photoframe.Framing, len(input.Components))
		for index, component := range input.Components {
			framings[index] = sourceFraming(component.Framing, component.SourceItemID > 0)
		}
		settings["framings"] = framings
	}
	if len(sourceIDs) > 0 {
		settings["original_media_asset_ids"], settings["original_image_urls"] = sourceIDs, sourceURLs
	}
	encoded, err := json.Marshal(settings)
	if err == nil {
		input.Settings = encoded
	}
	return err
}

func (s *VehicleGroupPhotoService) savePhotoOriginal(ctx context.Context, filename string, input VehicleGroupEditablePhotoInput, index int) (string, string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return "", "", err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return "", "", err
	}
	if info.Size() > photocompose.MaxFileBytes {
		return "", "", webapp.BadRequest("Исходное фото слишком большое.", nil)
	}
	name := input.Upload.FileName
	contentType := input.Upload.ContentType
	if index < len(input.Components) {
		name, contentType = input.Components[index].Upload.FileName, input.Components[index].Upload.ContentType
	}
	asset, err := s.Assets.UploadFile(ctx, MediaAssetUploadFileInput{
		Name:     fmt.Sprintf("Original vehicle group %d %s source %d", input.GroupID, input.Slot, index+1),
		IsActive: true, FileName: name, ContentType: contentType, SizeBytes: info.Size(), Reader: file,
		Metadata: map[string]any{"origin": "vehicle_group_photo_original", "vehicle_group_id": input.GroupID, "slot": input.Slot},
	})
	if err != nil {
		return "", "", err
	}
	return asset.ID, s.Assets.publicURL(asset.StoredPath), nil
}

func framedUpload(upload MediaAssetUploadFileInput, result *photoframe.Result) MediaAssetUploadFileInput {
	upload.Reader, upload.ContentType, upload.SizeBytes = bytes.NewReader(result.Data), "image/webp", int64(len(result.Data))
	upload.FileName = "photo.webp"
	return upload
}

func (s *VehicleGroupPhotoService) normalizeGroupPhotoUpload(ctx context.Context, upload MediaAssetUploadFileInput) (MediaAssetUploadFileInput, error) {
	work, err := os.MkdirTemp("", "steklo-photo-canvas-*")
	if err != nil {
		return upload, err
	}
	defer os.RemoveAll(work)
	filename := filepath.Join(work, "source")
	if _, err := snapshotPhotoInput(ctx, upload.Reader, filename, photocompose.MaxFileBytes); err != nil {
		return upload, err
	}
	result, err := s.framePhoto(ctx, filename, photoframe.Default("contain"))
	if err != nil {
		return upload, err
	}
	upload = framedUpload(upload, result)
	if upload.Metadata == nil {
		upload.Metadata = make(map[string]any)
	}
	upload.Metadata["render_width"], upload.Metadata["render_height"] = result.Width, result.Height
	return upload, nil
}

func (s *VehicleGroupPhotoService) normalizedBankPhotoUpload(ctx context.Context, groupID int, source vehiclePhotoBankSource) (MediaAssetUploadFileInput, error) {
	filename, err := safeVehiclePhotoFile(s.ImagesConfig.RootDir, source.StoredPath)
	if err != nil {
		return MediaAssetUploadFileInput{}, err
	}
	result, err := s.framePhoto(ctx, filename, photoframe.Default("contain"))
	if err != nil {
		return MediaAssetUploadFileInput{}, err
	}
	return framedUpload(MediaAssetUploadFileInput{
		Name: fmt.Sprintf("Photo for vehicle group %d", groupID), IsActive: true,
		Metadata: map[string]any{"origin": "vehicle_group_photo_normalized", "vehicle_group_id": groupID, "bank_code": source.Code, "source_media_asset_id": source.AssetID, "render_width": result.Width, "render_height": result.Height},
	}, result), nil
}

func (s *VehicleGroupPhotoService) cleanupGroupPhotoAsset(id, kind string) {
	if id == "" {
		return
	}
	if generatedGroupPhoto(kind) {
		s.cleanupGeneratedPhotoAsset(id)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	asset, err := s.Assets.Detail(ctx, id)
	if err == nil && asset.Metadata["origin"] == "vehicle_group_photo_normalized" {
		s.tryDeleteGeneratedAsset(ctx, id)
	}
}

func lockPhotoOriginals(ctx context.Context, tx ds.Tx, settings json.RawMessage) error {
	var values struct {
		OriginalIDs []string `json:"original_media_asset_ids"`
	}
	if len(settings) == 0 {
		return nil
	}
	if err := json.Unmarshal(settings, &values); err != nil {
		return err
	}
	sort.Strings(values.OriginalIDs)
	for _, id := range values.OriginalIDs {
		var active bool
		if err := tx.QueryRow(ctx, `SELECT is_active FROM public.media_assets WHERE id = $1 FOR SHARE`, id).Scan(&active); err != nil {
			return err
		}
		if !active {
			return webapp.BadRequest("Исходное фото больше недоступно.", nil)
		}
	}
	return nil
}

func photoOriginalAssetInUse(ctx context.Context, tx ds.Tx, id string) (bool, error) {
	var used bool
	err := tx.QueryRow(ctx, `SELECT EXISTS (
		SELECT 1 FROM public.vehicle_group_vehicle_photos WHERE settings->'original_media_asset_ids' ? $1
		UNION ALL
		SELECT 1 FROM public.vehicle_group_common_photos WHERE settings->'original_media_asset_ids' ? $1
	)`, id).Scan(&used)
	return used, err
}
