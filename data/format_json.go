//
// Copyright (c) 2020-2025 Markku Rossi
//
// All rights reserved.
//

package data

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/markkurossi/iql/types"
	"github.com/markkurossi/jsonq"
)

// JSONFilter filters the input with the CSS selector string and
// returns the matching elements.
func JSONFilter(input io.ReadCloser, filter string) ([]interface{}, error) {
	defer input.Close()

	data, err := io.ReadAll(input)
	if err != nil {
		return nil, err
	}
	var v interface{}
	err = json.Unmarshal(data, &v)
	if err != nil {
		return nil, err
	}
	return jsonq.Ctx(v).Select(filter).Get()
}

// JSON implements a data source from JavaScript Object Notation (JSON).
type JSON struct {
	columns []types.ColumnSelector
	rows    []types.Row
}

// NewJSON creates a new JSON data source from the input.
func NewJSON(input []io.ReadCloser, filter string,
	columns []types.ColumnSelector) (types.Source, error) {

	defer closeInputs(input)

	src := &JSON{columns: columns}
	for _, in := range input {
		data, err := io.ReadAll(in)
		if err != nil {
			return nil, err
		}
		if err := src.addDocument(data, filter); err != nil {
			return nil, err
		}
	}
	return src, nil
}

// addDocument appends the selected rows of one JSON or converted YAML document.
func (src *JSON) addDocument(data []byte, filter string) error {
	var v interface{}
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	// With no FILTER, use the root object or array directly. JSONQ
	// treats an empty expression as EOF, which ends the IQL program.
	var err error
	if filter != "" {
		v, err = jsonq.Get(v, filter)
		if err != nil {
			return fmt.Errorf("filter %q: %w", filter, err)
		}
	}
	filtered, ok := v.([]interface{})
	if !ok {
		filtered = []interface{}{v}
	}
	if len(filtered) == 0 {
		return nil
	}

	if len(src.columns) == 0 {
		// SELECT * uses the first non-empty selection.
		obj, ok := filtered[0].(map[string]interface{})
		if !ok {
			return errors.New("json: 'SELECT *' not supported")
		}
		if len(obj) == 0 {
			return errors.New("cannot infer columns from an empty object")
		}
		for col := range obj {
			src.columns = append(src.columns, types.ColumnSelector{
				Name: types.Reference{
					Column: col,
				},
			})
		}
		sort.Slice(src.columns, func(i, j int) bool {
			return src.columns[i].Name.Column < src.columns[j].Name.Column
		})
	}

	src.rows, err = processJSON(filtered, src.rows, filter, src.columns)
	return err
}

func processJSON(filtered []interface{}, rows []types.Row, filter string,
	columns []types.ColumnSelector) ([]types.Row, error) {

	for _, f := range filtered {
		var row types.Row
		for i, col := range columns {
			sel, err := jsonq.Get(f, col.Name.Column)
			if err != nil {
				return nil, err
			}
			row = append(row,
				types.StringColumn(strings.TrimSpace(fmt.Sprintf("%v", sel))))
			columns[i].ResolveString(row[i].String())
		}
		rows = append(rows, row)
	}

	return rows, nil
}

// Columns implements the Source.Columns().
func (src *JSON) Columns() []types.ColumnSelector {
	return src.columns
}

// Get implements the Source.Get().
func (src *JSON) Get() ([]types.Row, error) {
	return src.rows, nil
}
