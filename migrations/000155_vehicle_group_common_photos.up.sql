BEGIN;

CREATE TABLE public.vehicle_group_common_photos (
	vehicle_group_id integer NOT NULL REFERENCES public.vehicle_groups(id) ON DELETE CASCADE,
	slot text NOT NULL CHECK (slot IN ('options_external', 'glass_inside', 'options_inside')),
	media_asset_id text NOT NULL REFERENCES public.media_assets(id) ON DELETE RESTRICT,
	template_code text REFERENCES public.media_bank_entries(code) ON DELETE RESTRICT,
	generated_at timestamptz NOT NULL DEFAULT now(),
	PRIMARY KEY (vehicle_group_id, slot)
);

CREATE INDEX vehicle_group_common_photos_asset_idx ON public.vehicle_group_common_photos(media_asset_id);
CREATE INDEX vehicle_group_common_photos_template_idx ON public.vehicle_group_common_photos(template_code);
GRANT SELECT, INSERT, UPDATE, DELETE ON public.vehicle_group_common_photos TO steklo;

COMMIT;
