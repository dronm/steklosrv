package models

type VehicleGroupAGCCarouselItem struct {
	ID                           int64  `json:"id"`
	Position                     int    `json:"position"`
	MediaAssetID                 string `json:"media_asset_id"`
	ImageURL                     string `json:"image_url"`
	PreviewURL                   string `json:"preview_url"`
	OriginalMediaAssetID         string `json:"original_media_asset_id"`
	OriginalImageURL             string `json:"original_image_url"`
	WatermarkRemovedMediaAssetID string `json:"watermark_removed_media_asset_id"`
	WatermarkRemovedImageURL     string `json:"watermark_removed_image_url"`
	WatermarksRemoved            bool   `json:"watermarks_removed"`
	HasWatermarkRemovedImage     bool   `json:"has_watermark_removed_image"`
	MeaningCode                  string `json:"meaning_code"`
	MeaningSource                string `json:"meaning_source"`
	SourceIndex                  int    `json:"source_index"`
	SourceURL                    string `json:"source_url"`
}

type VehicleGroupAGCCarouselArticle struct {
	ID        int64                         `json:"id"`
	ProductID int                           `json:"product_id"`
	Article   string                        `json:"article"`
	AGCCode   string                        `json:"agc_code"`
	Items     []VehicleGroupAGCCarouselItem `json:"items"`
}

type VehicleGroupAGCCarousel struct {
	VehicleGroupID     int                              `json:"vehicle_group_id"`
	SelectedCarouselID int64                            `json:"selected_carousel_id"`
	Carousels          []VehicleGroupAGCCarouselArticle `json:"carousels"`
}

type VehicleGroupAGCCarouselImportRequest struct {
	VehicleGroupID int    `json:"-"`
	Article        string `json:"article"`
}

type VehicleGroupAGCCarouselSelectionRequest struct {
	VehicleGroupID int   `json:"-"`
	CarouselID     int64 `json:"carousel_id"`
}

type VehicleGroupAGCCarouselItemInput struct {
	ID          int64  `json:"id"`
	Position    int    `json:"position"`
	MeaningCode string `json:"meaning_code"`
}

type VehicleGroupAGCCarouselItemsRequest struct {
	VehicleGroupID int                                `json:"-"`
	CarouselID     int64                              `json:"carousel_id"`
	Items          []VehicleGroupAGCCarouselItemInput `json:"items"`
}

type VehicleGroupAGCCarouselShiftRightRequest struct {
	VehicleGroupID int   `json:"-"`
	CarouselID     int64 `json:"carousel_id"`
	Position       int   `json:"position"`
}

type VehicleGroupAGCCarouselImageRequest struct {
	VehicleGroupID int   `json:"-"`
	ItemID         int64 `json:"-"`
}
