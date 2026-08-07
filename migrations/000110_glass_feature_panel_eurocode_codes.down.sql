BEGIN;

DROP VIEW public.glass_feature_panel_items_list;

DELETE FROM public.glass_feature_panel_items
WHERE feature_code = 'vin_window'
	AND panel_code = 'windows';

UPDATE public.glass_feature_panel_items
SET label = 'обогрев щёток'
WHERE feature_code = 'wiper_heat';

ALTER TABLE public.glass_feature_panel_items
	DROP CONSTRAINT glass_feature_panel_items_eurocode_option_code_check;

ALTER TABLE public.glass_feature_panel_items
	DROP COLUMN eurocode_option_code;

CREATE VIEW public.glass_feature_panel_items_list AS
SELECT
	item.id,
	panel.code AS panel_code,
	panel.name AS panel_name,
	panel.sort_order AS panel_sort_order,
	item.item_type,
	item.feature_code,
	item.parameter_code,
	item.static_value,
	item.label,
	item.sort_order
FROM public.glass_feature_panel_items AS item
JOIN public.glass_feature_panels AS panel
	ON panel.code = item.panel_code
WHERE panel.is_active
	AND item.is_active;

COMMIT;
