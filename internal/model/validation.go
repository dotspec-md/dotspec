package model

import (
	"bytes"
	"encoding/json"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"

	modelschema "github.com/dotspec-md/dotspec/model"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

type Finding struct {
	Code    string `json:"code"`
	Path    string `json:"path"`
	Message string `json:"message"`
	Source  string `json:"source,omitempty"`
	Line    int    `json:"line,omitempty"`
	Column  int    `json:"column,omitempty"`
}

type slotDefinition struct {
	Annotations     map[string]string `json:"annotations"`
	Range           string            `json:"range"`
	ReferenceRanges []string          `json:"reference_ranges"`
	InlineRanges    []string          `json:"inline_ranges"`
	Multivalued     bool              `json:"multivalued"`
	Inlined         bool              `json:"inlined"`
}

type classDefinition struct {
	Subsets     []string                  `json:"subsets"`
	Abstract    bool                      `json:"abstract"`
	Ancestors   []string                  `json:"ancestors"`
	Slots       map[string]slotDefinition `json:"slots"`
	Annotations map[string]string         `json:"annotations"`
}

type modelCatalog struct {
	ModelVersion          string                     `json:"model_version"`
	RepresentationVersion string                     `json:"representation_version"`
	Enums                 map[string][]string        `json:"enums"`
	Classes               map[string]classDefinition `json:"classes"`
	// Projections lists the canonical Class.field paths included in relationship views.
	Projections []string `json:"projections"`
}

type modelRuntime struct {
	classes map[string]*jsonschema.Schema
	schema  *jsonschema.Schema
	catalog modelCatalog
	err     error
}

var compiledModel = sync.OnceValue(func() modelRuntime {
	var catalog modelCatalog
	if err := json.Unmarshal(modelschema.CatalogJSON, &catalog); err != nil {
		return modelRuntime{err: fmt.Errorf("read model catalog: %w", err)}
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(modelschema.SchemaJSON))
	if err != nil {
		return modelRuntime{err: err}
	}
	compiler := jsonschema.NewCompiler()
	const address = "https://dotspec.invalid/snapshot.schema.json"
	if err := compiler.AddResource(address, doc); err != nil {
		return modelRuntime{err: err}
	}
	schema, err := compiler.Compile(address)
	if err != nil {
		return modelRuntime{err: err}
	}
	classes := map[string]*jsonschema.Schema{}
	for name := range catalog.Classes {
		concrete, err := compiler.Compile(address + "#/$defs/" + escapePointer(name))
		if err != nil {
			return modelRuntime{err: fmt.Errorf("compile model class %s: %w", name, err)}
		}
		classes[name] = concrete
	}
	return modelRuntime{schema: schema, catalog: catalog, classes: classes}
})

// ValidateJSON checks the complete interchange shape and graph contract. It
// never fetches references, mutates source files, or treats source diagnostics
// as defects in a faithful snapshot of those diagnostics.
func ValidateJSON(data []byte) ([]Finding, error) {
	runtime := compiledModel()
	if runtime.err != nil {
		return nil, runtime.err
	}
	value, err := decodeSnapshotJSON(data)
	if err != nil {
		return []Finding{{Code: "shape.json", Path: "/", Message: err.Error()}}, nil
	}
	if err := runtime.schema.Validate(value); err != nil {
		return shapeFindings(runtime, value, err), nil
	}
	v := &graphValidator{catalog: runtime.catalog, records: map[string]locatedRecord{}, findings: []Finding{}}
	v.walk(Object(value), "Snapshot", "", true)
	v.walk(Object(value), "Snapshot", "", false)
	v.occurrenceRelationships()
	v.checkDomain()
	sort.Slice(v.findings, func(i, j int) bool {
		a, b := v.findings[i], v.findings[j]
		if a.Path != b.Path {
			return a.Path < b.Path
		}
		if a.Code != b.Code {
			return a.Code < b.Code
		}
		return a.Message < b.Message
	})
	return v.findings, nil
}

type locatedRecord struct {
	value Record
	path  string
}

type graphValidator struct {
	catalog        modelCatalog
	records        map[string]locatedRecord
	findings       []Finding
	orderedRecords []locatedRecord
}

func (v *graphValidator) add(code, path, message string) {
	f := Finding{Code: code, Path: path, Message: message}
	// The most specific containing record makes diagnostics deterministic.
	if record, ok := v.containingRecord(path); ok {
		if source, exists := v.records[v.sourceOf(record.value)]; exists {
			f.Source = String(source.value, "locator")
		}
	}
	v.findings = append(v.findings, f)
}

func (v *graphValidator) isA(kind, parent string) bool {
	return kind == parent || slices.Contains(v.catalog.Classes[kind].Ancestors, parent)
}

func (v *graphValidator) walk(object Record, class, path string, index bool) {
	if object == nil {
		return
	}
	if concrete := String(object, "kind"); v.isA(concrete, class) {
		class = concrete
	}
	definition := v.catalog.Classes[class]
	if index && v.isA(class, "Record") {
		id := String(object, "id")
		if earlier, found := v.records[id]; found {
			v.add("identity.duplicate", path+"/id", fmt.Sprintf("ID %q also occurs at %s", id, earlier.path))
		} else {
			v.records[id] = locatedRecord{object, path}
		}
	}
	if !index {
		v.checkValue(object, class, path)
	}
	names := make([]string, 0, len(definition.Slots))
	for name := range definition.Slots {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		slot := definition.Slots[name]
		value, present := object[name]
		if !present {
			continue
		}
		values := []any{value}
		if slot.Multivalued {
			values, _ = value.([]any)
		}
		for i, value := range values {
			location := path + "/" + escapePointer(name)
			if slot.Multivalued {
				location += "/" + strconv.Itoa(i)
			}
			if len(slot.ReferenceRanges) > 0 {
				if index {
					continue
				}
				id, _ := value.(string)
				target, exists := v.records[id]
				if !exists {
					v.add("reference.missing", location, fmt.Sprintf("record %q is absent from this snapshot", id))
					continue
				}
				allowed := false
				for _, parent := range slot.ReferenceRanges {
					allowed = allowed || v.isA(String(target.value, "kind"), parent)
				}
				if !allowed {
					v.add("reference.kind", location, fmt.Sprintf("%s is not an allowed target (%s)", String(target.value, "kind"), strings.Join(slot.ReferenceRanges, ", ")))
				}
			} else if _, exists := v.catalog.Classes[slot.Range]; exists {
				v.walk(Object(value), slot.Range, location, index)
			}
		}
	}
}

func escapePointer(text string) string {
	return strings.ReplaceAll(strings.ReplaceAll(text, "~", "~0"), "/", "~1")
}

func records(value any) []Record {
	var result []Record
	switch values := value.(type) {
	case []Record:
		return values
	case []any:
		for _, value := range values {
			if object := Object(value); object != nil {
				result = append(result, object)
			}
		}
	}
	return result
}

func valuesAt(object Record, path string) []string {
	parts := strings.Split(path, ".")
	var value any = object
	for _, part := range parts {
		value = Object(value)[part]
	}
	if text, ok := value.(string); ok {
		return []string{text}
	}
	return Strings(value)
}

func (v *graphValidator) containingRecord(path string) (locatedRecord, bool) {
	var result locatedRecord
	found := false
	for _, record := range v.records {
		if (path == record.path || strings.HasPrefix(path, record.path+"/")) && (!found || len(record.path) > len(result.path)) {
			result = record
			found = true
		}
	}
	return result, found
}

// The strict decoder rejects duplicate names and invalid Unicode. Keep the
// original number text so schema validation never sees rounded byte offsets.
func decodeSnapshotJSON(data []byte) (any, error) {
	read := jsonv2.UnmarshalFromFunc(func(dec *jsontext.Decoder, dest *any) error {
		if dec.StackDepth() > 1000 {
			return errors.New("snapshot JSON nesting exceeds the supported model depth")
		}
		if dec.PeekKind() != jsontext.KindNumber {
			return errors.ErrUnsupported // Use the default decoder for all other values.
		}
		raw, err := dec.ReadValue()
		*dest = json.Number(raw)
		return err
	})
	var value any
	err := jsonv2.Unmarshal(data, &value, jsonv2.WithUnmarshalers(read))
	return value, err
}
