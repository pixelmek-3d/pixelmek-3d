package validate

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

func init() {
	//MapCmd.Flags().BoolVar(&listMaps, "list", false, "lists all map files")
}

var ValidateCmd = &cobra.Command{
	Use:   "validate",
	Short: "Validate files against their schemas",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		mapDir := filepath.Join("game", "resources", "maps")
		if len(args) == 1 {
			mapDir = args[0]
		}
		return validateMapFiles(mapDir)
	},
}

func Execute() error {
	return ValidateCmd.Execute()
}

func validateMapFiles(mapDir string) error {
	// TODO: load schema and yaml files from in-memory FS
	//resources.InitResources()

	schemaPath := filepath.Join("game", "resources", "schemas", "map-schema.json")
	resolvedSchema, err := loadMapSchema(schemaPath)
	if err != nil {
		return err
	}

	mapFiles, err := filepath.Glob(filepath.Join(mapDir, "*.yaml"))
	if err != nil {
		return fmt.Errorf("find map files in %q: %w", mapDir, err)
	}
	if len(mapFiles) == 0 {
		return fmt.Errorf("no YAML map files found in %q", mapDir)
	}

	for _, mapFile := range mapFiles {
		if err := validateMapFile(resolvedSchema, mapFile); err != nil {
			return err
		}
	}

	fmt.Printf("Validated (%d) map YAML files:\n- %s\n", len(mapFiles), strings.Join(mapFiles, "\n- "))
	return nil
}

func loadMapSchema(schemaPath string) (*jsonschema.Resolved, error) {
	schemaData, err := os.ReadFile(schemaPath)
	if err != nil {
		return nil, fmt.Errorf("read map schema %q: %w", schemaPath, err)
	}

	var schema jsonschema.Schema
	if err := json.Unmarshal(schemaData, &schema); err != nil {
		return nil, fmt.Errorf("parse map schema %q: %w", schemaPath, err)
	}

	resolvedSchema, err := schema.Resolve(nil)
	if err != nil {
		return nil, fmt.Errorf("resolve map schema %q: %w", schemaPath, err)
	}
	return resolvedSchema, nil
}

func validateMapFile(schema *jsonschema.Resolved, mapFile string) error {
	data, err := os.ReadFile(mapFile)
	if err != nil {
		return fmt.Errorf("read map file %q: %w", mapFile, err)
	}

	var value any
	if err := yaml.Unmarshal(data, &value); err != nil {
		return fmt.Errorf("parse map file %q: %w", mapFile, err)
	}

	value = normalizeYAMLValue(value)

	if err := schema.Validate(value); err != nil {
		return fmt.Errorf("validate map file %q: %w", mapFile, err)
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
