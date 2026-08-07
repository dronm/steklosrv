// Package eurocode provides normalization and structural parsing of automotive glass Eurocodes.
package eurocode

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
)

const (
	generationCodeLength = 4
	glassTypePosition    = 4
	variantPosition      = 5
	colorPosition        = 5
	colorCodeLength      = 2
	detailsPosition      = 7
	sunStripCodeLength   = 2
	changeCodeLength     = 2

	sideGlassDescriptorLength  = 4
	sideGlassBodyTypePosition  = 0
	sideGlassDoorCountPosition = 1
	sideGlassPositionStart     = 2
	sideGlassPositionLength    = 2

	MaxOptionCount = 8
)

var (
	ErrTooShort             = errors.New("eurocode is too short")
	ErrInvalidCharacter     = errors.New("eurocode contains an invalid character")
	ErrUnsupportedLetter    = errors.New("cyrillic letter has no latin analogue")
	ErrInvalidGeneration    = errors.New("invalid eurocode generation code")
	ErrUnsupportedGlassType = errors.New("unsupported eurocode glass type")
	ErrInvalidColorCode     = errors.New("invalid eurocode color code")
	ErrInvalidOptionCode    = errors.New("invalid eurocode option code")
	ErrInvalidSideGlassCode = errors.New("invalid side glass descriptor")
	ErrTooManyOptions       = errors.New("eurocode contains too many options")
	ErrInvalidSunStripCode  = errors.New("invalid sun strip code")
)

type ProductKind string

const (
	ProductKindWindshield ProductKind = "windshield"
	ProductKindRearGlass  ProductKind = "rear_glass"
	ProductKindSideGlass  ProductKind = "side_glass"
	ProductKindMoulding   ProductKind = "moulding"
	ProductKindOther      ProductKind = "other"
)

// GlassType is the exact product-type code stored in the fifth Eurocode
// character. ProductKind is the broader application-level category.
type GlassType string

const (
	GlassTypeWindshield          GlassType = "A"
	GlassTypeRearGlass           GlassType = "B"
	GlassTypePanoramicWindshield GlassType = "C"
	GlassTypeWindshieldFitting   GlassType = "D"
	GlassTypeRearGlassFitting    GlassType = "E"
	GlassTypeFlatSideGlass       GlassType = "F"
	GlassTypeRoofGlass           GlassType = "G"
	GlassTypeFlatGlassFitting    GlassType = "H"
	GlassTypeLeftSideGlass       GlassType = "L"
	GlassTypeLeftSideFitting     GlassType = "M"
	GlassTypeRightSideGlass      GlassType = "R"
	GlassTypeRightSideFitting    GlassType = "T"
)

type GlassTypeDefinition struct {
	Kind      ProductKind
	IsGlass   bool
	IsFitting bool
}

var defaultGlassTypeDefinitions = map[GlassType]GlassTypeDefinition{
	GlassTypeWindshield: {
		Kind:    ProductKindWindshield,
		IsGlass: true,
	},
	GlassTypeRearGlass: {
		Kind:    ProductKindRearGlass,
		IsGlass: true,
	},
	GlassTypePanoramicWindshield: {
		Kind:    ProductKindWindshield,
		IsGlass: true,
	},
	GlassTypeWindshieldFitting: {
		Kind:      ProductKindMoulding,
		IsFitting: true,
	},
	GlassTypeRearGlassFitting: {
		Kind:      ProductKindMoulding,
		IsFitting: true,
	},
	GlassTypeFlatSideGlass: {
		Kind:    ProductKindSideGlass,
		IsGlass: true,
	},
	GlassTypeRoofGlass: {
		Kind:    ProductKindOther,
		IsGlass: true,
	},
	GlassTypeFlatGlassFitting: {
		Kind:      ProductKindMoulding,
		IsFitting: true,
	},
	GlassTypeLeftSideGlass: {
		Kind:    ProductKindSideGlass,
		IsGlass: true,
	},
	GlassTypeLeftSideFitting: {
		Kind:      ProductKindMoulding,
		IsFitting: true,
	},
	GlassTypeRightSideGlass: {
		Kind:    ProductKindSideGlass,
		IsGlass: true,
	},
	GlassTypeRightSideFitting: {
		Kind:      ProductKindMoulding,
		IsFitting: true,
	},
}

type TokenType string

const (
	TokenTypeColor    TokenType = "color"
	TokenTypeSunStrip TokenType = "sunstrip"
	TokenTypeOption   TokenType = "option"
	TokenTypeChange   TokenType = "change"
)

type Token struct {
	Type  TokenType
	Value string
	Start int
	End   int
}

type Facts struct {
	Raw                   string
	Normalized            string
	Present               bool
	GenerationCode        string
	GlassType             GlassType
	ProductKind           ProductKind
	IsGlass               bool
	IsComplect            bool
	IsFitting             bool
	ColorCode             *string
	SunStripColorCode     *string
	Options               string
	ChangeCode            *string
	SideGlassBodyTypeCode *string
	SideGlassDoorCount    *int
	SideGlassPositionCode *string
	Tokens                []Token
}

func (f Facts) HasOption(option string) bool {
	if len(option) != 1 {
		return false
	}

	return strings.Contains(f.Options, strings.ToUpper(option))
}

type Decoder struct {
	sunStripCodes        map[string]struct{}
	glassTypeDefinitions map[GlassType]GlassTypeDefinition
}

func NewDecoder(sunStripCodes []string) (*Decoder, error) {
	return NewDecoderWithGlassTypes(sunStripCodes, defaultGlassTypeDefinitions)
}

// NewDecoderWithGlassTypes creates a decoder using externally supplied glass
// type definitions. Production parsing loads these definitions from PostgreSQL.
func NewDecoderWithGlassTypes(
	sunStripCodes []string,
	glassTypeDefinitions map[GlassType]GlassTypeDefinition,
) (*Decoder, error) {
	decoder := &Decoder{
		sunStripCodes:        make(map[string]struct{}, len(sunStripCodes)),
		glassTypeDefinitions: make(map[GlassType]GlassTypeDefinition, len(glassTypeDefinitions)),
	}

	for _, rawCode := range sunStripCodes {
		code := strings.ToUpper(strings.TrimSpace(rawCode))
		if len(code) != sunStripCodeLength || !isASCIIAlphaNumeric(code) {
			return nil, fmt.Errorf("%w: %q", ErrInvalidSunStripCode, rawCode)
		}

		decoder.sunStripCodes[code] = struct{}{}
	}

	if len(glassTypeDefinitions) == 0 {
		return nil, errors.New("Eurocode glass type definitions are required")
	}
	for rawType, definition := range glassTypeDefinitions {
		glassType := GlassType(strings.ToUpper(strings.TrimSpace(string(rawType))))
		if len(glassType) != 1 || !isASCIIUpperLetter(glassType[0]) {
			return nil, fmt.Errorf("invalid Eurocode glass type code %q", rawType)
		}
		if definition.Kind == "" {
			return nil, fmt.Errorf("product kind is required for Eurocode glass type %q", glassType)
		}
		if definition.IsGlass == definition.IsFitting {
			return nil, fmt.Errorf(
				"Eurocode glass type %q must be either glass or fitting",
				glassType,
			)
		}

		decoder.glassTypeDefinitions[glassType] = definition
	}

	return decoder, nil
}

func (d *Decoder) Decode(raw string) (Facts, error) {
	facts := Facts{
		Raw:    raw,
		Tokens: make([]Token, 0),
	}

	normalized, err := Normalize(raw)
	if err != nil {
		return facts, err
	}

	facts.Normalized = normalized
	if normalized == "" {
		return facts, nil
	}

	facts.Present = true
	minimumLength := glassTypePosition + 1
	if len(normalized) < minimumLength {
		return facts, fmt.Errorf(
			"%w: expected at least %d characters, got %d",
			ErrTooShort,
			minimumLength,
			len(normalized),
		)
	}

	facts.GenerationCode = normalized[:generationCodeLength]
	if !isValidGenerationCode(facts.GenerationCode) {
		return facts, fmt.Errorf("%w: %q", ErrInvalidGeneration, facts.GenerationCode)
	}

	glassType, definition, err := d.decodeGlassType(normalized)
	if err != nil {
		return facts, err
	}

	facts.GlassType = glassType
	facts.ProductKind = definition.Kind
	facts.IsGlass = definition.IsGlass
	facts.IsFitting = definition.IsFitting

	// Preserve the existing legacy AS fitting classification while retaining
	// A as the exact fifth-character glass type.
	if glassType == GlassTypeWindshield && hasVariant(normalized, 'S') {
		facts.ProductKind = ProductKindMoulding
		facts.IsGlass = false
		facts.IsFitting = true
	}

	switch facts.ProductKind {
	case ProductKindWindshield:
		return d.decodeWindshield(facts, normalized)
	case ProductKindRearGlass:
		return d.decodeRearGlass(facts, normalized)
	case ProductKindSideGlass:
		return d.decodeSideGlass(facts, normalized)
	case ProductKindMoulding:
		return d.decodeMoulding(facts)
	default:
		return d.decodeOther(facts, normalized)
	}
}

func (d *Decoder) decodeWindshield(facts Facts, normalized string) (Facts, error) {
	return d.decodeStandardGlass(facts, normalized)
}

func (d *Decoder) decodeRearGlass(facts Facts, normalized string) (Facts, error) {
	return d.decodeStandardGlass(facts, normalized)
}

func (d *Decoder) decodeSideGlass(facts Facts, normalized string) (Facts, error) {
	if decodeSpecialVariant(&facts, normalized) {
		return facts, nil
	}

	if err := decodeColor(&facts, normalized); err != nil {
		return facts, err
	}

	detailsEnd, changeStart := decodeChangeCode(&facts, normalized, detailsPosition)
	if detailsEnd < detailsPosition {
		return facts, fmt.Errorf(
			"%w: invalid side glass detail range [%d:%d]",
			ErrTooShort,
			detailsPosition,
			detailsEnd,
		)
	}

	details := normalized[detailsPosition:detailsEnd]
	switch {
	case details == "":
	case isSideGlassDescriptor(details):
		bodyTypeCode := details[sideGlassBodyTypePosition : sideGlassBodyTypePosition+1]
		doorCount := int(details[sideGlassDoorCountPosition] - '0')
		positionCode := details[sideGlassPositionStart : sideGlassPositionStart+sideGlassPositionLength]

		facts.SideGlassBodyTypeCode = stringPointer(bodyTypeCode)
		facts.SideGlassDoorCount = intPointer(doorCount)
		facts.SideGlassPositionCode = stringPointer(positionCode)
	case isASCIIUpperLetters(details):
		if err := decodeOptions(&facts, normalized, detailsPosition, detailsEnd); err != nil {
			return facts, err
		}
	default:
		return facts, fmt.Errorf("%w: %q", ErrInvalidSideGlassCode, details)
	}

	appendChangeToken(&facts, normalized, changeStart)

	return facts, nil
}

func (d *Decoder) decodeMoulding(facts Facts) (Facts, error) {
	facts.IsFitting = true
	return facts, nil
}

func (d *Decoder) decodeOther(facts Facts, normalized string) (Facts, error) {
	return d.decodeStandardGlass(facts, normalized)
}

func (d *Decoder) decodeStandardGlass(facts Facts, normalized string) (Facts, error) {
	if decodeSpecialVariant(&facts, normalized) {
		return facts, nil
	}

	if err := decodeColor(&facts, normalized); err != nil {
		return facts, err
	}

	optionsStart := detailsPosition
	optionsEnd, changeStart := decodeChangeCode(&facts, normalized, optionsStart)

	if optionsEnd-optionsStart >= sunStripCodeLength {
		candidate := normalized[optionsStart : optionsStart+sunStripCodeLength]
		if d.isSunStripCode(candidate) {
			facts.SunStripColorCode = stringPointer(candidate)
			facts.Tokens = append(facts.Tokens, Token{
				Type:  TokenTypeSunStrip,
				Value: candidate,
				Start: optionsStart,
				End:   optionsStart + sunStripCodeLength,
			})
			optionsStart += sunStripCodeLength
		}
	}

	if optionsEnd < optionsStart {
		return facts, fmt.Errorf(
			"%w: invalid option range [%d:%d]",
			ErrTooShort,
			optionsStart,
			optionsEnd,
		)
	}

	if err := decodeOptions(&facts, normalized, optionsStart, optionsEnd); err != nil {
		return facts, err
	}

	appendChangeToken(&facts, normalized, changeStart)

	return facts, nil
}

func decodeSpecialVariant(facts *Facts, normalized string) bool {
	if len(normalized) <= variantPosition {
		return false
	}

	switch normalized[variantPosition] {
	case 'K':
		facts.IsComplect = true
		return true
	case 'S':
		facts.IsFitting = true
		return true
	default:
		return false
	}
}

func decodeColor(facts *Facts, normalized string) error {
	if len(normalized) < colorPosition+colorCodeLength {
		return fmt.Errorf(
			"%w: color code requires at least %d characters, got %d",
			ErrTooShort,
			colorPosition+colorCodeLength,
			len(normalized),
		)
	}

	colorCode := normalized[colorPosition : colorPosition+colorCodeLength]
	if !isASCIIUpperLetters(colorCode) {
		return fmt.Errorf("%w: %q", ErrInvalidColorCode, colorCode)
	}

	facts.ColorCode = stringPointer(colorCode)
	facts.Tokens = append(facts.Tokens, Token{
		Type:  TokenTypeColor,
		Value: colorCode,
		Start: colorPosition,
		End:   colorPosition + colorCodeLength,
	})

	return nil
}

func decodeChangeCode(facts *Facts, normalized string, minimumStart int) (int, int) {
	if !hasChangeCode(normalized, minimumStart) {
		return len(normalized), -1
	}

	changeStart := len(normalized) - changeCodeLength
	facts.ChangeCode = stringPointer(normalized[changeStart:])

	return changeStart, changeStart
}

func decodeOptions(facts *Facts, normalized string, start int, end int) error {
	facts.Options = normalized[start:end]
	if !isASCIIUpperLetters(facts.Options) {
		return fmt.Errorf("%w: %q", ErrInvalidOptionCode, facts.Options)
	}

	if len(facts.Options) > MaxOptionCount {
		return fmt.Errorf(
			"%w: maximum is %d, got %d",
			ErrTooManyOptions,
			MaxOptionCount,
			len(facts.Options),
		)
	}

	for position := start; position < end; position++ {
		facts.Tokens = append(facts.Tokens, Token{
			Type:  TokenTypeOption,
			Value: normalized[position : position+1],
			Start: position,
			End:   position + 1,
		})
	}

	return nil
}

func appendChangeToken(facts *Facts, normalized string, changeStart int) {
	if changeStart < 0 {
		return
	}

	facts.Tokens = append(facts.Tokens, Token{
		Type:  TokenTypeChange,
		Value: normalized[changeStart:],
		Start: changeStart,
		End:   len(normalized),
	})
}

func Normalize(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}

	var result strings.Builder
	result.Grow(len(trimmed))

	position := 0
	for _, char := range trimmed {
		if replacement, ok := cyrillicToLatin[char]; ok {
			result.WriteRune(replacement)
			position++
			continue
		}

		if isCyrillicLetter(char) {
			return "", fmt.Errorf(
				"%w: %q at character %d",
				ErrUnsupportedLetter,
				char,
				position+1,
			)
		}

		result.WriteRune(unicode.ToUpper(char))
		position++
	}

	normalized := result.String()
	for position := 0; position < len(normalized); position++ {
		char := normalized[position]
		if isASCIIUpperLetter(char) || isASCIIDigit(char) {
			continue
		}

		return "", fmt.Errorf(
			"%w: %q at byte position %d",
			ErrInvalidCharacter,
			char,
			position+1,
		)
	}

	return normalized, nil
}

func (d *Decoder) decodeGlassType(normalized string) (GlassType, GlassTypeDefinition, error) {
	glassType := GlassType(normalized[glassTypePosition : glassTypePosition+1])
	definition, exists := d.glassTypeDefinitions[glassType]
	if !exists {
		return "", GlassTypeDefinition{}, fmt.Errorf(
			"%w: %q",
			ErrUnsupportedGlassType,
			glassType,
		)
	}

	return glassType, definition, nil
}

func hasVariant(normalized string, variant byte) bool {
	return len(normalized) > variantPosition && normalized[variantPosition] == variant
}

func hasChangeCode(normalized string, minimumStart int) bool {
	if len(normalized)-minimumStart < changeCodeLength {
		return false
	}

	return isASCIIDigit(normalized[len(normalized)-changeCodeLength])
}

func isSideGlassDescriptor(value string) bool {
	return len(value) == sideGlassDescriptorLength &&
		isASCIIUpperLetter(value[sideGlassBodyTypePosition]) &&
		isASCIIDigit(value[sideGlassDoorCountPosition]) &&
		isASCIIUpperLetters(value[sideGlassPositionStart:])
}

func (d *Decoder) isSunStripCode(code string) bool {
	_, exists := d.sunStripCodes[code]
	return exists
}

func isValidGenerationCode(value string) bool {
	if len(value) != generationCodeLength || !isASCIIAlphaNumeric(value) {
		return false
	}

	for position := 0; position < len(value); position++ {
		if isASCIIDigit(value[position]) {
			return true
		}
	}

	return false
}

func isASCIIUpperLetters(value string) bool {
	for position := 0; position < len(value); position++ {
		if !isASCIIUpperLetter(value[position]) {
			return false
		}
	}

	return true
}

func isASCIIAlphaNumeric(value string) bool {
	for position := 0; position < len(value); position++ {
		char := value[position]
		if !isASCIIUpperLetter(char) && !isASCIIDigit(char) {
			return false
		}
	}

	return true
}

func isASCIIUpperLetter(char byte) bool {
	return char >= 'A' && char <= 'Z'
}

func isASCIIDigit(char byte) bool {
	return char >= '0' && char <= '9'
}

func isCyrillicLetter(char rune) bool {
	return (char >= 'А' && char <= 'Я') ||
		(char >= 'а' && char <= 'я') ||
		char == 'Ё' ||
		char == 'ё'
}

func stringPointer(value string) *string {
	return &value
}

func intPointer(value int) *int {
	return &value
}

var cyrillicToLatin = map[rune]rune{
	'А': 'A',
	'В': 'B',
	'С': 'C',
	'Е': 'E',
	'Н': 'H',
	'К': 'K',
	'М': 'M',
	'О': 'O',
	'Р': 'P',
	'Т': 'T',
	'У': 'Y',
	'Х': 'X',
	'а': 'A',
	'в': 'B',
	'с': 'C',
	'е': 'E',
	'н': 'H',
	'к': 'K',
	'м': 'M',
	'о': 'O',
	'р': 'P',
	'т': 'T',
	'у': 'Y',
	'х': 'X',
}
