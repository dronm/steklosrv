BEGIN;

-- Rollback resets the repeated vehicle slots as well. Group-wide photos,
-- settings, AGC sources and media assets are not removed.
DROP TABLE public.vehicle_group_vehicle_photos;

CREATE TABLE public.vehicle_group_subgroup_photos (
	vehicle_group_variant_id integer NOT NULL REFERENCES public.vehicle_group_variants(id) ON DELETE CASCADE,
	slot text NOT NULL CHECK (slot IN ('main', 'catalog', 'customer')),
	media_asset_id text NOT NULL REFERENCES public.media_assets(id) ON DELETE RESTRICT,
	texts jsonb NOT NULL DEFAULT '["", "", "", "", ""]'::jsonb
		CHECK (jsonb_typeof(texts) = 'array' AND jsonb_array_length(texts) = 5),
	logo boolean NOT NULL DEFAULT false,
	generated_at timestamptz NOT NULL DEFAULT now(),
	template_code text REFERENCES public.media_bank_entries(code) ON DELETE RESTRICT,
	source_item_id bigint REFERENCES public.vehicle_group_agc_carousel_items(id) ON DELETE SET NULL,
	PRIMARY KEY (vehicle_group_variant_id, slot)
);
CREATE INDEX vehicle_group_subgroup_photos_asset_idx ON public.vehicle_group_subgroup_photos(media_asset_id);
CREATE INDEX vehicle_group_subgroup_photos_template_idx ON public.vehicle_group_subgroup_photos(template_code);
CREATE INDEX vehicle_group_subgroup_photos_source_idx
	ON public.vehicle_group_subgroup_photos(source_item_id) WHERE source_item_id IS NOT NULL;
GRANT SELECT, INSERT, UPDATE, DELETE ON public.vehicle_group_subgroup_photos TO steklo;

COMMIT;
