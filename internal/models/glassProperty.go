package models

import (
	"database/sql/driver"
	"errors"
	"fmt"
	"strings"
)

type GlassProperty string

const (
	GlassPropertyAthermal     GlassProperty = "athermal"      // атермальное
	GlassPropertySolarControl GlassProperty = "solar_control" // детермальное
	GlassPropertyAcoustic     GlassProperty = "acoustic"      // акустическое
	GlassPropertyHUD          GlassProperty = "hud"           // проекция
	GlassPropertyHydrophobic  GlassProperty = "hydrophobic"   // гидрофобное
)

func GlassPropertyValues() []string {
	return []string{
		string(GlassPropertyAthermal),
		string(GlassPropertySolarControl),
		string(GlassPropertyAcoustic),
		string(GlassPropertyHUD),
		string(GlassPropertyHydrophobic),
	}
}

func (v GlassProperty) IsValid() bool {
	switch v {
	case GlassPropertyAthermal,
		GlassPropertySolarControl,
		GlassPropertyAcoustic,
		GlassPropertyHUD,
		GlassPropertyHydrophobic:
		return true
	default:
		return false
	}
}

func (v GlassProperty) String() string {
	return string(v)
}

// GlassPropertyList is a PostgreSQL glass_property[] value.
//
// Scan and Value allow the ds abstraction to read and write the custom
// PostgreSQL enum array without exposing pgx-specific types to application code.
type GlassPropertyList []GlassProperty

func (v *GlassPropertyList) Scan(src any) error {
	if v == nil {
		return errors.New("scan glass property list: destination is nil")
	}

	var value string

	switch srcValue := src.(type) {
	case nil:
		*v = nil
		return nil
	case string:
		value = srcValue
	case []byte:
		value = string(srcValue)
	default:
		return fmt.Errorf("scan glass property list: unsupported source type %T", src)
	}

	properties, err := parseGlassPropertyArray(value)
	if err != nil {
		return fmt.Errorf("scan glass property list: %w", err)
	}

	*v = properties
	return nil
}

func (v GlassPropertyList) Value() (driver.Value, error) {
	if len(v) == 0 {
		return "{}", nil
	}

	values := make([]string, len(v))
	for i, property := range v {
		if !property.IsValid() {
			return nil, fmt.Errorf("encode glass property list: invalid value %q", property)
		}

		values[i] = property.String()
	}

	return "{" + strings.Join(values, ",") + "}", nil
}

func parseGlassPropertyArray(value string) (GlassPropertyList, error) {
	value = strings.TrimSpace(value)
	if value == "{}" {
		return GlassPropertyList{}, nil
	}

	if len(value) < 2 || value[0] != '{' || value[len(value)-1] != '}' {
		return nil, fmt.Errorf("invalid PostgreSQL array %q", value)
	}

	rawValues := strings.Split(value[1:len(value)-1], ",")
	properties := make(GlassPropertyList, 0, len(rawValues))

	for _, rawValue := range rawValues {
		rawValue = strings.TrimSpace(rawValue)
		if rawValue == "" {
			return nil, fmt.Errorf("array contains an empty value")
		}

		property := GlassProperty(rawValue)
		if !property.IsValid() {
			return nil, fmt.Errorf("invalid glass property %q", rawValue)
		}

		properties = append(properties, property)
	}

	return properties, nil
}
