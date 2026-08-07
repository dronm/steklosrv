BEGIN;

CREATE TABLE countries (
	id serial,
	name text NOT NULL,
    CONSTRAINT countries_pkey PRIMARY KEY (id)
);

CREATE UNIQUE INDEX IF NOT EXISTS countries_name_idx
    ON public.countries USING btree
    (lower(name) COLLATE pg_catalog."default" ASC NULLS LAST);

COMMIT;
