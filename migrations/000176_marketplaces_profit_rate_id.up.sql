ALTER TABLE marketplaces ADD COLUMN IF NOT EXISTS profit_rate_id int REFERENCES profit_rates;
