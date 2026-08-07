package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type Config struct {
	SchemaDir              string
	TemplateDir            string
	ServerRoot             string
	FrontendRoot           string
	MigrationsDir          string
	GoModule               string
	Check                  bool
	GoJSONTagName          string
	GoFilterTagName        string
	BackendEnabled         bool
	FrontendEnabled        bool
	APITestEnabled         bool
	RegistriesEnabled      bool
	MigrationsEnabled      bool
	MigrationsOverwrite    bool
	AllowManualCollisions  bool
	MigrationCreateMode    string
	MigrationCreateBin     string
	MigrationCreateExt     string
	MigrationCreateSeq     bool
	MigrationSequenceWidth int
}

func LoadConfig() (Config, error) {
	values := make(map[string]string)

	for _, filename := range []string{".env", ".env.codegen"} {
		if err := readEnvFile(filename, values); err != nil {
			return Config{}, err
		}
	}

	for _, item := range os.Environ() {
		key, value, ok := strings.Cut(item, "=")
		if !ok {
			continue
		}
		values[key] = value
	}

	if err := validateBooleanValues(values, []string{
		"CODEGEN_CHECK",
		"CODEGEN_BACKEND_ENABLED",
		"CODEGEN_FRONTEND_ENABLED",
		"CODEGEN_APITEST_ENABLED",
		"CODEGEN_REGISTRIES_ENABLED",
		"CODEGEN_MIGRATIONS_ENABLED",
		"CODEGEN_MIGRATIONS_OVERWRITE",
		"CODEGEN_ALLOW_MANUAL_COLLISIONS",
		"CODEGEN_MIGRATION_CREATE_SEQ",
	}); err != nil {
		return Config{}, err
	}

	migrationSequenceWidth, err := intValueOrDefault(values, "CODEGEN_MIGRATION_SEQUENCE_WIDTH", 6)
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		SchemaDir:              valueOrDefault(values, "CODEGEN_SCHEMA_DIR", "./schema"),
		TemplateDir:            valueOrDefault(values, "CODEGEN_TEMPLATE_DIR", "./templates"),
		ServerRoot:             valueOrDefault(values, "CODEGEN_SERVER_ROOT", "."),
		FrontendRoot:           valueOrDefault(values, "CODEGEN_FRONTEND_ROOT", "../front"),
		MigrationsDir:          valueOrDefault(values, "CODEGEN_MIGRATIONS_DIR", "./migrations"),
		GoModule:               valueOrDefault(values, "CODEGEN_GO_MODULE", ""),
		Check:                  boolValueOrDefault(values, "CODEGEN_CHECK", false),
		GoJSONTagName:          valueOrDefault(values, "CODEGEN_GO_JSON_TAG", "json"),
		GoFilterTagName:        valueOrDefault(values, "CODEGEN_GO_FILTER_TAG", "f"),
		BackendEnabled:         boolValueOrDefault(values, "CODEGEN_BACKEND_ENABLED", true),
		FrontendEnabled:        boolValueOrDefault(values, "CODEGEN_FRONTEND_ENABLED", false),
		APITestEnabled:         boolValueOrDefault(values, "CODEGEN_APITEST_ENABLED", true),
		RegistriesEnabled:      boolValueOrDefault(values, "CODEGEN_REGISTRIES_ENABLED", true),
		MigrationsEnabled:      boolValueOrDefault(values, "CODEGEN_MIGRATIONS_ENABLED", true),
		MigrationsOverwrite:    boolValueOrDefault(values, "CODEGEN_MIGRATIONS_OVERWRITE", false),
		AllowManualCollisions:  boolValueOrDefault(values, "CODEGEN_ALLOW_MANUAL_COLLISIONS", false),
		MigrationCreateMode:    strings.ToLower(valueOrDefault(values, "CODEGEN_MIGRATION_CREATE_MODE", "internal")),
		MigrationCreateBin:     valueOrDefault(values, "CODEGEN_MIGRATION_CREATE_BIN", "migrate"),
		MigrationCreateExt:     strings.TrimPrefix(valueOrDefault(values, "CODEGEN_MIGRATION_CREATE_EXT", "sql"), "."),
		MigrationCreateSeq:     boolValueOrDefault(values, "CODEGEN_MIGRATION_CREATE_SEQ", true),
		MigrationSequenceWidth: migrationSequenceWidth,
	}

	cfg.SchemaDir = cleanPath(cfg.SchemaDir)
	cfg.TemplateDir = cleanPath(cfg.TemplateDir)
	cfg.ServerRoot = cleanPath(cfg.ServerRoot)
	cfg.FrontendRoot = cleanPath(cfg.FrontendRoot)
	cfg.MigrationsDir = cleanPath(cfg.MigrationsDir)

	if cfg.GoModule == "" && (cfg.BackendEnabled || cfg.APITestEnabled) {
		modulePath, err := modulePathFromGoMod(filepath.Join(cfg.ServerRoot, "go.mod"))
		if err != nil {
			return Config{}, err
		}
		cfg.GoModule = modulePath
	}

	if cfg.GoModule == "" && (cfg.BackendEnabled || cfg.APITestEnabled) {
		return Config{}, fmt.Errorf("CODEGEN_GO_MODULE is required when backend or API test generation is enabled")
	}
	if cfg.GoJSONTagName == "" {
		return Config{}, fmt.Errorf("CODEGEN_GO_JSON_TAG must not be empty")
	}
	if cfg.GoFilterTagName == "" {
		return Config{}, fmt.Errorf("CODEGEN_GO_FILTER_TAG must not be empty")
	}
	if cfg.MigrationSequenceWidth < 1 || cfg.MigrationSequenceWidth > 12 {
		return Config{}, fmt.Errorf("CODEGEN_MIGRATION_SEQUENCE_WIDTH must be between 1 and 12")
	}
	if cfg.MigrationsEnabled {
		switch cfg.MigrationCreateMode {
		case "internal":
		case "external":
			if cfg.MigrationCreateBin == "" {
				return Config{}, fmt.Errorf("CODEGEN_MIGRATION_CREATE_BIN must not be empty in external mode")
			}
		default:
			return Config{}, fmt.Errorf("CODEGEN_MIGRATION_CREATE_MODE must be internal or external")
		}
		if cfg.MigrationCreateExt == "" {
			return Config{}, fmt.Errorf("CODEGEN_MIGRATION_CREATE_EXT must not be empty when migrations are enabled")
		}
	}

	return cfg, nil
}

func modulePathFromGoMod(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("CODEGEN_GO_MODULE is empty and %s cannot be opened: %w", path, err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) != 2 || fields[0] != "module" {
			continue
		}
		return strings.Trim(fields[1], `"`), nil
	}
	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("read module path from %s: %w", path, err)
	}

	return "", fmt.Errorf("CODEGEN_GO_MODULE is empty and %s has no module directive", path)
}

func readEnvFile(filename string, values map[string]string) error {
	file, err := os.Open(filename)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("open env file %s: %w", filename, err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return fmt.Errorf("%s:%d: expected KEY=value", filename, lineNo)
		}

		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		value = strings.Trim(value, "\"")
		value = strings.Trim(value, "'")

		if key == "" {
			return fmt.Errorf("%s:%d: empty key", filename, lineNo)
		}

		values[key] = value
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("scan env file %s: %w", filename, err)
	}

	return nil
}

func valueOrDefault(values map[string]string, key string, defaultValue string) string {
	value := strings.TrimSpace(values[key])
	if value == "" {
		return defaultValue
	}

	return value
}

func boolValueOrDefault(values map[string]string, key string, defaultValue bool) bool {
	value := strings.TrimSpace(values[key])
	if value == "" {
		return defaultValue
	}

	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return defaultValue
	}

	return parsed
}

func validateBooleanValues(values map[string]string, keys []string) error {
	for _, key := range keys {
		value := strings.TrimSpace(values[key])
		if value == "" {
			continue
		}
		if _, err := strconv.ParseBool(value); err != nil {
			return fmt.Errorf("%s must be a boolean: %w", key, err)
		}
	}

	return nil
}

func intValueOrDefault(values map[string]string, key string, defaultValue int) (int, error) {
	value := strings.TrimSpace(values[key])
	if value == "" {
		return defaultValue, nil
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer: %w", key, err)
	}

	return parsed, nil
}

func cleanPath(path string) string {
	return filepath.Clean(path)
}
