package services

// The version-one layout follows siteTemplate(1).xlsx, in reading order.
// Product copy is supplied by explicitly mapped active site rule blocks;
// shared contact copy comes from the work schedules catalogue.
type siteCardSectionDefinition struct {
	Code       string
	Label      string
	Type       string
	Scope      string
	Slot       string
	Page       int
	Row        int
	Column     int
	Columns    int
	Cell       string
	BlockCodes []string
}

var siteCardSections = []siteCardSectionDefinition{
	{Code: "site_header", Label: "ОРИГИНАЛЬНЫЕ АВТОСТЕКЛА (шапка)", Type: "image", Scope: "bank", Slot: "site_header", Page: 1, Row: 3, Column: 1, Columns: 1, Cell: "D3", BlockCodes: nil},
	{Code: "glass_title", Label: "ЗАГОЛОВОК СТЕКЛА", Type: "title", Scope: "rules", Slot: "", Page: 1, Row: 17, Column: 1, Columns: 1, Cell: "D17", BlockCodes: nil},
	{Code: "main", Label: "ГЛАВНОЕ ФОТО", Type: "image", Scope: "vehicle", Slot: "main", Page: 1, Row: 22, Column: 1, Columns: 3, Cell: "D22", BlockCodes: nil},
	{Code: "catalog", Label: "ФОТО АВТО", Type: "image", Scope: "vehicle", Slot: "catalog", Page: 1, Row: 22, Column: 2, Columns: 3, Cell: "AJ22", BlockCodes: nil},
	{Code: "glass_inside", Label: "ФОТО СТЕКЛА (изнутри)", Type: "image", Scope: "common", Slot: "glass_inside", Page: 1, Row: 22, Column: 3, Columns: 3, Cell: "BP22", BlockCodes: nil},
	{Code: "base_intro", Label: "БАЗОВОЕ ОПИСАНИЕ (вводное)", Type: "text", Scope: "rules", Slot: "", Page: 1, Row: 44, Column: 1, Columns: 2, Cell: "D44", BlockCodes: []string{"site_base_intro"}},
	{Code: "base_clarification", Label: "БАЗОВОЕ ОПИСАНИЕ (уточнение)", Type: "text", Scope: "rules", Slot: "", Page: 1, Row: 44, Column: 2, Columns: 2, Cell: "AZ44", BlockCodes: []string{"site_base_clarification"}},
	{Code: "technical_general", Label: "ТЕХНИЧЕСКИЕ ХАРАКТЕРИСТИКИ (общее)", Type: "text", Scope: "rules", Slot: "", Page: 2, Row: 57, Column: 1, Columns: 2, Cell: "D57", BlockCodes: []string{"site_technical_general"}},
	{Code: "technical_equipment", Label: "ТЕХНИЧЕСКИЕ ХАРАКТЕРИСТИКИ (дополнительное оборудование)", Type: "text", Scope: "rules", Slot: "", Page: 2, Row: 57, Column: 2, Columns: 2, Cell: "AZ57", BlockCodes: []string{"site_technical_equipment"}},
	{Code: "technical_certification", Label: "ТЕХНИЧЕСКИЕ ХАРАКТЕРИСТИКИ (сертификация)", Type: "text", Scope: "rules", Slot: "", Page: 2, Row: 70, Column: 1, Columns: 1, Cell: "D70", BlockCodes: []string{"site_technical_certification"}},
	{Code: "options_inside", Label: "ФОТО ОПЦИЙ (изнутри)", Type: "image", Scope: "common", Slot: "options_inside", Page: 2, Row: 76, Column: 1, Columns: 2, Cell: "O76", BlockCodes: nil},
	{Code: "options_external", Label: "ФОТО ОПЦИЙ (снаружи)", Type: "image", Scope: "common", Slot: "options_external", Page: 2, Row: 76, Column: 2, Columns: 2, Cell: "BE76", BlockCodes: nil},
	{Code: "catalogue_numbers", Label: "КАТАЛОЖНЫЕ НОМЕРА", Type: "text", Scope: "rules", Slot: "", Page: 2, Row: 97, Column: 1, Columns: 1, Cell: "AB97", BlockCodes: []string{"site_catalogue_numbers", "catalogue_numbers"}},
	{Code: "applicability", Label: "ПРИМЕНЯЕМОСТЬ (автомобили список)", Type: "text", Scope: "rules", Slot: "", Page: 3, Row: 111, Column: 1, Columns: 1, Cell: "D111", BlockCodes: []string{"site_applicability", "applicability"}},
	{Code: "customer", Label: "ФОТО АВТО (клиенты)", Type: "image", Scope: "vehicle", Slot: "customer", Page: 3, Row: 131, Column: 1, Columns: 1, Cell: "AJ131", BlockCodes: nil},
	{Code: "notes", Label: "ПРИМЕЧАНИЯ", Type: "text", Scope: "rules", Slot: "", Page: 3, Row: 153, Column: 1, Columns: 1, Cell: "D153", BlockCodes: []string{"site_notes"}},
	{Code: "equipment_1", Label: "ФОТО ОСНАЩЕНИЯ № 1", Type: "image", Scope: "common", Slot: "equipment_1", Page: 4, Row: 165, Column: 1, Columns: 3, Cell: "D165", BlockCodes: nil},
	{Code: "equipment_2", Label: "ФОТО ОСНАЩЕНИЯ № 2", Type: "image", Scope: "common", Slot: "equipment_2", Page: 4, Row: 165, Column: 2, Columns: 3, Cell: "AJ165", BlockCodes: nil},
	{Code: "equipment_3", Label: "ФОТО ОСНАЩЕНИЯ № 3", Type: "image", Scope: "common", Slot: "equipment_3", Page: 4, Row: 165, Column: 3, Columns: 3, Cell: "BP165", BlockCodes: nil},
	{Code: "equipment_4", Label: "ФОТО ОСНАЩЕНИЯ № 4", Type: "image", Scope: "common", Slot: "equipment_4", Page: 4, Row: 186, Column: 1, Columns: 3, Cell: "D186", BlockCodes: nil},
	{Code: "equipment_5", Label: "ФОТО ОСНАЩЕНИЯ № 5", Type: "image", Scope: "common", Slot: "equipment_5", Page: 4, Row: 186, Column: 2, Columns: 3, Cell: "AJ186", BlockCodes: nil},
	{Code: "equipment_6", Label: "ФОТО ОСНАЩЕНИЯ № 6", Type: "image", Scope: "common", Slot: "equipment_6", Page: 4, Row: 186, Column: 3, Columns: 3, Cell: "BP186", BlockCodes: nil},
	{Code: "options", Label: "ОПЦИИ", Type: "text", Scope: "rules", Slot: "", Page: 4, Row: 208, Column: 1, Columns: 1, Cell: "D208", BlockCodes: []string{"site_options", "options"}},
	{Code: "arg", Label: "ARG (почему выбирают AGC)", Type: "text", Scope: "rules", Slot: "", Page: 5, Row: 219, Column: 1, Columns: 1, Cell: "D219", BlockCodes: []string{"site_arg", "arg"}},
	{Code: "brand_properties", Label: "ФОТО БРЕНДА ПРОИЗВОДИТЕЛЯ & свойства", Type: "image", Scope: "common", Slot: "brand_properties", Page: 5, Row: 237, Column: 1, Columns: 2, Cell: "O237", BlockCodes: nil},
	{Code: "comparison", Label: "СРАВНИТЕЛЬНЫЙ АНАЛИЗ ПРОИЗВОДИТЕЛЕЙ", Type: "image", Scope: "group", Slot: "comparison", Page: 5, Row: 237, Column: 2, Columns: 2, Cell: "BE237", BlockCodes: nil},
	{Code: "original_glass", Label: "OA (почему выбирают Оригинальные Автостёкла)", Type: "text", Scope: "rules", Slot: "", Page: 5, Row: 259, Column: 1, Columns: 1, Cell: "D259", BlockCodes: []string{"site_original_glass", "original_glass"}},
	{Code: "delivery", Label: "ДОСТАВКА", Type: "text", Scope: "rules", Slot: "", Page: 6, Row: 273, Column: 1, Columns: 1, Cell: "D273", BlockCodes: []string{"site_delivery", "delivery"}},
	{Code: "packaging", Label: "ФОТО УПАКОВКА", Type: "image", Scope: "group", Slot: "packaging", Page: 6, Row: 293, Column: 1, Columns: 2, Cell: "O293", BlockCodes: nil},
	{Code: "package_contents", Label: "КОМПЛЕКТНОСТЬ", Type: "text", Scope: "rules", Slot: "", Page: 6, Row: 293, Column: 2, Columns: 2, Cell: "BE293", BlockCodes: []string{"site_package_contents", "package_contents"}},
	{Code: "important_clarification", Label: "УТОЧНЕНИЕ (важно)", Type: "text", Scope: "rules", Slot: "", Page: 6, Row: 315, Column: 1, Columns: 1, Cell: "D315", BlockCodes: []string{"site_important_clarification"}},
	{Code: "warranty_quality", Label: "ГАРАНТИЯ И КАЧЕСТВО", Type: "text", Scope: "rules", Slot: "", Page: 7, Row: 327, Column: 1, Columns: 1, Cell: "D327", BlockCodes: []string{"site_warranty_quality", "warranty_quality"}},
	{Code: "certificates", Label: "СЕРТИФИКАТЫ И ДОСТИЖЕНИЯ", Type: "image", Scope: "certificate", Slot: "binding-or-group-fallback", Page: 7, Row: 347, Column: 1, Columns: 1, Cell: "AJ347", BlockCodes: nil},
	{Code: "return_warranty", Label: "ГАРАНТИЯ ВОЗВРАТА", Type: "text", Scope: "rules", Slot: "", Page: 7, Row: 369, Column: 1, Columns: 1, Cell: "D369", BlockCodes: []string{"site_return_warranty"}},
	{Code: "payment", Label: "ОПЛАТА", Type: "text", Scope: "rules", Slot: "", Page: 8, Row: 381, Column: 1, Columns: 1, Cell: "D381", BlockCodes: []string{"site_payment", "payment"}},
	{Code: "purchase_action", Label: "КУПИТЬ АВТОСТЕКЛО", Type: "action", Scope: "site_configuration", Slot: "", Page: 8, Row: 395, Column: 1, Columns: 1, Cell: "AB395", BlockCodes: nil},
	{Code: "map", Label: "КАРТА", Type: "image", Scope: "site_configuration", Slot: "", Page: 8, Row: 401, Column: 1, Columns: 2, Cell: "O401", BlockCodes: nil},
	{Code: "contacts_schedule", Label: "КОНТАКТЫ И ГРАФИК РАБОТЫ", Type: "text", Scope: "work_schedules", Slot: "", Page: 8, Row: 401, Column: 2, Columns: 2, Cell: "BE401", BlockCodes: nil},
	{Code: "advertisement", Label: "ОБЪЯВЛЕНИЕ", Type: "text", Scope: "rules", Slot: "", Page: 8, Row: 423, Column: 1, Columns: 1, Cell: "D423", BlockCodes: []string{"site_advertisement", "advertisement"}},
	{Code: "other_glass_variants", Label: "ДРУГИЕ ВАРИАНТЫ АВТОСТЕКОЛ", Type: "text", Scope: "rules", Slot: "", Page: 9, Row: 435, Column: 1, Columns: 1, Cell: "D435", BlockCodes: []string{"site_other_glass_variants"}},
	{Code: "additional_products", Label: "ДОПОЛНИТЕЛЬНЫЕ ТОВАРЫ", Type: "text", Scope: "rules", Slot: "", Page: 9, Row: 453, Column: 1, Columns: 1, Cell: "D453", BlockCodes: []string{"site_additional_products"}},
	{Code: "legal_footer", Label: "ПРАВОВЫЕ ДОКУМЕНТЫ (подвал)", Type: "legal", Scope: "site_configuration", Slot: "", Page: 9, Row: 479, Column: 1, Columns: 1, Cell: "D479", BlockCodes: []string{"site_legal_footer"}},
}
