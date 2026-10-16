-- Own bodies and bodies from directly merged variants, in both directions.
CREATE OR REPLACE VIEW public.vehicle_group_variant_effective_bodies AS
WITH variant_body_sources AS (
	SELECT v.id AS target_variant_id, v.id AS source_variant_id, false AS is_from_twin
	FROM public.vehicle_group_variants AS v
	UNION ALL
	SELECT t.variant_id_a, t.variant_id_b, true
	FROM public.vehicle_group_variant_twins AS t
	UNION ALL
	SELECT t.variant_id_b, t.variant_id_a, true
	FROM public.vehicle_group_variant_twins AS t
)
SELECT
	s.target_variant_id,
	s.source_variant_id,
	s.is_from_twin,
	b.id AS body_id,
	b.vehicle_body_type_id,
	b.series_codes,
	b.index_codes,
	b.year_from,
	b.year_to,
	b.year_range,
	b.name,
	b.descr_cache
FROM variant_body_sources AS s
JOIN public.vehicle_group_bodies AS b
	ON b.vehicle_group_variant_id = s.source_variant_id;

COMMENT ON VIEW public.vehicle_group_variant_effective_bodies IS
	'Own bodies plus bodies referenced bidirectionally from directly merged vehicle group variants.';
