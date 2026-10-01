BEGIN;
CREATE TABLE public.vehicle_group_subgroup_photos (
	vehicle_group_variant_id integer NOT NULL REFERENCES public.vehicle_group_variants(id) ON DELETE CASCADE,
	slot text NOT NULL CHECK (slot IN ('main', 'catalog', 'customer')),
	media_asset_id text NOT NULL REFERENCES public.media_assets(id) ON DELETE RESTRICT,
	texts jsonb NOT NULL DEFAULT '["", "", "", "", ""]'::jsonb
		CHECK (jsonb_typeof(texts) = 'array' AND jsonb_array_length(texts) = 5),
	logo boolean NOT NULL DEFAULT false,
	generated_at timestamptz NOT NULL DEFAULT now(),
	PRIMARY KEY (vehicle_group_variant_id, slot)
);
CREATE INDEX vehicle_group_subgroup_photos_asset_idx ON public.vehicle_group_subgroup_photos(media_asset_id);
GRANT SELECT, INSERT, UPDATE, DELETE ON public.vehicle_group_subgroup_photos TO steklo;
COMMIT;
