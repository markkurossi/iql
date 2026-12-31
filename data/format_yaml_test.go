package data

import (
	"encoding/base64"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/markkurossi/iql/types"
)

func TestDocumentRoots(t *testing.T) {
	for _, doc := range []struct {
		format string
		input  string
	}{
		{"yaml", "name: red\n---\n- name: green\n- name: blue\n"},
		{"json", `[{"name":"red"},{"name":"green"},{"name":"blue"}]`},
	} {
		t.Run(doc.format, func(t *testing.T) {
			uri := "data:application/" + doc.format + ";base64," +
				base64.StdEncoding.EncodeToString([]byte(doc.input))
			src, err := New([]string{uri}, "", nil)
			if err != nil {
				t.Fatal(err)
			}
			rows, err := src.Get()
			if err != nil {
				t.Fatal(err)
			}
			want := []string{"red", "green", "blue"}
			if len(rows) != len(want) {
				t.Fatalf("got %d rows, want %d", len(rows), len(want))
			}
			for i, row := range rows {
				if len(row) != 1 || row[0].String() != want[i] {
					t.Errorf("row %d: got %v, want %s", i, row, want[i])
				}
			}
		})
	}
}

func TestYAMLFiles(t *testing.T) {
	dir := t.TempDir()
	first := filepath.Join(dir, "one.yaml")
	second := filepath.Join(dir, "two.YML")
	if err := os.WriteFile(first, []byte(`---
---
items: []
---
items:
  - name: red
    count: 3
---
items: [{name: green, count: 2}]
`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(second, []byte("items: [{name: blue, count: 1}]"), 0600); err != nil {
		t.Fatal(err)
	}

	src, err := New([]string{first, second}, "items", nil)
	if err != nil {
		t.Fatal(err)
	}
	cols := src.Columns()
	if len(cols) != 2 || cols[0].Name.Column != "count" || cols[1].Name.Column != "name" {
		t.Fatalf("unexpected columns: %v", cols)
	}
	rows, err := src.Get()
	if err != nil {
		t.Fatal(err)
	}
	want := [][2]string{{"3", "red"}, {"2", "green"}, {"1", "blue"}}
	if len(rows) != len(want) {
		t.Fatalf("got %d rows, want %d", len(rows), len(want))
	}
	for i, row := range rows {
		if len(row) != 2 || row[0].String() != want[i][0] || row[1].String() != want[i][1] {
			t.Errorf("row %d: got %v, want %v", i, row, want[i])
		}
	}
}

func TestYAMLSelectors(t *testing.T) {
	doc := `items:
  - details: {name: red}
    count: 1
    available: false
  - details: {name: blue}
    count: 3
    available: true
`
	uri := "data:application/yaml;base64," + base64.StdEncoding.EncodeToString([]byte(doc))
	src, err := New([]string{uri}, "items[count>=2]", []types.ColumnSelector{
		{Name: types.Reference{Column: "details.name"}},
		{Name: types.Reference{Column: "available"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	rows, err := src.Get()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || len(rows[0]) != 2 ||
		rows[0][0].String() != "blue" || rows[0][1].String() != "true" {
		t.Errorf("unexpected rows: %v", rows)
	}
}

func TestYAMLErrors(t *testing.T) {
	for _, doc := range []string{
		"name: red\n---\nname: [",
		"name: red\nname: blue\n",
		"value: .inf",
		"{}\n---\nname: red",
	} {
		uri := "data:application/yaml;base64," + base64.StdEncoding.EncodeToString([]byte(doc))
		if _, err := New([]string{uri}, "", nil); err == nil || err == io.EOF {
			t.Errorf("expected an error for %q, got %v", doc, err)
		}
	}
}
