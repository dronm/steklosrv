package cardgen

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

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
}

func renderProductIntro(input Input, _ SnapshotLine) (string, error) {
	parts := []string{glassTypeTitle(input.EurocodeGlassTypeCode), "стекло"}
	if input.Brand.BrandGroupID == 1 || input.Brand.BrandGroupID == 2 {
		parts = append(parts, "оригинального производителя")
	}
	brand := strings.TrimSpace(input.Brand.Name)
	if input.Brand.CountryName != "" {
		brand += " (" + strings.TrimSpace(input.Brand.CountryName) + ")"
	}
	parts = append(parts, brand)

	options := baseOptions(input)
	if len(options) == 0 {
		parts = append(parts, "без опций")
	} else {
		parts = append(parts, "с опциями:", strings.Join(options, ", "))
	}

	return compactWhitespace(strings.Join(nonEmpty(parts), " ")) + ";", nil
}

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

func renderVehicleApplicability(input Input, _ SnapshotLine) (string, error) {
	if len(input.VehicleApplicability) == 0 {
		return "", nil
	}
	result := "для авто: " + strings.Join(input.VehicleApplicability, " / ")
	switch strings.ToUpper(strings.TrimSpace(input.SteeringPositionCode)) {
	case "L":
		result += " (руль слева)"
	case "R":
		result += " (руль справа)"
	}
	return result + ".", nil
}

func renderGlassType(input Input, _ SnapshotLine) (string, error) {
	value := strings.ToLower(glassTypeTitle(input.EurocodeGlassTypeCode))
	if value == "" {
		return "", nil
	}
	return "тип автостекла: " + value + ";", nil
}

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

func renderBrand(input Input, _ SnapshotLine) (string, error) {
	if strings.TrimSpace(input.Brand.Name) == "" {
		return "", nil
	}
	return "бренд: " + strings.TrimSpace(input.Brand.Name) + ";", nil
}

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

func renderSilkscreen(input Input, _ SnapshotLine) (string, error) {
	if strings.EqualFold(strings.TrimSpace(input.GlassMountCode), "bonded") {
		return "- шелкография (чёрная окантовка по периметру стекла);", nil
	}
	return "", nil
}

func renderSunStrip(input Input, _ SnapshotLine) (string, error) {
	return ensureListLine(input.SunStripMarketplaceName), nil
}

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

func renderCameraWindow(input Input, _ SnapshotLine) (string, error) {
	if !input.HasFeature("adas_camera") {
		return "", nil
	}
	count := 1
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

func renderHumiditySensor(input Input, _ SnapshotLine) (string, error) {
	if !input.HasFeature("humidity_sensor") {
		return "", nil
	}
	mount := parameterFirst(input.Parameter("silkscreen_window_mount").Codes)
	switch mount {
	case "window":
		return "- окно под датчик запотевания (влажности);", nil
	case "place":
		return "- место под датчик запотевания (влажности);", nil
	default:
		return "- на стекле смонтирован датчик запотевания (влажности);", nil
	}
}

func renderOptionMount(input Input, _ SnapshotLine) (string, error) {
	parameter := input.Parameter("option_mount_type")
	code := parameterFirst(parameter.Codes)
	text := optionMountPhrase(code)
	if text == "" {
		if !input.HasFeature("rain_sensor") &&
			!input.HasFeature("light_sensor") &&
			!input.HasFeature("humidity_sensor") &&
			!input.HasFeature("adas_camera") &&
			!input.HasFeature("universal_mount") &&
			!input.HasFeature("camera_heat") {
			return "", nil
		}
		text = "без крепежа"
	}
	if input.HasFeature("camera_heat") {
		text += " (с обогревом камеры)"
	}
	return "- " + text + ";", nil
}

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

func renderHeating(input Input, _ SnapshotLine) (string, error) {
	parts := make([]string, 0, 3)
	if input.HasFeature("wiper_heat") {
		parts = append(parts, "обогрев зоны покоя щёток стеклоочистителей (дворников), тип обогрева - нитевый")
	}
	if input.HasFeature("full_heat_wire") {
		parts = append(parts, "полный обогрев всего стекла, тип обогрева - нитевый")
	}
	if input.HasFeature("full_heat_film") {
		parts = append(parts, "полный обогрев всего стекла, тип обогрева - плёночный")
	}
	if parameterFirst(input.Parameter("connector_type").Codes) == "original" {
		parts = append(parts, "с оригинальными коннекторами (фишками разъемов)")
	}
	if len(parts) == 0 {
		return "", nil
	}
	return strings.Join(parts, ", ") + ";", nil
}

func renderAntennas(input Input, _ SnapshotLine) (string, error) {
	parts := make([]string, 0, 4)
	if input.HasFeature("era_glonass_antenna") {
		parts = append(parts, "место под датчики системы тревожного оповещения транспортного средства (Эра-Глонасс)")
	}
	if input.HasFeature("antenna") {
		parts = append(parts, "салонная радиоантенна")
	}
	if input.HasFeature("gps_antenna") {
		parts = append(parts, "GPS-антенна")
	}
	if input.HasFeature("tv_antenna") {
		parts = append(parts, "ТВ-антенна")
	}
	if len(parts) == 0 {
		return "", nil
	}
	return strings.Join(parts, ", ") + ";", nil
}

func renderVINWindow(input Input, _ SnapshotLine) (string, error) {
	if !input.HasFeature("vin_window") {
		return "", nil
	}
	return "окно под VIN-код;", nil
}

func renderEncapsulation(input Input, _ SnapshotLine) (string, error) {
	if !input.HasFeature("encapsulation") {
		return "", nil
	}
	code := parameterFirst(input.Parameter("moulding_type").Codes)
	if text := mouldingPhrase(code); text != "" {
		return text + ";", nil
	}
	return "инкапсуляция (литой молдинг по периметру стекла);", nil
}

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
		strings.TrimSpace(input.Brand.Name),
	)), nil
}

func renderCertificationCompliance(input Input, _ SnapshotLine) (string, error) {
	if !input.HasProductClass("OEM") && !input.HasProductClass("ARG") {
		return "", nil
	}
	return "Изготовлено в соответствии с ГОСТом 32565-2013 «Стекло безопасное для наземного транспорта. Технические условия». Соответствует требованиям Технического регламента Таможенного союза 018/2011 «О безопасности колёсных транспортных средств».", nil
}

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

func renderManufacturerArticles(input Input, _ SnapshotLine) (string, error) {
	values := make([]string, 0, len(input.BrandArticles)+2)
	if strings.TrimSpace(input.Eurocode) != "" {
		values = append(values, strings.TrimSpace(input.Eurocode))
	}
	if strings.TrimSpace(input.ProductArticleNum) != "" {
		values = append(values, strings.TrimSpace(input.ProductArticleNum))
	}
	articles := append([]BrandArticle(nil), input.BrandArticles...)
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
		if count != nil && *count == 1 {
			result = append(result, "камера (ассистентов)")
		} else {
			result = append(result, "камеры (ассистентов)")
		}
	}
	if input.HasFeature("era_glonass_antenna") {
		result = append(result, "Эра-Глонасс")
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

func sensorShapePhrase(code string) string {
	switch code {
	case "small_circle":
		return "малой круглой формы"
	case "large_circle":
		return "большой круглой формы"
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

func cameraCalibrationPhrase(code string) string {
	switch code {
	case "", "not_required", "unknown":
		return ""
	case "kafas":
		return "системы KAFAS"
	case "afl", "afl_plus":
		return "системы AFL"
	case "tss":
		return "системы Toyota Safety Sense"
	case "lss":
		return "системы Lexus Safety System+"
	case "eyesight":
		return "системы EyeSight"
	default:
		return "системы ADAS"
	}
}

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
		return "в форме выреза под " + countText
	default:
		return ""
	}
}

func numberOfCameras(count int) string {
	if count <= 1 {
		return "одну камеру"
	}
	if count == 2 {
		return "две камеры"
	}
	return strconv.Itoa(count) + " камеры"
}

func optionMountPhrase(code string) string {
	switch code {
	case "rain_mirror":
		return "крепления под датчик дождя и зеркало"
	case "rain_equals_mirror":
		return "единое крепление датчика дождя и зеркала"
	case "mirror":
		return "крепление салонного зеркала"
	case "lens_mirror":
		return "крепления линзы и салонного зеркала"
	case "rain_camera_equals_mirror":
		return "единое крепление датчика дождя, камеры и зеркала"
	case "camera_equals_mirror":
		return "единое крепление камеры и зеркала"
	case "rain_equals_mirror_bracket":
		return "универсальная скоба датчика дождя и зеркала"
	case "rain_humidity_mirror":
		return "крепления датчиков дождя, запотевания и зеркала"
	case "rain_humidity_equals_mirror":
		return "единое крепление датчиков дождя, запотевания и зеркала"
	default:
		return ""
	}
}

func mouldingPhrase(code string) string {
	switch code {
	case "top_bottom":
		return "инкапсуляция (оригинальный молдинг сверху и снизу)"
	case "perimeter":
		return "инкапсуляция (оригинальный П-образный молдинг - литой сверху и с боков)"
	case "bottom":
		return "инкапсуляция (оригинальный нижний молдинг)"
	case "top":
		return "инкапсуляция (оригинальный верхний молдинг)"
	case "perimeter_bottom":
		return "инкапсуляция (оригинальный П-образный и нижний молдинги)"
	case "left_perimeter":
		return "инкапсуляция (оригинальный левый и П-образный молдинги)"
	default:
		return ""
	}
}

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

func parameterFirst(values []string) string {
	if len(values) == 0 {
		return ""
	}
	return strings.TrimSpace(values[0])
}

func formatDecimal(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}

func brandArticleOrder(code string) int {
	switch strings.ToUpper(strings.TrimSpace(code)) {
	case "AGC":
		return 10
	case "FYG":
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

func compactWhitespace(value string) string {
	return strings.Join(strings.Fields(value), " ")
}

func nonEmpty(values []string) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			result = append(result, strings.TrimSpace(value))
		}
	}
	return result
}
