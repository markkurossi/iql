package data

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/markkurossi/iql/types"
	"go.yaml.in/yaml/v4"
)

// NewYAML creates a data source from YAML documents using JSONQ selectors.
func NewYAML(input []io.ReadCloser, filter string,
	columns []types.ColumnSelector) (types.Source, error) {

	defer closeInputs(input)

	src := &JSON{columns: columns}
	for _, in := range input {
		loader, err := yaml.NewLoader(in)
		if err != nil {
			return nil, err
		}
		for {
			var doc interface{}
			err := loader.Load(&doc)
			if err == io.EOF {
				break
			}
			if err != nil {
				return nil, err
			}
			if doc == nil {
				continue
			}

			// Normalize numbers and objects to the same types JSONQ sees
			// for JSON input. Process one document at a time.
			data, err := json.Marshal(doc)
			if err != nil {
				return nil, fmt.Errorf("yaml: %w", err)
			}
			if err := src.addDocument(data, filter); err != nil {
				return nil, err
			}
		}
	}
	return src, nil
}
