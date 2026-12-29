package validate

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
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
	mapsDir     = "maps"
	missionsDir = "missions"
	unitsDir    = "units"
	weaponsDir  = "weapons"
	schemasDir  = "schemas"
)

func init() {
	ValidateCmd.Flags().StringVar(&validatePath, "path", "", "file path to validate")
	ValidateCmd.Flags().BoolVar(&validateMaps, "maps", false, "validate maps")
	ValidateCmd.Flags().BoolVar(&validateMissions, "missions", false, "validate missions")
	ValidateCmd.Flags().BoolVar(&validateUnits, "units", false, "validate units")
	ValidateCmd.Flags().BoolVar(&validateWeapons, "weapons", false, "validate weapons")
}

var (
	validateMaps     bool
	validateMissions bool
	validateUnits    bool
	validateWeapons  bool
	validatePath     string
	ValidateCmd      = &cobra.Command{
		Use:   "validate",
		Short: "Validate files against their schemas",
		Args:  cobra.ExactArgs(0),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !validateMaps && !validateMissions && !validateUnits && !validateWeapons {
				// validate all in-memory files by default
				validateMaps = true
				validateMissions = true
				validateUnits = true
				validateWeapons = true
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
		err := validateResourceFiles(mapsDir, "map-schema.json", "map", false)
		if err != nil {
			combinedErrs = errors.Join(combinedErrs, err)
		}
	}
	if validateMissions {
		err := validateResourceFiles(missionsDir, "mission-schema.json", "mission", false)
		if err != nil {
			combinedErrs = errors.Join(combinedErrs, err)
		}
	}
	if validateUnits {
		err := validateResourceFiles(unitsDir, "unit-schema.json", "unit", true)
		if err != nil {
			combinedErrs = errors.Join(combinedErrs, err)
		}
	}
	if validateWeapons {
		err := validateResourceFiles(weaponsDir, "weapon-schema.json", "weapon", true)
		if err != nil {
			combinedErrs = errors.Join(combinedErrs, err)
		}
	}

	if combinedErrs != nil {
		return combinedErrs
	}
	return nil
}

func validateResourceFiles(dir, schemaFilename, resourceType string, recursive bool) error {
	schemaPath := path.Join(schemasDir, schemaFilename)
	schema, err := loadSchema(schemaPath)
	if err != nil {
		return err
	}
	var files []string
	if validatePath == "" {
		// load files from in-memory FS
		entries, err := resources.ReadDir(dir, recursive)
		if err != nil {
			return err
		}
		files = make([]string, 0, 64)
		for _, f := range entries {
			if f.IsDir() {
				continue
			}
			files = append(files, path.Join(dir, f.Name()))
		}
	} else if recursive {
		err = filepath.WalkDir(validatePath, func(file string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if !entry.IsDir() && filepath.Ext(file) == ".yaml" {
				files = append(files, file)
			}
			return nil
		})
		if err != nil {
			return err
		}
	} else {
		// load files from OS file system
		files, err = filepath.Glob(filepath.Join(validatePath, "*.yaml"))
		if err != nil {
			return err
		}
	}

	var combinedErrs error
	for _, file := range files {
		if err := validateFile(schema, file); err != nil {
			combinedErrs = errors.Join(combinedErrs, err)
		}
	}

	if combinedErrs == nil {
		fmt.Printf("Validated (%d) %s files:\n- %s\n", len(files), resourceType, strings.Join(files, "\n- "))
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
		data, err = resources.ReadResourceFileWithOverlay(file)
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
