begin;
ALTER TABLE vehicle_brands ADD COLUMN IF NOT EXISTS country_catalogue_item_code text;
ALTER TABLE vehicle_brands ALTER COLUMN country_id DROP NOT NULL;
commit;

