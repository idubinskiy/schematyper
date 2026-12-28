package main

import (
	"encoding/json"
	"testing"
)

func TestCollidingFieldNames(t *testing.T) {
	var schema metaSchema
	if err := json.Unmarshal([]byte(`{
		"type": "object",
		"properties": {
			"name": {"type": "string"},
			"name$": {"type": "string"},
			"name-": {"type": "string"},
			"name2": {"type": "string"},
			"schema": {"type": "string"},
			"$schema": {"type": "string"}
		}
	}`), &schema); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"name": "Name", "name$": "Name3", "name-": "Name4",
		"name2": "Name2", "$schema": "Schema", "schema": "Schema2",
	}
	oldTypes, oldNames := types, typesByName
	types, typesByName = make(map[string]goType), make(stringSetMap)
	defer func() { types, typesByName = oldTypes, oldNames }()

	ref := processType(&schema, "Example", "", "#/example", "#")
	fields := types[ref].Fields
	if len(fields) != len(want) {
		t.Fatalf("got %d fields, want %d", len(fields), len(want))
	}
	for _, f := range fields {
		if f.Name != want[f.PropertyName] {
			t.Errorf("property %q: got %q, want %q", f.PropertyName, f.Name, want[f.PropertyName])
		}
	}
}
