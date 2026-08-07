BEGIN;

CREATE TABLE public.product_eurocode_overrides (
	product_id integer PRIMARY KEY
		REFERENCES public.products(id)
		ON DELETE CASCADE,
	eurocode text NOT NULL,
	created_by integer REFERENCES public.users(id) ON DELETE SET NULL,
	updated_by integer REFERENCES public.users(id) ON DELETE SET NULL,
	created_at timestamp without time zone NOT NULL DEFAULT now(),
	updated_at timestamp without time zone NOT NULL DEFAULT now(),

	CONSTRAINT product_eurocode_overrides_eurocode_check
		CHECK (btrim(eurocode) <> '')
);

ALTER TABLE public.product_eurocode_history
	ADD COLUMN created_by integer REFERENCES public.users(id) ON DELETE SET NULL;

COMMENT ON TABLE public.product_eurocode_overrides IS
	'Active manual Eurocode input override applied before product parsing';

COMMENT ON COLUMN public.product_eurocode_overrides.eurocode IS
	'Canonical manually selected Eurocode used instead of the current source Eurocode';

COMMENT ON COLUMN public.product_eurocode_history.created_by IS
	'User who replaced the effective Eurocode and archived this previous value';

COMMIT;
