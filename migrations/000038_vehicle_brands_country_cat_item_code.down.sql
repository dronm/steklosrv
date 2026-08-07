begin;
ALTER TABLE vehicle_brands DROP COLUMN IF EXISTS country_catalogue_item_code text;
ALTER TABLE vehicle_brands ALTER COLUMN country_id SET NOT NULL;
commit;

