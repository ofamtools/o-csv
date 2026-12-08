package catalog_test

import (
	"encoding/json"
	"ofam.dev/o-csv/subsystems/catalog"
	"ofam.dev/o-csv/subsystems/values"
	"os"
	"path/filepath"
	"testing"
)

func source(path string) values.Source { return values.NewSource(path, values.Format{}) }
func change(kind, id string, props map[string]any) values.Change {
	return values.NewChange(nil, values.PropertiesFromMap(props), []values.Ref{values.NewRef(kind, id)}, values.Revision{}, values.Revision{})
}

func TestUniversalSourcesAndPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "catalog.json")
	data := []byte(`[{"kind":"setting","id":"matchMode","properties":{"id":"matchMode","value":"regex"}}]`)
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	c := catalog.New()
	loaded, err := c.Load(source(path))
	if err != nil {
		t.Fatal(err)
	}
	memory := catalog.NewDefinitions()
	if err := memory.Merge(data); err != nil {
		t.Fatal(err)
	}
	a, _ := loaded.Get("setting", "matchMode")
	b, _ := memory.Get("setting", "matchMode")
	if a.Property("value") != b.Property("value") {
		t.Fatal("file and live definitions diverged")
	}
	if err := loaded.Apply(change("setting", "matchMode", map[string]any{"value": "fuzzy"})); err != nil {
		t.Fatal(err)
	}
	again, err := c.Reload()
	if err != nil {
		t.Fatal(err)
	}
	record, _ := again.Get("setting", "matchMode")
	if record.Property("value") != "fuzzy" {
		t.Fatal("edit did not persist")
	}
	// Turning the destination into a nonempty directory forces atomic rename to fail.
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(path, "catalog.json"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(path, "catalog.json", "keep"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	revision := again.Revision()
	if err := again.Apply(change("setting", "matchMode", map[string]any{"value": "substring"})); err == nil {
		t.Fatal("expected persistence error")
	}
	record, _ = again.Get("setting", "matchMode")
	if record.Property("value") != "fuzzy" || !again.Revision().Equal(revision) {
		t.Fatal("failed persistence changed publication")
	}
}

func TestDiagnosticsAndAdapterResolution(t *testing.T) {
	d := catalog.NewDefinitions()
	err := d.Merge([]byte(`[{"kind":"setting","id":"valid","properties":{"value":true}},{"kind":"setting","properties":{}}]`))
	if err == nil || len(d.Diagnostics()) != 1 {
		t.Fatal("missing invalid-record diagnostic")
	}
	if _, ok := d.Get("setting", "valid"); !ok {
		t.Fatal("valid record discarded")
	}
	c := catalog.New()
	loaded, err := c.Load(source(""))
	if err != nil {
		t.Fatal(err)
	}
	definition := values.NewDefinition(values.NewRef("adapter", "echo"), values.PropertiesFromMap(map[string]any{"implementation": "echo"}))
	adapter := values.NewAdapter(func(i values.Intent) values.Result { return values.NewResult(i.Properties(), nil) }, nil, nil)
	if err := loaded.Adapters().Register(definition, adapter); err != nil {
		t.Fatal(err)
	}
	result := c.Resolve(values.NewIntent("echo", values.PropertiesFromMap(map[string]any{"text": "hello"})))
	if !result.OK() || values.PropertiesToMap(result.Properties())["text"] != "hello" {
		t.Fatal("registered adapter not invoked")
	}
	if c.Resolve(values.NewIntent("missing", nil)).OK() {
		t.Fatal("missing adapter omitted its diagnostic")
	}
}

func TestCatalogInstancesAndBracketKeys(t *testing.T) {
	d, err := catalog.New().Load(source(""))
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Records("binding")) < 200 || len(d.Records("verb")) < 90 {
		t.Fatal("legacy instances missing")
	}
	for _, record := range d.Records("binding") {
		var binding map[string]any
		data, _ := json.Marshal(record.PropertyMap())
		_ = json.Unmarshal(data, &binding)
		for _, key := range anySlice(binding["keys"]) {
			if key == "[" || key == "]" {
				command := binding["command"]
				if command != "page.prev" && command != "page.next" {
					t.Fatalf("reserved bracket used by %v", command)
				}
			}
		}
	}
	for _, record := range d.Records("mode") {
		if record.ID() != "normal" && record.Property("base") == "normal" {
			t.Fatal("overlay inherits normal bindings")
		}
	}
	for _, id := range []string{"show.layout", "trail.placement"} {
		if _, ok := d.Get("setting", id); !ok {
			t.Fatalf("missing opt-out %s", id)
		}
	}
}
func anySlice(value any) []any { result, _ := value.([]any); return result }

func TestMetadataSchemaAndAdapterIdentityShareChange(t *testing.T) {
	d, err := catalog.New().Load(source(""))
	if err != nil {
		t.Fatal(err)
	}
	schema, ok := d.Get("schema", "csv.row")
	if !ok {
		t.Fatal("row schema absent")
	}
	fields, _ := schema.Property("fields").([]any)
	roles := map[string]bool{}
	for _, raw := range fields {
		field := raw.(map[string]any)
		role, _ := field["storageRole"].(string)
		roles[role] = true
	}
	if !roles["identity"] || !roles["source"] {
		t.Fatal("metadata roles absent")
	}
	definition, _ := d.Get("adapter", "filter.all")
	if err := d.Adapters().Register(definition, values.NewAdapter(func(i values.Intent) values.Result { return values.NewResult(i.Properties(), nil) }, nil, nil)); err != nil {
		t.Fatal(err)
	}
	if err := d.Apply(change("adapter", "filter.all", map[string]any{"id": "filter.renamed"})); err == nil {
		t.Fatal("unconfigured persistence must fail")
	}
	memory := catalog.NewDefinitions()
	encoded, _ := definition.Encode()
	envelope := append([]byte{'['}, encoded...)
	envelope = append(envelope, ']')
	if err := memory.Merge(envelope); err != nil {
		t.Fatal(err)
	}
	loaded, _ := memory.Get("adapter", "filter.all")
	if err := memory.Adapters().Register(loaded, values.NewAdapter(func(i values.Intent) values.Result { return values.NewResult(i.Properties(), nil) }, nil, nil)); err != nil {
		t.Fatal(err)
	}
	if err := memory.Apply(change("adapter", "filter.all", map[string]any{"id": "filter.renamed"})); err != nil {
		t.Fatal(err)
	}
	if _, ok := memory.Adapters().ByKey("filter.all"); ok {
		t.Fatal("stale identity callable")
	}
	if _, ok := memory.Adapters().ByKey("filter.renamed"); !ok {
		t.Fatal("renamed identity lost callable")
	}
	renamed, _ := memory.Get("adapter", "filter.renamed")
	data, _ := renamed.Encode()
	decoded, err := values.DecodeDefinition(data)
	if err != nil {
		t.Fatal(err)
	}
	if decoded.Ref() != renamed.Ref() {
		t.Fatal("identity schema round trip changed ref")
	}
	if decoded.Property("record.kind") != "adapter" {
		t.Fatal("kind not inspectable")
	}
}
