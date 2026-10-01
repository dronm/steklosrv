BEGIN;

CREATE TABLE public.vehicle_group_photo_settings (
	vehicle_group_id integer PRIMARY KEY
		REFERENCES public.vehicle_groups(id) ON DELETE CASCADE,
	logo boolean NOT NULL DEFAULT false
);

CREATE TABLE public.vehicle_group_photo_slots (
	vehicle_group_id integer NOT NULL
		REFERENCES public.vehicle_groups(id) ON DELETE CASCADE,
	slot text NOT NULL CHECK (slot IN ('comparison', 'packaging')),
	media_asset_id text NOT NULL
		REFERENCES public.media_assets(id) ON DELETE RESTRICT,
	source_code text NOT NULL,
	source_kind text NOT NULL CHECK (source_kind = 'photo_bank'),
	generated_at timestamptz NOT NULL DEFAULT now(),
	PRIMARY KEY (vehicle_group_id, slot)
);

CREATE INDEX vehicle_group_photo_slots_asset_idx
	ON public.vehicle_group_photo_slots(media_asset_id);

CREATE TABLE public.vehicle_group_certificate_photos (
	binding_id integer PRIMARY KEY
		REFERENCES public.product_vehicle_groups(id) ON DELETE CASCADE,
	media_asset_id text NOT NULL
		REFERENCES public.media_assets(id) ON DELETE RESTRICT,
	source_code text NOT NULL,
	source_kind text NOT NULL CHECK (source_kind IN ('agc_certificate', 'fallback')),
	certificate_number text NOT NULL DEFAULT '',
	certificate_src text NOT NULL DEFAULT '',
	generated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX vehicle_group_certificate_photos_asset_idx
	ON public.vehicle_group_certificate_photos(media_asset_id);

GRANT SELECT, INSERT, UPDATE, DELETE
	ON TABLE public.vehicle_group_photo_settings,
		public.vehicle_group_photo_slots,
		public.vehicle_group_certificate_photos
	TO steklo;

COMMIT;
