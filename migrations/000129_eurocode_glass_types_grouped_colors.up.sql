BEGIN;

-- Keep the existing parser metadata columns, but synchronize the catalogue
-- codes/names with internal/eurocode.GlassType.
INSERT INTO public.eurocode_glass_types (
	code,
	name,
	product_kind_code,
	is_glass,
	is_fitting,
	sort_order
)
VALUES
	('A', 'Ветровое стекло', 'windshield', true, false, 10),
	('B', 'Заднее стекло', 'rear_glass', true, false, 20),
	('C', 'Панорамное ветровое стекло', 'windshield', true, false, 30),
	('D', 'Фурнитура ветрового стекла', 'moulding', false, true, 40),
	('E', 'Фурнитура заднего стекла', 'moulding', false, true, 50),
	('F', 'Плоское боковое стекло', 'side_glass', true, false, 60),
	('G', 'Стекло крыши', 'other', true, false, 70),
	('H', 'Фурнитура плоского бокового стекла', 'moulding', false, true, 80),
	('L', 'Левое боковое стекло', 'side_glass', true, false, 90),
	('M', 'Фурнитура левого бокового стекла', 'moulding', false, true, 100),
	('R', 'Правое боковое стекло', 'side_glass', true, false, 110),
	('T', 'Фурнитура правого бокового стекла', 'moulding', false, true, 120)
ON CONFLICT (code) DO UPDATE
SET
	name = EXCLUDED.name,
	product_kind_code = EXCLUDED.product_kind_code,
	is_glass = EXCLUDED.is_glass,
	is_fitting = EXCLUDED.is_fitting,
	sort_order = EXCLUDED.sort_order;


-- A color code is group-specific. Existing custom colors are copied to all
-- four seeded product brand groups before the spreadsheet values override them.
ALTER TABLE public.products
	DROP CONSTRAINT IF EXISTS products_glass_color_code_fkey;

ALTER TABLE public.glass_colors
	ADD COLUMN product_group_id integer;

ALTER TABLE public.glass_colors
	DROP CONSTRAINT glass_colors_pkey;

UPDATE public.glass_colors
SET product_group_id = 1;

INSERT INTO public.glass_colors (code, name, product_group_id)
SELECT
	color.code,
	color.name,
	group_id
FROM public.glass_colors AS color
CROSS JOIN (VALUES (2), (3), (4)) AS product_group(group_id)
WHERE color.product_group_id = 1;

ALTER TABLE public.glass_colors
	ALTER COLUMN product_group_id SET NOT NULL,
	ADD CONSTRAINT glass_colors_product_group_id_fkey
		FOREIGN KEY (product_group_id)
		REFERENCES public.product_brand_groups(id),
	ADD CONSTRAINT glass_colors_pkey
		PRIMARY KEY (code, product_group_id);

INSERT INTO public.glass_colors (code, name, product_group_id)
VALUES
	('AB', 'ламинированное, прозрачное, противоударное (5 слоев)', 1),
	('AS', 'ламинированное, прозрачное, противоударное (3 слоя)', 1),
	('BA', 'голубое, детермальное (защита от УФ-лучей), акустическое (шумоизоляция до 10 дБ)', 1),
	('BB', 'триплекс, голубое, атермальное (теплопоглощающее, защита от УФ- и ИК-лучей)', 1),
	('BL', 'ламинированое (триплекс), голубое, детермальное (защита от УФ-лучей)', 1),
	('BR', 'голубое, детермальное (защита от УФ-лучей), Solar Control (антибликовое напыление), акустическое (шумоизоляция до 10 дБ)', 1),
	('BS', 'голубое, детермальное (защита от УФ-лучей), Solar Control (антибликовое напыление от солнца)', 1),
	('BZ', 'ламинированое (триплекс), бронзовое, детермальное (защита от УФ-лучей)', 1),
	('CB', 'перламутровое ("хамелеон"), атермальное (теплопоглощающее, защита от УФ- и ИК-лучей)', 1),
	('CC', 'перламутровое ("хамелеон"), атермальное (теплоотражающее с серебряным покрытием, защита от УФ- и ИК-лучей)', 1),
	('CD', 'перламутровое ("хамелеон"), атермальное (теплоотражающее с серебряным покрытием, защита от УФ- и ИК-лучей), акустическое (шумоизоляция до 10 дБ)', 1),
	('CK', 'перламутровое ("хамелеон"), атермальное (теплоотражающее с серебряным покрытием, защита от УФ- и ИК-лучей), акустическое (шумоизоляция до 10 дБ), токообогреваемое покрытие', 1),
	('CL', 'ламинированое (триплекс), прозрачное', 1),
	('CS', 'прозрачное, детермальное (защита от УФ-лучей), Solar Control (антибликовое напыление от солнца)', 1),
	('GA', 'зелёное, детермальное (защита от УФ-лучей), акустическое (шумоизоляция до 10 дБ)', 1),
	('GB', 'триплекс, зелёное, атермальное (теплопоглощающее, защита от УФ- и ИК-лучей)', 1),
	('GC', 'зелёно-перламутровое ("хамелеон"), атермальное (теплоотражающее с серебряным покрытием, защита от УФ- и ИК-лучей), акустическое (шумоизоляция до 10 дБ)', 1),
	('GN', 'ламинированое (триплекс), зелёное, детермальное (защита от УФ-лучей)', 1),
	('GR', 'зелёное, детермальное (защита от УФ-лучей), Solar Control (антибликовое напыление), акустическое (шумоизоляция до 10 дБ)', 1),
	('GS', 'зелёное, детермальное (защита от УФ-лучей), Solar Control (антибликовое напыление от солнца)', 1),
	('GY', 'ламинированое (триплекс), серое, детермальное (защита от УФ-лучей)', 1),
	('LG', 'ламинированое (триплекс), светло-зелёное, детермальное (защита от УФ-лучей)', 1),
	('YA', 'серое, детермальное (защита от УФ-лучей), акустическое (шумоизоляция до 10 дБ)', 1),
	('YC', 'cеро-перламутровое ("хамелеон"), атермальное (теплоотражающее с серебряным покрытием, защита от УФ- и ИК-лучей)', 1),
	('YS', 'серое, детермальное (защита от УФ-лучей), Solar Control (антибликовое напыление от солнца)', 1),
	('ZS', 'бронзовое, детермальное (защита от УФ-лучей), Solar Control (антибликовое напыление от солнца)', 1),
	('AB', 'ламинированное, прозрачное, противоударное (5 слоев)', 2),
	('AS', 'ламинированное, прозрачное, противоударное (3 слоя)', 2),
	('BA', 'голубое, детермальное (защита от УФ-лучей), акустическое (шумоизоляция до 10 дБ)', 2),
	('BB', 'триплекс, голубое, атермальное (теплопоглощающее, защита от УФ- и ИК-лучей)', 2),
	('BL', 'ламинированое (триплекс), голубое, детермальное (защита от УФ-лучей)', 2),
	('BR', 'голубое, детермальное (защита от УФ-лучей), Solar Control (антибликовое напыление), акустическое (шумоизоляция до 10 дБ)', 2),
	('BS', 'голубое, детермальное (защита от УФ-лучей), Solar Control (антибликовое напыление от солнца)', 2),
	('BZ', 'ламинированое (триплекс), бронзовое, детермальное (защита от УФ-лучей)', 2),
	('CB', 'перламутровое ("хамелеон"), атермальное (теплопоглощающее, защита от УФ- и ИК-лучей)', 2),
	('CC', 'перламутровое ("хамелеон"), атермальное (теплоотражающее с серебряным покрытием, защита от УФ- и ИК-лучей)', 2),
	('CD', 'перламутровое ("хамелеон"), атермальное (теплоотражающее с серебряным покрытием, защита от УФ- и ИК-лучей), акустическое (шумоизоляция до 10 дБ)', 2),
	('CK', 'перламутровое ("хамелеон"), атермальное (теплоотражающее с серебряным покрытием, защита от УФ- и ИК-лучей), акустическое (шумоизоляция до 10 дБ), токообогреваемое покрытие', 2),
	('CL', 'ламинированое (триплекс), прозрачное', 2),
	('CS', 'прозрачное, детермальное (защита от УФ-лучей), Solar Control (антибликовое напыление от солнца)', 2),
	('GA', 'зелёное, детермальное (защита от УФ-лучей), акустическое (шумоизоляция до 10 дБ)', 2),
	('GB', 'триплекс, зелёное, атермальное (теплопоглощающее, защита от УФ- и ИК-лучей)', 2),
	('GC', 'зелёно-перламутровое ("хамелеон"), атермальное (теплоотражающее с серебряным покрытием, защита от УФ- и ИК-лучей), акустическое (шумоизоляция до 10 дБ)', 2),
	('GN', 'ламинированое (триплекс), зелёное, детермальное (защита от УФ-лучей)', 2),
	('GR', 'зелёное, детермальное (защита от УФ-лучей), Solar Control (антибликовое напыление), акустическое (шумоизоляция до 10 дБ)', 2),
	('GS', 'зелёное, детермальное (защита от УФ-лучей), Solar Control (антибликовое напыление), Overtinted (притонированное по ГОСТу)', 2),
	('GY', 'ламинированое (триплекс), серое, детермальное (защита от УФ-лучей)', 2),
	('LG', 'ламинированое (триплекс), светло-зелёное, детермальное (защита от УФ-лучей)', 2),
	('YA', 'серое, детермальное (защита от УФ-лучей), акустическое (шумоизоляция до 10 дБ)', 2),
	('YC', 'cеро-перламутровое ("хамелеон"), атермальное (теплоотражающее с серебряным покрытием, защита от УФ- и ИК-лучей)', 2),
	('YS', 'серое, детермальное (защита от УФ-лучей), Solar Control (антибликовое напыление от солнца)', 2),
	('ZS', 'бронзовое, детермальное (защита от УФ-лучей), Solar Control (антибликовое напыление от солнца)', 2),
	('AB', 'ламинированное, прозрачное, противоударное (5 слоев)', 3),
	('AS', 'ламинированное, прозрачное, противоударное (3 слоя)', 3),
	('BA', 'голубое, детермальное (защита от УФ-лучей), акустическое (шумоизоляция до 8 дБ)', 3),
	('BB', 'триплекс, голубое, атермальное (теплопоглощающее, защита от УФ- и ИК-лучей)', 3),
	('BL', 'ламинированое (триплекс), голубое, детермальное (защита от УФ-лучей)', 3),
	('BR', 'голубое, детермальное (защита от УФ-лучей), Solar Control (антибликовое напыление), акустическое (шумоизоляция до 8 дБ)', 3),
	('BS', 'голубое, детермальное (защита от УФ-лучей), Solar Control (антибликовое напыление от солнца)', 3),
	('BZ', 'ламинированое (триплекс), бронзовое, детермальное (защита от УФ-лучей)', 3),
	('CB', 'перламутровое ("хамелеон"), атермальное (теплопоглощающее, защита от УФ- и ИК-лучей)', 3),
	('CC', 'перламутровое ("хамелеон"), атермальное (теплоотражающее с серебряным покрытием, защита от УФ- и ИК-лучей)', 3),
	('CD', 'перламутровое ("хамелеон"), атермальное (теплоотражающее с серебряным покрытием, защита от УФ- и ИК-лучей), акустическое (шумоизоляция до 8 дБ)', 3),
	('CK', 'перламутровое ("хамелеон"), атермальное (теплоотражающее с серебряным покрытием, защита от УФ- и ИК-лучей), акустическое (шумоизоляция до 8 дБ), токообогреваемое покрытие', 3),
	('CL', 'ламинированое (триплекс), прозрачное', 3),
	('CS', 'прозрачное, детермальное (защита от УФ-лучей), Solar Control (антибликовое напыление от солнца)', 3),
	('GA', 'зелёное, детермальное (защита от УФ-лучей), акустическое (шумоизоляция до 8 дБ)', 3),
	('GB', 'триплекс, зелёное, атермальное (теплопоглощающее, защита от УФ- и ИК-лучей)', 3),
	('GC', 'зелёно-перламутровое ("хамелеон"), атермальное (теплоотражающее с серебряным покрытием, защита от УФ- и ИК-лучей), акустическое (шумоизоляция до 8 дБ)', 3),
	('GN', 'ламинированое (триплекс), зелёное, детермальное (защита от УФ-лучей)', 3),
	('GR', 'зелёное, детермальное (защита от УФ-лучей), Solar Control (антибликовое напыление), акустическое (шумоизоляция до 8 дБ)', 3),
	('GS', 'зелёное, детермальное (защита от УФ-лучей), Solar Control (антибликовое напыление от солнца)', 3),
	('GY', 'ламинированое (триплекс), серое, детермальное (защита от УФ-лучей)', 3),
	('LG', 'ламинированое (триплекс), светло-зелёное, детермальное (защита от УФ-лучей)', 3),
	('YA', 'серое, детермальное (защита от УФ-лучей), акустическое (шумоизоляция до 8 дБ)', 3),
	('YC', 'cеро-перламутровое ("хамелеон"), атермальное (теплоотражающее с серебряным покрытием, защита от УФ- и ИК-лучей)', 3),
	('YS', 'серое, детермальное (защита от УФ-лучей), Solar Control (антибликовое напыление от солнца)', 3),
	('ZS', 'бронзовое, детермальное (защита от УФ-лучей), Solar Control (антибликовое напыление от солнца)', 3),
	('AB', 'ламинированное, прозрачное, противоударное (5 слоев)', 4),
	('AS', 'ламинированное, прозрачное, противоударное (3 слоя)', 4),
	('BA', 'голубое, детермальное (защита от УФ-лучей), акустическое (шумоизоляция до 8 дБ)', 4),
	('BB', 'триплекс, голубое, атермальное (теплопоглощающее, защита от УФ- и ИК-лучей)', 4),
	('BL', 'ламинированое (триплекс), голубое, детермальное (защита от УФ-лучей)', 4),
	('BR', 'голубое, детермальное (защита от УФ-лучей), Solar Control (антибликовое напыление), акустическое (шумоизоляция до 8 дБ)', 4),
	('BS', 'голубое, детермальное (защита от УФ-лучей), Solar Control (антибликовое напыление от солнца)', 4),
	('BZ', 'ламинированое (триплекс), бронзовое, детермальное (защита от УФ-лучей)', 4),
	('CB', 'перламутровое ("хамелеон"), атермальное (теплопоглощающее, защита от УФ- и ИК-лучей)', 4),
	('CC', 'перламутровое ("хамелеон"), атермальное (теплоотражающее с серебряным покрытием, защита от УФ- и ИК-лучей)', 4),
	('CD', 'перламутровое ("хамелеон"), атермальное (теплоотражающее с серебряным покрытием, защита от УФ- и ИК-лучей), акустическое (шумоизоляция до 8 дБ)', 4),
	('CK', 'перламутровое ("хамелеон"), атермальное (теплоотражающее с серебряным покрытием, защита от УФ- и ИК-лучей), акустическое (шумоизоляция до 8 дБ), токообогреваемое покрытие', 4),
	('CL', 'ламинированое (триплекс), прозрачное', 4),
	('CS', 'прозрачное, детермальное (защита от УФ-лучей), Solar Control (антибликовое напыление от солнца)', 4),
	('GA', 'зелёное, детермальное (защита от УФ-лучей), акустическое (шумоизоляция до 8 дБ)', 4),
	('GB', 'триплекс, зелёное, атермальное (теплопоглощающее, защита от УФ- и ИК-лучей)', 4),
	('GC', 'зелёно-перламутровое ("хамелеон"), атермальное (теплоотражающее с серебряным покрытием, защита от УФ- и ИК-лучей), акустическое (шумоизоляция до 8 дБ)', 4),
	('GN', 'ламинированое (триплекс), зелёное', 4),
	('GR', 'зелёное, детермальное (защита от УФ-лучей), Solar Control (антибликовое напыление), акустическое (шумоизоляция до 8 дБ)', 4),
	('GS', 'зелёное, детермальное (защита от УФ-лучей), Solar Control (антибликовое напыление от солнца)', 4),
	('GY', 'ламинированое (триплекс), серое, детермальное (защита от УФ-лучей)', 4),
	('LG', 'ламинированое (триплекс), светло-зелёное, детермальное (защита от УФ-лучей)', 4),
	('YA', 'серое, детермальное (защита от УФ-лучей), акустическое (шумоизоляция до 8 дБ)', 4),
	('YC', 'cеро-перламутровое ("хамелеон"), атермальное (теплоотражающее с серебряным покрытием, защита от УФ- и ИК-лучей)', 4),
	('YS', 'серое, детермальное (защита от УФ-лучей), Solar Control (антибликовое напыление от солнца)', 4),
	('ZS', 'бронзовое, детермальное (защита от УФ-лучей), Solar Control (антибликовое напыление от солнца)', 4)
ON CONFLICT (code, product_group_id) DO UPDATE
SET name = EXCLUDED.name;


--DROP FUNCTION glass_colors_ref(glass_colors)

CREATE OR REPLACE FUNCTION glass_colors_ref(glass_colors)
  RETURNS json AS
$$
	SELECT
		CASE WHEN $1 IS NULL THEN NULL
		ELSE
			json_build_object(
				'keys', json_build_object(
					'code', $1.code,
					'product_group_id', $1.product_group_id
				),
				'descr', COALESCE(
					NULLIF(btrim($1.name), ''),
					NULLIF(btrim($1.code), '')
				)
			)
		END;
$$
  LANGUAGE sql VOLATILE COST 100;

-- VIEW: public.products_list

CREATE OR REPLACE VIEW public.products_list AS
	SELECT
		product.id
		,product.product_source
		,product.product_source_code
		,json_build_object(
			'keys', json_build_object(
				'product_source', product.product_source,
				'product_source_code', product.product_source_code
			),
			'descr', COALESCE(
				NULLIF(btrim(source_agc.attrs->>'name'), ''),
				product.product_source_code
			)
		) AS source
		,product.eurocode
		,product.article_num
		,product.product_brand_id
		,product_brands_ref(product_brand) AS product_brand
		,product_brands_ref(original_product_brand) AS original_product_brand
		,product.original_product_brand_id
		,product.primary_original_num
		,COALESCE(product_class.descr, '') AS product_class_descr
		,product.supplier_id
		,suppliers_ref(supplier) AS supplier
		,product.description
		,product.product_kind_id
		,product_kinds_ref(product_kind) AS product_kind
		,product.glass_manufacturing_type_code
		,glass_manufacturing_types_ref(glass_manufacturing_type) AS glass_manufacturing_type
		,product.glass_mount_type_code
		,glass_mount_types_ref(glass_mount_type) AS glass_mount_type
		,product.vehicle_steering_position_code
		,vehicle_steering_positions_ref(vehicle_steering_position) AS vehicle_steering_position
		,product.glass_color_code
		,glass_colors_ref(glass_color) AS glass_color
		,product.sun_strip_color_code
		,sun_strip_colors_ref(sun_strip_color) AS sun_strip_color
		,product.glass_change_code
		,glass_changes_ref(glass_change) AS glass_change
		,product.processing_comment
		,product.is_active
		,product.created_at
		,product.updated_at
		,concat_ws(
			' ',
			product.id::text,
			product.product_source::text,
			product.product_source_code,
			source_agc.attrs->>'name',
			product.eurocode,
			product.article_num,
			product_brand.code,
			product_brand.name,
			original_product_brand.code,
			original_product_brand.name,
			product.primary_original_num,
			product_class.descr,
			supplier.name,
			product.description,
			product_kind.code,
			product_kind.name,
			glass_manufacturing_type.name,
			glass_mount_type.name,
			vehicle_steering_position.name,
			glass_color.name,
			sun_strip_color.name,
			glass_change.name,
			product.processing_comment
		) AS search_column
	FROM public.products AS product
	LEFT JOIN public.products_agc AS source_agc
		ON product.product_source = 'agc_catalogue'::public.product_sources
		AND source_agc.agc_code = product.product_source_code
	LEFT JOIN public.product_brands AS product_brand
		ON product_brand.id = product.product_brand_id
	LEFT JOIN public.product_brands AS original_product_brand
		ON original_product_brand.id = product.original_product_brand_id
	LEFT JOIN public.suppliers AS supplier
		ON supplier.id = product.supplier_id
	LEFT JOIN public.product_kinds AS product_kind
		ON product_kind.id = product.product_kind_id
	LEFT JOIN public.glass_manufacturing_types AS glass_manufacturing_type
		ON glass_manufacturing_type.code = product.glass_manufacturing_type_code
	LEFT JOIN public.glass_mount_types AS glass_mount_type
		ON glass_mount_type.code = product.glass_mount_type_code
	LEFT JOIN public.vehicle_steering_positions AS vehicle_steering_position
		ON vehicle_steering_position.code = product.vehicle_steering_position_code
	LEFT JOIN public.glass_colors AS glass_color
		ON glass_color.code = product.glass_color_code
		AND glass_color.product_group_id = product_brand.brand_group_id
	LEFT JOIN public.sun_strip_colors AS sun_strip_color
		ON sun_strip_color.code = product.sun_strip_color_code
	LEFT JOIN public.glass_changes AS glass_change
		ON glass_change.code = product.glass_change_code
	LEFT JOIN LATERAL (
		SELECT string_agg(
			COALESCE(
				NULLIF(btrim(product_class_ref.name), ''),
				product_class_item.value->>'code'
			),
			', '
			ORDER BY product_class_item.ordinality
		) AS descr
		FROM jsonb_array_elements(
			COALESCE(product.product_class, '[]'::jsonb)
		) WITH ORDINALITY AS product_class_item(value, ordinality)
		LEFT JOIN public.product_classes AS product_class_ref
			ON product_class_ref.code = product_class_item.value->>'code'
		WHERE product_class_item.value->>'is_selected' = 'true'
	) AS product_class ON true
	ORDER BY product.id;

INSERT INTO public.permissions (code, description)
VALUES
	('eurocodeGlassType.create', 'Create Eurocode glass types'),
	('eurocodeGlassType.list', 'List Eurocode glass types'),
	('eurocodeGlassType.detail', 'View a Eurocode glass type'),
	('eurocodeGlassType.update', 'Update a Eurocode glass type'),
	('eurocodeGlassType.delete', 'Delete a Eurocode glass type'),
	('glassColor.create', 'Create glass colors'),
	('glassColor.list', 'List glass colors'),
	('glassColor.detail', 'View a glass color'),
	('glassColor.update', 'Update a glass color'),
	('glassColor.delete', 'Delete a glass color')
ON CONFLICT (code) DO NOTHING;

INSERT INTO public.role_permissions (role_id, permission_code)
SELECT
	'admin',
	permission.code
FROM public.permissions AS permission
WHERE permission.code IN (
	'eurocodeGlassType.create',
	'eurocodeGlassType.list',
	'eurocodeGlassType.detail',
	'eurocodeGlassType.update',
	'eurocodeGlassType.delete',
	'glassColor.create',
	'glassColor.list',
	'glassColor.detail',
	'glassColor.update',
	'glassColor.delete'
)
ON CONFLICT DO NOTHING;

CREATE OR REPLACE FUNCTION public.products_validate_glass_color()
RETURNS trigger AS
$$
DECLARE
	brand_group_id integer;
BEGIN
	IF NEW.glass_color_code IS NULL THEN
		RETURN NEW;
	END IF;

	SELECT brand.brand_group_id
	INTO brand_group_id
	FROM public.product_brands AS brand
	WHERE brand.id = NEW.product_brand_id;

	IF brand_group_id IS NOT NULL
		AND NOT EXISTS (
			SELECT 1
			FROM public.glass_colors AS color
			WHERE color.code = NEW.glass_color_code
				AND color.product_group_id = brand_group_id
		) THEN
		RAISE EXCEPTION
			'glass color % is not defined for product group %',
			NEW.glass_color_code,
			brand_group_id
			USING ERRCODE = '23503';
	END IF;

	RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER products_validate_glass_color_trigger
BEFORE INSERT OR UPDATE OF product_brand_id, glass_color_code
ON public.products
FOR EACH ROW
EXECUTE FUNCTION public.products_validate_glass_color();

CREATE OR REPLACE FUNCTION public.product_brands_validate_glass_colors_on_group_change()
RETURNS trigger AS
$$
BEGIN
	IF NEW.brand_group_id IS DISTINCT FROM OLD.brand_group_id
		AND EXISTS (
			SELECT 1
			FROM public.products AS product
			WHERE product.product_brand_id = NEW.id
				AND product.glass_color_code IS NOT NULL
				AND NOT EXISTS (
					SELECT 1
					FROM public.glass_colors AS color
					WHERE color.code = product.glass_color_code
						AND color.product_group_id = NEW.brand_group_id
				)
		) THEN
		RAISE EXCEPTION
			'product brand % cannot be moved to group % because some product glass colors are unavailable',
			NEW.id,
			NEW.brand_group_id
			USING ERRCODE = '23503';
	END IF;

	RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER product_brands_validate_glass_colors_on_group_change_trigger
BEFORE UPDATE OF brand_group_id
ON public.product_brands
FOR EACH ROW
EXECUTE FUNCTION public.product_brands_validate_glass_colors_on_group_change();

CREATE OR REPLACE FUNCTION public.glass_colors_restrict_referenced_change()
RETURNS trigger AS
$$
BEGIN
	IF EXISTS (
		SELECT 1
		FROM public.products AS product
		JOIN public.product_brands AS brand
			ON brand.id = product.product_brand_id
		WHERE product.glass_color_code = OLD.code
			AND brand.brand_group_id = OLD.product_group_id
	) THEN
		RAISE EXCEPTION
			'glass color % for product group % is referenced by products',
			OLD.code,
			OLD.product_group_id
			USING ERRCODE = '23503';
	END IF;

	RETURN OLD;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER glass_colors_restrict_referenced_delete_trigger
BEFORE DELETE ON public.glass_colors
FOR EACH ROW
EXECUTE FUNCTION public.glass_colors_restrict_referenced_change();

COMMIT;
