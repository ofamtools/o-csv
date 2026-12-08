package values_test

import (
	"ofam.dev/o-csv/subsystems/values"
	"testing"
)

func TestDefinitionOwnershipAndEditableIdentity(t *testing.T) {
	nested := map[string]any{"list": []any{"original"}}
	definition := values.NewDefinition(values.NewRef("setting", "old"), append(values.PropertiesFromMap(nested), values.NewStoredProperty("id", "ID", "string", "identity", "id", "old"), values.NewStoredProperty("record.kind", "Kind", "string", "identity", "kind", "setting")))
	nested["list"].([]any)[0] = "input changed"
	returned := definition.Property("list").([]any)
	returned[0] = "result changed"
	if definition.Property("list").([]any)[0] != "original" {
		t.Fatal("definition leaks aliases")
	}
	records := values.NewDefinitions(nil)
	if err := records.Register(definition); err != nil {
		t.Fatal(err)
	}
	detached := records.Clone()
	change := values.NewChange(nil, values.PropertiesFromMap(map[string]any{"id": "new", "record.kind": "page", "list": []any{"edited"}}), []values.Ref{definition.Ref()}, values.Revision{}, values.Revision{})
	if err := records.Apply(change); err != nil {
		t.Fatal(err)
	}
	if _, ok := records.Get("setting", "old"); ok {
		t.Fatal("old identity retained")
	}
	if record, ok := records.Get("page", "new"); !ok || record.Property("list").([]any)[0] != "edited" {
		t.Fatal("ordinary property edit did not rekey")
	}
	if _, ok := detached.Get("setting", "old"); !ok {
		t.Fatal("snapshot changed after rekey")
	}
}
