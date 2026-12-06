package validate

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/pixelmek-3d/pixelmek-3d/game/resources"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

const (
	mapsDir    = "maps"
	schemasDir = "schemas"
)

func init() {
	ValidateCmd.Flags().StringVar(&validatePath, "path", "", "file path to validate")
	ValidateCmd.Flags().BoolVar(&validateMaps, "maps", false, "validate maps")
}

var (
	validateMaps bool
	validatePath string
	ValidateCmd  = &cobra.Command{
		Use:   "validate",
		Short: "Validate files against their schemas",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				// validate all in-memory files by default
				validateMaps = true
			}
			return validateFiles()
		},
	}
)

func Execute() error {
	return ValidateCmd.Execute()
}

func validateFiles() error {
	// initialize in-memory FS containing schema and resource files
	resources.InitResources()

	var combinedErrs error
	if validateMaps {
		err := validateMapFiles()
		if err != nil {
			combinedErrs = errors.Join(err)
		}
	}

	if combinedErrs != nil {
		return combinedErrs
	}
	return nil
}

func validateMapFiles() error {
	schemaPath := path.Join(schemasDir, "map-schema.json")
	schema, err := loadSchema(schemaPath)
	if err != nil {
		return err
	}
	var mapFiles []string
	if validatePath == "" {
		// load map files from in-memory FS
		mapEntries, err := resources.ReadDir(mapsDir, true)
		if err != nil {
			return err
		}
		mapFiles = make([]string, 0, 64)
		for _, f := range mapEntries {
			if f.IsDir() {
				continue
			}
			mapFiles = append(mapFiles, path.Join(mapsDir, f.Name()))
		}
	} else {
		// load map files from OS file system
		mapFiles, err = filepath.Glob(filepath.Join(validatePath, "*.yaml"))
		if err != nil {
			return err
		}
	}

	var combinedErrs error
	for _, mapFile := range mapFiles {
		if err := validateFile(schema, mapFile); err != nil {
			combinedErrs = errors.Join(combinedErrs, err)
		}
	}

	if combinedErrs == nil {
		fmt.Printf("Validated (%d) map files:\n- %s\n", len(mapFiles), strings.Join(mapFiles, "\n- "))
	}
	return combinedErrs
}

func loadSchema(schemaPath string) (*jsonschema.Resolved, error) {
	// load schema file from in-memory FS
	schemaData, err := resources.ReadFile(schemaPath)
	if err != nil {
		return nil, fmt.Errorf("read schema %q: %w", schemaPath, err)
	}

	var schema jsonschema.Schema
	if err := json.Unmarshal(schemaData, &schema); err != nil {
		return nil, fmt.Errorf("parse schema %q: %w", schemaPath, err)
	}

	resolvedSchema, err := schema.Resolve(nil)
	if err != nil {
		return nil, fmt.Errorf("resolve schema %q: %w", schemaPath, err)
	}
	return resolvedSchema, nil
}

func validateFile(schema *jsonschema.Resolved, file string) error {
	var data []byte
	var err error
	if validatePath == "" {
		// load file from in-memory FS
		data, err = resources.ReadFile(file)
	} else {
		// load file from OS file system
		data, err = os.ReadFile(file)
		if err != nil {
			return fmt.Errorf("read file %q: %w", file, err)
		}
	}

	var value any
	if err := yaml.Unmarshal(data, &value); err != nil {
		return fmt.Errorf("parse file %q: %w", file, err)
	}

	value = normalizeYAMLValue(value)

	if err := schema.Validate(value); err != nil {
		return fmt.Errorf("validate file %q: %w", file, err)
	}

	return nil
}

func normalizeYAMLValue(value any) any {
	switch value := value.(type) {
	case map[string]any:
		normalized := make(map[string]any, len(value))
		for key, child := range value {
			normalized[key] = normalizeYAMLValue(child)
		}
		return normalized
	case map[any]any:
		normalized := make(map[string]any, len(value))
		for key, child := range value {
			keyString, ok := key.(string)
			if !ok {
				keyString = fmt.Sprint(key)
			}
			normalized[keyString] = normalizeYAMLValue(child)
		}
		return normalized
	case []any:
		normalized := make([]any, len(value))
		for i, child := range value {
			normalized[i] = normalizeYAMLValue(child)
		}
		return normalized
	default:
		return value
	}
}
