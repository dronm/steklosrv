BEGIN;

DROP TABLE public.vehicle_group_agc_carousel_items;
DROP TABLE public.vehicle_group_agc_carousels;
ALTER TABLE public.vehicle_group_photo_settings DROP COLUMN selected_carousel_binding_id;

COMMIT;
