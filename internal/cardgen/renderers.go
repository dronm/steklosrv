package cardgen

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// registerDefaultRenderers registers every renderer code supported by the
// package. The codes correspond to card_block_lines.renderer_code values.
func registerDefaultRenderers(engine *Engine) {
	engine.Register("product_intro", renderProductIntro)
	engine.Register("glass_properties", renderGlassProperties)
	engine.Register("vehicle_applicability", renderVehicleApplicability)
	engine.Register("glass_type", renderGlassType)
	engine.Register("installation_side", renderInstallationSide)
	engine.Register("technical_data", renderTechnicalData)
	engine.Register("dimensions_weight", renderDimensionsWeight)
	engine.Register("brand", renderBrand)
	engine.Register("manufacturer", renderManufacturer)
	engine.Register("silkscreen", renderSilkscreen)
	engine.Register("sun_strip", renderSunStrip)
	engine.Register("sensor_window", renderSensorWindow)
	engine.Register("camera_window", renderCameraWindow)
	engine.Register("humidity_sensor", renderHumiditySensor)
	engine.Register("option_mount", renderOptionMount)
	engine.Register("mounting_accessories", renderMountingAccessories)
	engine.Register("heating", renderHeating)
	engine.Register("antennas", renderAntennas)
	engine.Register("vin_window", renderVINWindow)
	engine.Register("encapsulation", renderEncapsulation)
	engine.Register("glass_change", renderGlassChange)
	engine.Register("certification_marking", renderCertificationMarking)
	engine.Register("certification_compliance", renderCertificationCompliance)
	engine.Register("primary_oem_number", renderPrimaryOEMNumber)
	engine.Register("oem_cross_numbers", renderOEMCrossNumbers)
	engine.Register("oem_number_variants", renderOEMNumberVariants)
	engine.Register("manufacturer_articles", renderManufacturerArticles)
	engine.Register("applicability_intro", renderApplicabilityIntro)
	engine.Register("applicability_vehicles", renderApplicabilityVehicles)
	engine.Register("applicability_steering", renderApplicabilitySteering)
	engine.Register("applicability_annotations", renderApplicabilityAnnotations)
	engine.Register("applicability_calibration", renderApplicabilityCalibration)
	engine.Register("applicability_quality_note", renderApplicabilityQualityNote)
	engine.Register("applicability_technical_notes", renderApplicabilityTechnicalNotes)
	engine.Register("option_adas_camera", renderOptionADASCamera)
	engine.Register("option_sun_strip", renderOptionSunStrip)
	engine.Register("package_glass", renderPackageGlass)
}

// renderProductIntro builds the introductory product sentence with glass type,
// brand, country, and the principal product options.
func renderProductIntro(input Input, _ SnapshotLine) (string, error) {
	parts := []string{glassTypeTitle(input.EurocodeGlassTypeCode), "стекло"}
	if input.Brand.BrandGroupID == 1 || input.Brand.BrandGroupID == 2 {
		parts = append(parts, "оригинального производителя")
	}
	parts = append(parts, brandDisplayName(input.Brand))

	options := baseOptions(input)
	if len(options) == 0 {
		parts = append(parts, "без опций")
	} else {
		parts = append(parts, "с опциями:", strings.Join(options, ", "))
	}

	return compactWhitespace(strings.Join(nonEmpty(parts), " ")) + ";", nil
}

// renderGlassProperties describes the glass color and sun-strip properties.
func renderGlassProperties(input Input, _ SnapshotLine) (string, error) {
	properties := make([]string, 0, 2)
	if value := strings.TrimSpace(input.GlassColorName); value != "" {
		properties = append(properties, value)
	}
	if value := strings.TrimSpace(input.SunStripColorName); value != "" {
		properties = append(properties, value)
	}
	if len(properties) == 0 {
		return "", nil
	}

	prefix := "и свойствами:"
	if !strings.EqualFold(strings.TrimSpace(input.GlassColorCode), "CL") {
		prefix = "и уникальными свойствами:"
	}
	return prefix + " " + strings.Join(properties, ", ") + ";", nil
}

// renderVehicleApplicability lists compatible vehicles and steering position.
func renderVehicleApplicability(input Input, _ SnapshotLine) (string, error) {
	if len(input.VehicleApplicability) == 0 {
		return "", nil
	}
	result := "для авто: " + strings.Join(input.VehicleApplicability, " / ")
	switch strings.ToUpper(strings.TrimSpace(input.SteeringPositionCode)) {
	case "L", "LHD":
		result += " (руль слева)"
	case "R", "RHD":
		result += " (руль справа)"
	}
	return result + ".", nil
}

// renderGlassType converts the Eurocode glass type to a human-readable line.
func renderGlassType(input Input, _ SnapshotLine) (string, error) {
	value := strings.ToLower(glassTypeTitle(input.EurocodeGlassTypeCode))
	if value == "" {
		return "", nil
	}
	return "тип автостекла: " + value + ";", nil
}

// renderInstallationSide determines the installation side from the Eurocode
// glass type.
func renderInstallationSide(input Input, _ SnapshotLine) (string, error) {
	side := ""
	switch strings.ToUpper(strings.TrimSpace(input.EurocodeGlassTypeCode)) {
	case "A", "C", "D":
		side = "спереди"
	case "B", "E":
		side = "сзади"
	case "L", "F", "H":
		side = "слева"
	case "R", "T":
		side = "справа"
	}
	if side == "" {
		return "", nil
	}
	return "сторона установки: " + side + ";", nil
}

// renderTechnicalData describes manufacturing, mounting, and product quality.
func renderTechnicalData(input Input, _ SnapshotLine) (string, error) {
	manufacturing := strings.TrimSpace(input.GlassManufacturingName)
	switch strings.ToLower(manufacturing) {
	case "триплекс":
		manufacturing = "ламинированное (многослойное) - триплекс"
	case "сталинит":
		manufacturing = "калёное (сталинит)"
	}
	mount := strings.TrimSpace(input.GlassMountName)
	switch strings.ToLower(strings.TrimSpace(input.GlassMountCode)) {
	case "bonded":
		mount = "клеевое соединение"
	case "moulding":
		mount = "в резиновый молдинг"
	}
	parts := []string{"Технические данные:", manufacturing}
	if mount != "" {
		parts = append(parts, "тип монтажа -", mount)
	}
	parts = append(parts, "качество товара - новое;")
	return compactWhitespace(strings.Join(nonEmpty(parts), " ")), nil
}

// renderDimensionsWeight renders available product dimensions and net weight.
func renderDimensionsWeight(input Input, _ SnapshotLine) (string, error) {
	parts := make([]string, 0, 2)
	if input.Width != nil && input.Height != nil {
		parts = append(parts, fmt.Sprintf(
			"размеры (максимальные габариты): %s х %s мм.;",
			formatDecimal(*input.Width),
			formatDecimal(*input.Height),
		))
	}
	if input.Weight != nil {
		parts = append(parts, "вес стекла (нетто): "+formatDecimal(*input.Weight)+" кг.;")
	}
	return strings.Join(parts, " "), nil
}

// renderBrand renders the product brand when it is available.
func renderBrand(input Input, _ SnapshotLine) (string, error) {
	if strings.TrimSpace(input.Brand.Name) == "" {
		return "", nil
	}
	return "бренд: " + strings.TrimSpace(input.Brand.Name) + ";", nil
}

// renderManufacturer resolves manufacturer text from line parameters, then
// falls back to the brand production company or brand name.
func renderManufacturer(input Input, line SnapshotLine) (string, error) {
	if brandTexts, ok := line.Params["brand_text"].(map[string]any); ok {
		if value, ok := brandTexts[input.Brand.Code].(string); ok && strings.TrimSpace(value) != "" {
			return "производитель: " + strings.TrimSpace(value), nil
		}
	}
	value := strings.TrimSpace(input.Brand.ProductionCompany)
	if value == "" {
		value = strings.TrimSpace(input.Brand.Name)
	}
	if value == "" {
		return "", nil
	}
	return "производитель: " + value, nil
}

// renderSilkscreen describes perimeter silkscreen for bonded glass.
func renderSilkscreen(input Input, _ SnapshotLine) (string, error) {
	if strings.EqualFold(strings.TrimSpace(input.GlassMountCode), "bonded") {
		return "- шелкография (чёрная окантовка по периметру стекла);", nil
	}
	return "", nil
}

// renderSunStrip normalizes the configured marketplace sun-strip text as a
// list line.
func renderSunStrip(input Input, _ SnapshotLine) (string, error) {
	return ensureListLine(input.SunStripMarketplaceName), nil
}

// renderSensorWindow describes windows for rain and light sensors, including
// their arrangement or shape.
func renderSensorWindow(input Input, _ SnapshotLine) (string, error) {
	rain := input.HasFeature("rain_sensor")
	light := input.HasFeature("light_sensor")
	if !rain && !light {
		return "", nil
	}

	label := "- окно под датчик света"
	if rain {
		label = "- окно под датчики дождя и света"
	}
	arrangement := parameterFirst(input.Parameter("light_sensor_arrangement").Codes)
	shape := parameterFirst(input.Parameter("sensor_shape").Codes)
	if arrangement == "separate" {
		label += " (разнесены)"
	} else if phrase := sensorShapePhrase(shape); phrase != "" {
		label += " (" + phrase + ")"
	}
	return label + ";", nil
}

// renderCameraWindow describes ADAS camera windows, calibration system, count,
// and shape.
func renderCameraWindow(input Input, _ SnapshotLine) (string, error) {
	if !input.HasFeature("adas_camera") {
		return "", nil
	}
	count := 0
	if value := input.Parameter("camera_count").Integer; value != nil && *value > 0 {
		count = *value
	}
	label := "- окно для камеры ассистентов"
	if count > 1 {
		label = "- окна для камер ассистентов"
	}
	if calibration := cameraCalibrationPhrase(parameterFirst(input.Parameter("camera_calibration").Codes)); calibration != "" {
		label += " " + calibration
	}
	if shape := cameraShapePhrase(parameterFirst(input.Parameter("camera_shape").Codes), count); shape != "" {
		label += " (" + shape + ")"
	}
	return label + ";", nil
}

// renderHumiditySensor describes the humidity sensor according to its mounting
// parameter.
func renderHumiditySensor(input Input, _ SnapshotLine) (string, error) {
	if !input.HasFeature("humidity_sensor") {
		return "", nil
	}
	mount := parameterFirst(input.Parameter("silkscreen_window_mount").Codes)
	switch mount {
	case "sensor":
		return "- на стекле смонтирован датчик запотевания (влажности);", nil
	case "window":
		return "- окно под датчик запотевания (влажности);", nil
	case "place":
		return "- место под датчик запотевания (влажности);", nil
	default:
		return "", nil
	}
}

// renderOptionMount describes sensor, camera, and mirror mounting hardware.
func renderOptionMount(input Input, _ SnapshotLine) (string, error) {
	parameter := input.Parameter("option_mount_type")
	code := parameterFirst(parameter.Codes)
	text := optionMountPhrase(code)
	if input.HasFeature("camera_heat") {
		if text != "" {
			text += " "
		}
		text += "(с обогревом камеры)"
	}
	if text == "" {
		return "", nil
	}
	return "- " + text + ";", nil
}

// renderMountingAccessories describes universal and additional mounting
// accessories.
func renderMountingAccessories(input Input, _ SnapshotLine) (string, error) {
	universal := input.HasFeature("universal_mount")
	additional := input.HasFeature("additional_equipment")
	switch {
	case universal && additional:
		return "- дополнительное крепление (универсальная скоба);", nil
	case universal:
		return "- универсальная скоба;", nil
	case additional:
		return "- дополнительное крепление;", nil
	default:
		return "", nil
	}
}

// renderHeating lists the enabled heating systems and connector type.
func renderHeating(input Input, _ SnapshotLine) (string, error) {
	text := ""
	wiper := input.HasFeature("wiper_heat")
	wire := input.HasFeature("full_heat_wire")
	film := input.HasFeature("full_heat_film")
	switch {
	case wiper && wire:
		text = "полный обогрев всего стекла и дополнительно зоны покоя щёток стеклоочистителей (дворников), тип обогрева - нитевый"
	case wiper && film:
		text = "полный обогрев всего стекла, тип обогрева - плёночный (токообогреваемое покрытие) и обогрев зоны покоя щёток стеклоочистителей (дворников)"
	case wiper:
		text = "обогрев зоны покоя щёток стеклоочистителей (дворников), тип обогрева - нитевый"
	case wire:
		text = "полный обогрев всего стекла, тип обогрева - нитевый"
	case film:
		text = "полный обогрев всего стекла, тип обогрева - плёночный (токообогреваемое покрытие)"
	}
	if text == "" {
		return "", nil
	}
	if parameterFirst(input.Parameter("connector_type").Codes) == "original" {
		text += " с оригинальными коннекторами (фишками разъемов)"
	}
	return text + ";", nil
}

// renderAntennas lists the enabled emergency, radio, GPS, and television
// antennas.
func renderAntennas(input Input, _ SnapshotLine) (string, error) {
	parts := make([]string, 0, 4)
	if input.HasFeature("antenna") {
		parts = append(parts, "салонная антенна, усиливающая сигнал и расположенная в области, исключающей экранирование")
	}
	if input.HasFeature("era_glonass_antenna") {
		parts = append(parts, "место под датчики системы тревожного оповещения транспортного средства (Эра-Глонасс)")
	}
	if input.HasFeature("gps_antenna") {
		parts = append(parts, "салонная антенна, усиливающая сигнал сотовой связи и расположенная в области, исключающей экранирование")
	}
	if input.HasFeature("tv_antenna") {
		parts = append(parts, "салонная антенна, усиливающая ТВ-сигнал и расположенная в области, исключающей экранирование")
	}
	if len(parts) == 0 {
		return "", nil
	}
	return strings.Join(parts, ", ") + ";", nil
}

// renderVINWindow renders the VIN window option when present.
func renderVINWindow(input Input, _ SnapshotLine) (string, error) {
	if !input.HasFeature("vin_window") {
		return "", nil
	}
	return "окно под VIN-код;", nil
}

// renderEncapsulation describes glass encapsulation and moulding type.
func renderEncapsulation(input Input, _ SnapshotLine) (string, error) {
	if !input.HasFeature("encapsulation") {
		return "", nil
	}
	code := parameterFirst(input.Parameter("moulding_type").Codes)
	if text := mouldingPhrase(code); text != "" {
		return text + ";", nil
	}
	return "", nil
}

// renderGlassChange renders the normalized glass-change description and adds
// punctuation when needed.
func renderGlassChange(input Input, _ SnapshotLine) (string, error) {
	value := strings.TrimSpace(input.GlassChangeName)
	if value == "" {
		return "", nil
	}
	if !strings.HasSuffix(value, ";") && !strings.HasSuffix(value, ".") {
		value += ";"
	}
	return value, nil
}

// renderCertificationMarking builds the safety-glass marking statement from
// product class, glass type, construction, and brand.
func renderCertificationMarking(input Input, _ SnapshotLine) (string, error) {
	prefix := "Стекло"
	if input.HasProductClass("OEM") || input.HasProductClass("ARG") {
		prefix = "Стекло безопасное"
	}
	typeText := strings.ToLower(glassTypeTitle(input.EurocodeGlassTypeCode))
	construction := "закалённое"
	if strings.EqualFold(strings.TrimSpace(input.GlassManufacturingName), "триплекс") {
		construction = "многослойное безосколочное"
	}
	return compactWhitespace(fmt.Sprintf(
		"%s %s %s гнутое для транспортных средств, содержит маркировку с названием, товарным знаком - %s.",
		prefix,
		typeText,
		construction,
		brandDisplayName(input.Brand),
	)), nil
}

// renderCertificationCompliance renders GOST and customs-union compliance text
// for OEM and ARG product classes.
func renderCertificationCompliance(input Input, _ SnapshotLine) (string, error) {
	if !input.HasProductClass("OEM") && !input.HasProductClass("ARG") {
		return "", nil
	}
	return "Изготовлено в соответствии с ГОСТом 32565-2013 «Стекло безопасное для наземного транспорта. Технические условия». Соответствует требованиям Технического регламента Таможенного союза 018/2011 «О безопасности колёсных транспортных средств».", nil
}

// renderPrimaryOEMNumber renders the first original number marked as primary.
func renderPrimaryOEMNumber(input Input, _ SnapshotLine) (string, error) {
	for _, number := range input.OriginalNumbers {
		if number.IsPrimary {
			return compactWhitespace(fmt.Sprintf(
				"Оригинальный OEM номер %s: %s",
				number.VehicleBrandName,
				number.Formatted,
			)), nil
		}
	}
	return "", nil
}

// renderOEMCrossNumbers renders unique non-primary formatted OEM numbers.
func renderOEMCrossNumbers(input Input, _ SnapshotLine) (string, error) {
	values := make([]string, 0, len(input.OriginalNumbers))
	for _, number := range input.OriginalNumbers {
		if !number.IsPrimary && strings.TrimSpace(number.Formatted) != "" {
			values = append(values, strings.TrimSpace(number.Formatted))
		}
	}
	if len(values) == 0 {
		return "", nil
	}
	return "Оригинальные кросс-номера (номера замен): " + strings.Join(uniqueStrings(values), " / "), nil
}

// renderOEMNumberVariants renders unique unformatted original-number variants.
func renderOEMNumberVariants(input Input, _ SnapshotLine) (string, error) {
	values := make([]string, 0, len(input.OriginalNumbers))
	for _, number := range input.OriginalNumbers {
		if strings.TrimSpace(number.ArticleNum) != "" {
			values = append(values, strings.TrimSpace(number.ArticleNum))
		}
	}
	if len(values) == 0 {
		return "", nil
	}
	return "Варианты написания: " + strings.Join(uniqueStrings(values), " / "), nil
}

// renderManufacturerArticles combines the Eurocode, product article, and
// manufacturer articles in marketplace order.
func renderManufacturerArticles(input Input, _ SnapshotLine) (string, error) {
	values := make([]string, 0, len(input.BrandArticles)+2)
	if strings.TrimSpace(input.Eurocode) != "" {
		values = append(values, strings.TrimSpace(input.Eurocode))
	}
	articles := make([]BrandArticle, 0, len(input.BrandArticles)+1)
	if article := strings.TrimSpace(input.ProductArticleNum); article != "" {
		articles = append(articles, BrandArticle{BrandCode: input.Brand.Code, Article: article})
	}
	articles = append(articles, input.BrandArticles...)
	sort.SliceStable(articles, func(left int, right int) bool {
		return brandArticleOrder(articles[left].BrandCode) < brandArticleOrder(articles[right].BrandCode)
	})
	for _, article := range articles {
		if strings.TrimSpace(article.Article) != "" {
			values = append(values, strings.TrimSpace(article.Article))
		}
	}
	values = uniqueStrings(values)
	if len(values) == 0 {
		return "", nil
	}
	return "Еврокод и артикулы производителей стекла: " + strings.Join(values, " / "), nil
}

// renderApplicabilityIntro builds the workbook introduction to the expanded
// vehicle/body applicability list.
func renderApplicabilityIntro(input Input, _ SnapshotLine) (string, error) {
	parts := []string{
		"Данное",
		strings.ToLower(glassTypeTitle(input.EurocodeGlassTypeCode)),
		"стекло",
	}
	if input.HasProductClass("OEM") || input.HasProductClass("ARG") {
		parts = append(parts, "оригинального")
	}
	parts = append(
		parts,
		"производителя",
		brandDisplayName(input.Brand),
		"точно подходит для следующих моделей машин:",
	)

	return compactWhitespace(strings.Join(nonEmpty(parts), " ")), nil
}

// renderApplicabilityVehicles emits one workbook-format line per applicable
// vehicle body.
func renderApplicabilityVehicles(input Input, _ SnapshotLine) (string, error) {
	lines := make([]string, 0, len(input.VehicleApplicabilityDetails))
	for _, value := range input.VehicleApplicabilityDetails {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		value = strings.TrimRight(value, ";") + ";"
		lines = append(lines, value)
	}

	return strings.Join(uniqueStrings(lines), "\n"), nil
}

// renderApplicabilitySteering renders the product-level steering restriction.
func renderApplicabilitySteering(input Input, _ SnapshotLine) (string, error) {
	switch strings.ToUpper(strings.TrimSpace(input.SteeringPositionCode)) {
	case "R", "RHD":
		return "данное автостекло устанавливается только на модели с правым расположением руля;", nil
	case "L", "LHD":
		return "данное автостекло устанавливается только на модели с левым расположением руля;", nil
	default:
		return "", nil
	}
}

// renderApplicabilityAnnotations formats the condition, difference, and
// feature notes entered for applicable vehicle subgroups.
func renderApplicabilityAnnotations(input Input, _ SnapshotLine) (string, error) {
	lines := make([]string, 0, len(input.ApplicabilityAnnotations))
	for _, annotation := range input.ApplicabilityAnnotations {
		condition := strings.TrimSpace(annotation.Condition)
		if condition == "" {
			continue
		}
		parts := make([]string, 0, 3)
		lowerCondition := strings.ToLower(condition)
		switch {
		case strings.HasPrefix(lowerCondition, "подходит только"):
		case strings.HasPrefix(lowerCondition, "подходит "):
			condition = "подходит только " + strings.TrimSpace(condition[len("подходит "):])
		default:
			condition = "подходит только " + condition
		}
		parts = append(parts, condition)
		if differences := trimWrappingPunctuation(annotation.Differences, "(", ")"); differences != "" {
			parts = append(parts, "("+differences+")")
		}
		if features := strings.TrimSpace(annotation.Features); features != "" {
			features = strings.TrimSpace(strings.TrimLeft(features, "-–—"))
			if features != "" {
				parts = append(parts, "- "+features)
			}
		}
		if value := compactWhitespace(strings.Join(parts, " ")); value != "" {
			lines = append(lines, value)
		}
	}

	return strings.Join(uniqueStrings(lines), "\n"), nil
}

// renderApplicabilityCalibration renders the workbook warning associated with
// the selected camera-calibration code.
func renderApplicabilityCalibration(input Input, _ SnapshotLine) (string, error) {
	parameter := input.Parameter("camera_calibration")
	code := strings.ToLower(parameterFirst(parameter.Codes))
	text := calibrationWarningText(code)
	if text == "" {
		text = strings.TrimSpace(parameterFirst(parameter.Descriptions))
	}
	if text == "" {
		return "", nil
	}

	return "Важно: " + text + "!", nil
}

// renderApplicabilityQualityNote selects the workbook's OEM, ARG, or analogue
// explanation using the actual product class and applicable vehicle makes.
func renderApplicabilityQualityNote(input Input, _ SnapshotLine) (string, error) {
	brand := strings.TrimSpace(input.Brand.Name)
	if brand == "" {
		brand = strings.TrimSpace(input.Brand.DisplayName)
	}
	makes := uniqueStrings(input.VehicleBrandNames)
	if brand == "" || len(makes) == 0 {
		return "", nil
	}

	prefix := "стекло " + brand + " "
	makeNames := strings.Join(makes, " / ")
	switch {
	case input.HasProductClass("OEM") && strings.EqualFold(strings.TrimSpace(input.Brand.Code), "OEM"):
		return prefix + "в данной комплектации идёт на сборочный конвейер в оригинале, отсутствует лишь логотип " + makeNames + ", чаще всего поставляется в страховые компании для замены повреждённых оригинальных стёкол на равнозначные новые, когда важна и цена, и максимальное качество;", nil
	case input.HasProductClass("OEM"):
		return prefix + "является оригиналом, поставляется на сборочный конвейер завода изготовителя " + makeNames + ", а так же в автосалоны официальных дилеров данной марки, где цена учитывает, и высокое качество, и плату за сам бренд;", nil
	case input.HasProductClass("ARG"):
		return prefix + "полностью соответствует максимальному качеству и всем характеристикам оригинального стекла марки " + makeNames + ", т.к. изготовлено сертифицированным производителем оригинальных стёкол, поставляющим их, как на автомобильный конвейер, так и ведущим автосервисам по замене стёкол, является идеальным вариантом по соотношению цена/качество;", nil
	default:
		return prefix + "является аналогом по качеству и характеристикам, предъявляемым к стеклам автомобилей марки " + makeNames + ", но чётко соответствует заявленной комплектации, подходит, как эконом вариант, для установки специалистами, умеющими работать с подобными стеклами;", nil
	}
}

// renderApplicabilityTechnicalNotes includes supplier or manually maintained
// technical notes only when the product has an explicit source value.
func renderApplicabilityTechnicalNotes(input Input, _ SnapshotLine) (string, error) {
	text := strings.TrimSpace(input.SourceTechData)
	if text == "" {
		return "", nil
	}
	return "Технические особенности: " + text, nil
}

// renderPackageGlass describes the one glass supplied, using only known
// Eurocode glass types from the workbook or the existing type catalogue.
func renderPackageGlass(input Input, _ SnapshotLine) (string, error) {
	typeName := ""
	switch strings.ToUpper(strings.TrimSpace(input.EurocodeGlassTypeCode)) {
	case "A", "C":
		typeName = "ветровое (лобовое)"
	case "B":
		typeName = "заднего вида (заднее)"
	case "L":
		typeName = "боковое (левой стороны)"
	case "R":
		typeName = "боковое (правой стороны)"
	case "F", "G":
		typeName = strings.ToLower(glassTypeTitle(input.EurocodeGlassTypeCode))
	default:
		return "", nil
	}
	return "Стекло " + typeName + " - 1 шт.;", nil
}

// renderOptionSunStrip emits the options-section explanation whenever a
// sun-strip catalogue value is assigned to the product.
func renderOptionSunStrip(input Input, _ SnapshotLine) (string, error) {
	if strings.TrimSpace(input.SunStripColorName) == "" &&
		strings.TrimSpace(input.SunStripMarketplaceName) == "" {
		return "", nil
	}

	return "- солнцезащитная полоса (светофильтр, расположенный в верхней части ветрового стекла, снижающий интенсивность солнечного света, тем самым, обеспечивая защиту глаз, особенно в зимнее время, когда солнце длительное время находится на уровне глаз. На стёклах оригинальных производителей солнцезащитная полоса выполнена в виде цветного градиента, плавно переходящего в цвет стекла, высота всегда чётко сертифицирована по ГОСТу);", nil
}

// renderOptionADASCamera selects the singular or plural workbook wording from
// the configured camera count.
func renderOptionADASCamera(input Input, _ SnapshotLine) (string, error) {
	if !input.HasFeature("adas_camera") {
		return "", nil
	}
	label := "камера ассистентов"
	if count := input.Parameter("camera_count").Integer; count != nil && *count > 1 {
		label = "камеры ассистентов"
	}
	return "- " + label + " (автоматическое включение дальнего света фар на трассе, обнаружение дорожных знаков, удержание автомобиля в полосе и иных функций, обеспечивающих работу систем безопасности и помощи водителю);", nil
}

// baseOptions returns the compact list of principal sensors, cameras, heating,
// and special properties used in the introductory sentence.
func baseOptions(input Input) []string {
	result := make([]string, 0, 8)
	rain := input.HasFeature("rain_sensor")
	light := input.HasFeature("light_sensor")
	humidity := input.HasFeature("humidity_sensor")
	switch {
	case rain && humidity:
		result = append(result, "датчики (дождя, света и запотевания)")
	case rain:
		result = append(result, "датчики (дождя и света)")
	case light && humidity:
		result = append(result, "датчики (света и запотевания)")
	case light:
		result = append(result, "датчик света")
	case humidity:
		result = append(result, "датчик запотевания")
	}
	if input.HasFeature("adas_camera") {
		count := input.Parameter("camera_count").Integer
		if count == nil || *count <= 1 {
			result = append(result, "камера (ассистентов)")
		} else {
			result = append(result, "камеры (ассистентов)")
		}
	}
	if input.HasFeature("antenna") {
		result = append(result, "антенна")
	}
	if input.HasFeature("era_glonass_antenna") {
		result = append(result, "Эра-Глонасс")
	}
	if input.HasFeature("gps_antenna") {
		result = append(result, "GPS-антенна")
	}
	if input.HasFeature("tv_antenna") {
		result = append(result, "ТВ-антенна")
	}
	if input.HasFeature("wiper_heat") {
		result = append(result, "обогрев дворников")
	}
	if input.HasFeature("full_heat_wire") || input.HasFeature("full_heat_film") {
		result = append(result, "полный обогрев всего стекла")
	}
	if input.HasProperty("hud") {
		result = append(result, "для проекции")
	}
	if input.HasProperty("hydrophobic") {
		result = append(result, "гидрофобное")
	}
	return result
}

// glassTypeTitle maps a Eurocode glass type to its Russian display title.
func glassTypeTitle(code string) string {
	switch strings.ToUpper(strings.TrimSpace(code)) {
	case "A", "C":
		return "Ветровое"
	case "B":
		return "Заднее"
	case "L":
		return "Левое"
	case "R":
		return "Правое"
	case "F":
		return "Боковое"
	case "G":
		return "Панорамное"
	default:
		return ""
	}
}

// brandDisplayName formats the brand consistently with the workbook's
// marketplace-display column.
func brandDisplayName(brand Brand) string {
	if displayName := strings.TrimSpace(brand.DisplayName); displayName != "" {
		return displayName
	}
	name := strings.TrimSpace(brand.Name)
	country := strings.TrimSpace(brand.CountryName)
	if name == "" || country == "" {
		return name
	}
	return name + " (" + country + ")"
}

// calibrationWarningText maps camera-calibration catalogue codes to the
// explanatory text from the workbook's Properties table.
func calibrationWarningText(code string) string {
	switch strings.ToLower(strings.TrimSpace(code)) {
	case "static", "стат":
		return "после замены стекла для корректной работы всех система помощи водителю ADAS необходима статическая калибровка камеры"
	case "dynamic", "динам":
		return "после замены стекла для корректной работы всех система помощи водителю ADAS желательна динамическая калибровка камеры"
	case "static_dynamic", "стат&динам":
		return "после замены стекла для корректной работы всех система помощи водителю ADAS необходимы статическая и динамическая калибровки камеры"
	case "kafas":
		return "после замены стекла для корректной работы всех система помощи водителю KAFAS/КАФАС желательна динамическая калибровка камеры"
	case "afl":
		return "после замены стекла для корректной работы адаптивной системой освещения AFL желательна динамическая калибровка камеры"
	case "afl_plus", "afl+":
		return "после замены стекла для корректной работы адаптивной системой освещения AFL необходима статическая калибровка камеры"
	case "ils":
		return "после замены стекла для корректной работы адаптивной системой освещения ILS / Multibeam LED необходима статическая калибровка камеры"
	case "digital":
		return "после замены стекла для корректной работы адаптивной системой освещения Multibeam LED / Digital Light необходимы статическая и динамическая калибровки камеры"
	case "matrix":
		return "после замены стекла для корректной работы адаптивной системой освещения AFS / Matrix LED необходима статическая калибровка камеры"
	case "pdls":
		return "после замены стекла для корректной работы адаптивной системой освещения PDLS необходима статическая калибровка камеры"
	case "afs":
		return "после замены стекла для корректной работы адаптивной системой освещения AFS необходима статическая калибровка камеры"
	case "iq":
		return "после замены стекла для корректной работы адаптивной системой освещения AFS / IQ.Light необходима статическая калибровка камеры"
	case "tss":
		return "после замены стекла для корректной работы всех система активной помощи водителю Toyota Safety Sense необходима статическая калибровка камеры"
	case "lss":
		return "после замены стекла для корректной работы всех система активной помощи водителю Lexus Safety System+ необходима статическая калибровка камеры"
	case "eyesight":
		return "после замены стекла для корректной работы всех система помощи водителю EyeSight необходимы статическая и динамическая калибровки камеры"
	case "not_required", "-":
		return "калибровка камеры после замены стекла не требуется"
	case "required", "+", "unknown", "???":
		return "требуется калибровка камеры после замены стекла"
	default:
		return ""
	}
}

// sensorShapePhrase maps a sensor-window shape code to Russian text.
func sensorShapePhrase(code string) string {
	switch code {
	case "small_circle":
		return "круглой формы, диаметр - 28 мм."
	case "large_circle":
		return "круглой формы, диаметр - 40 мм."
	case "drop":
		return "каплевидной формы"
	case "rectangle":
		return "прямоугольной формы"
	case "diamond":
		return "ромбовидной формы"
	default:
		return ""
	}
}

// cameraCalibrationPhrase maps a calibration code to the corresponding ADAS
// system phrase.
func cameraCalibrationPhrase(code string) string {
	switch code {
	case "", "not_required", "required", "unknown", "-", "+", "???":
		return ""
	case "kafas":
		return "системы KAFAS/КАФАС"
	case "afl", "afl_plus":
		return "системы AFL"
	case "ils":
		return "системы ILS / Multibeam LED"
	case "digital":
		return "системы LED / Digital Light"
	case "matrix":
		return "системы AFS / Matrix LED"
	case "pdls":
		return "системы PDLS"
	case "afs":
		return "системы AFS"
	case "iq":
		return "системы AFS / IQ.Light"
	case "tss":
		return "системы Toyota Safety Sense"
	case "lss":
		return "системы Lexus Safety System+"
	case "eyesight":
		return "системы EyeSight"
	case "static", "dynamic", "static_dynamic":
		return "системы ADAS"
	default:
		return ""
	}
}

// cameraShapePhrase describes a camera-window shape for the supplied camera
// count.
func cameraShapePhrase(code string, count int) string {
	countText := numberOfCameras(count)
	switch code {
	case "small_trapezoid":
		return "в форме малой трапеции под " + countText
	case "medium_trapezoid":
		return "в форме средней трапеции под " + countText
	case "large_trapezoid":
		return "в форме широкой трапеции под " + countText
	case "two_trapezoids":
		return "в форме двух трапеций под " + countText
	case "three_trapezoids":
		return "в форме трёх трапеций под " + countText
	case "one_trapezoid_cutout":
		return "в форме трапеции и выреза под " + countText
	case "two_trapezoids_cutout":
		return "в форме двух трапеций и выреза под " + countText
	case "cutout":
		return "вырез в шелкографии под " + countText
	case "unknown", "???":
		return "трапеция под " + countText
	default:
		return ""
	}
}

// numberOfCameras returns a grammatically suitable Russian camera count.
func numberOfCameras(count int) string {
	switch count {
	case 0:
		return "камеру"
	case 1:
		return "одну камеру"
	case 2:
		return "две камеры"
	case 3:
		return "три камеры"
	case 4:
		return "четыре камеры"
	case 5:
		return "пять камер"
	}
	if count < 0 {
		return "одну камеру"
	}
	return strconv.Itoa(count) + " камер"
}

// optionMountPhrase maps an option-mount code to Russian marketplace text.
func optionMountPhrase(code string) string {
	switch code {
	case "rain_mirror":
		return "крепёж под датчики (дождя и света), крепление зеркала"
	case "rain_equals_mirror":
		return "крепёж под датчики (дождя и света) и зеркало"
	case "mirror":
		return "крепление зеркала"
	case "lens_mirror":
		return "линза под датчики (дождя и света), крепление зеркала"
	case "rain_camera_equals_mirror":
		return "крепёж под датчики (дождя и света), камеру и зеркало"
	case "camera_equals_mirror":
		return "крепёж под камеру и зеркало"
	case "rain_equals_mirror_bracket":
		return "скоба под датчики (дождя и света) и зеркало"
	case "rain_humidity_mirror":
		return "крепёж под датчики (дождя, света и запотевания), крепление зеркала"
	case "rain_humidity_equals_mirror":
		return "крепёж под датчики (дождя, света и запотевания) и зеркало"
	case "none", "unknown", "-", "???":
		return "без крепежа"
	default:
		return ""
	}
}

// mouldingPhrase maps a moulding code to an encapsulation description.
func mouldingPhrase(code string) string {
	switch code {
	case "top_bottom":
		return "инкапсуляция (оригинальные молдинги верхний и нижний)"
	case "perimeter":
		return "инкапсуляция (оригинальный П-образный молдинг  - литой сверху и с боков)"
	case "bottom":
		return "инкапсуляция (оригинальный молдинг нижний)"
	case "top":
		return "инкапсуляция (оригинальный молдинг верхний)"
	case "perimeter_bottom":
		return "инкапсуляция (оригинальные молдинги П-образный и нижний)"
	case "left_perimeter":
		return "инкапсуляция (оригинальные молдинги боковые - левый и правый)"
	case "unknown", "???":
		return "инкапсуляция (оригинальные молдинги)"
	default:
		return ""
	}
}

// ensureListLine trims a value and ensures list prefix and terminal
// punctuation.
func ensureListLine(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	if !strings.HasPrefix(value, "-") {
		value = "- " + value
	}
	if !strings.HasSuffix(value, ";") && !strings.HasSuffix(value, ".") {
		value += ";"
	}
	return value
}

// trimWrappingPunctuation removes one optional pair of wrapper characters
// without changing the annotation text inside it.
func trimWrappingPunctuation(value string, left string, right string) string {
	value = strings.TrimSpace(value)
	if strings.HasPrefix(value, left) {
		value = strings.TrimSpace(strings.TrimPrefix(value, left))
	}
	if strings.HasSuffix(value, right) {
		value = strings.TrimSpace(strings.TrimSuffix(value, right))
	}
	return value
}

// parameterFirst returns the trimmed first parameter value, if any.
func parameterFirst(values []string) string {
	if len(values) == 0 {
		return ""
	}
	return strings.TrimSpace(values[0])
}

// formatDecimal formats a decimal without unnecessary trailing zeroes.
func formatDecimal(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}

// brandArticleOrder returns the display priority for known manufacturer codes.
func brandArticleOrder(code string) int {
	switch strings.ToUpper(strings.TrimSpace(code)) {
	case "AGC":
		return 10
	case "FYG", "FUYAO", "FUYAO GLASS":
		return 20
	case "PILKINGTON":
		return 30
	case "SEKURIT":
		return 40
	case "GLAVISTA":
		return 50
	default:
		return 100
	}
}

// uniqueStrings removes empty and case-insensitive duplicate strings while
// retaining the first occurrence order.
func uniqueStrings(values []string) []string {
	result := make([]string, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		key := strings.ToLower(value)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, value)
	}
	return result
}

// compactWhitespace collapses all whitespace runs to single spaces.
func compactWhitespace(value string) string {
	return strings.Join(strings.Fields(value), " ")
}

// nonEmpty trims values and removes empty entries without changing order.
func nonEmpty(values []string) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			result = append(result, strings.TrimSpace(value))
		}
	}
	return result
}
