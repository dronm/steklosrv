BEGIN;

-- Prefix assignments are ambiguous when one prefix contains several bodies.
-- This test database may be reset, so start concrete-vehicle photos empty.
-- Media assets, common photos and AGC carousel sources remain untouched.
DROP TABLE public.vehicle_group_subgroup_photos;

CREATE TABLE public.vehicle_group_vehicle_photos (
	vehicle_group_id integer NOT NULL REFERENCES public.vehicle_groups(id) ON DELETE CASCADE,
	vehicle_group_body_id integer NOT NULL REFERENCES public.vehicle_group_bodies(id) ON DELETE CASCADE,
	slot text NOT NULL CHECK (slot IN ('main', 'catalog', 'customer')),
	media_asset_id text NOT NULL REFERENCES public.media_assets(id) ON DELETE RESTRICT,
	texts jsonb NOT NULL DEFAULT '["", "", "", "", ""]'::jsonb
		CHECK (jsonb_typeof(texts) = 'array' AND jsonb_array_length(texts) = 5),
	template_code text REFERENCES public.media_bank_entries(code) ON DELETE RESTRICT,
	generated_at timestamptz NOT NULL DEFAULT now(),
	source_item_id bigint REFERENCES public.vehicle_group_agc_carousel_items(id) ON DELETE SET NULL,
	logo boolean NOT NULL DEFAULT false,
	PRIMARY KEY (vehicle_group_id, vehicle_group_body_id, slot)
);
CREATE INDEX vehicle_group_vehicle_photos_asset_idx ON public.vehicle_group_vehicle_photos(media_asset_id);
CREATE INDEX vehicle_group_vehicle_photos_template_idx ON public.vehicle_group_vehicle_photos(template_code);
CREATE INDEX vehicle_group_vehicle_photos_source_idx
	ON public.vehicle_group_vehicle_photos(source_item_id) WHERE source_item_id IS NOT NULL;
GRANT SELECT, INSERT, UPDATE, DELETE ON public.vehicle_group_vehicle_photos TO steklo;

COMMIT;
