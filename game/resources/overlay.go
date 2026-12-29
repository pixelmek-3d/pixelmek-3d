package resources

import (
	"bytes"
	"fmt"
	"path"

	"github.com/speakeasy-api/openapi/overlay/loader"
	openapiyaml "go.yaml.in/yaml/v3"
)

// ReadResourceFileWithOverlay reads a yaml or json resource data file
// and returns the extended content if it is an overlay, otherwise returns the file content
func ReadResourceFileWithOverlay(filePath string) ([]byte, error) {
	fileContents, err := ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	overlay, err := loader.LoadOverlayFromReader(bytes.NewReader(fileContents))
	if err != nil {
		return nil, fmt.Errorf("[%s] failed to parse overlay: %w", filePath, err)
	}
	if overlay.Version == "" && overlay.Extends == "" {
		return fileContents, nil
	}
	if overlay.Extends == "" {
		return nil, fmt.Errorf("[%s] overlay does not specify an extends path", filePath)
	}

	extendsPath := path.Clean(path.Join(path.Dir(filePath), overlay.Extends))
	extendsContents, err := ReadFile(extendsPath)
	if err != nil {
		return nil, fmt.Errorf("[%s] failed to read extended resource %q: %w", filePath, extendsPath, err)
	}

	spec, err := loader.LoadSpecificationFromReader(bytes.NewReader(extendsContents))
	if err != nil {
		return nil, fmt.Errorf("[%s] failed to parse extended resource %q: %w", filePath, extendsPath, err)
	}
	if err := overlay.ApplyTo(spec); err != nil {
		return nil, fmt.Errorf("[%s] failed to apply overlay: %w", filePath, err)
	}

	result, err := openapiyaml.Marshal(spec)
	if err != nil {
		return nil, fmt.Errorf("[%s] failed to marshal overlay resource: %w", filePath, err)
	}
	return result, nil
}
