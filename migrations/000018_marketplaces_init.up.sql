INSERT INTO public.marketplaces (code, name, description, sort_order)
VALUES
	('avito', 'Avito', 'Marketplace card output compatible with the workbook Сборка AVITO section.', 10),
	('drom', 'Drom', 'Marketplace card output compatible with the workbook Сборка DROM section.', 20),
	('ozon', 'Ozon', 'Marketplace card output compatible with the workbook Ozon card format.', 30)
ON CONFLICT (code) DO UPDATE SET
	name = EXCLUDED.name,
	description = EXCLUDED.description,
	sort_order = EXCLUDED.sort_order,
	is_active = true,
	updated_at = now();
