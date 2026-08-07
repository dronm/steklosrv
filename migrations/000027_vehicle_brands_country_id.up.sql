ALTER TABLE vehicle_brands ADD COLUMN IF NOT EXISTS country_id int references countries (id);
