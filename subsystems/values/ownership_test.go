package values

import "testing"

func TestDatasetOwnershipAndWindows(t *testing.T) {
	props := []Property{NewProperty("c", "name", "string", "old")}
	columns := NewColumns(props)
	record := NewRecord(NewRef("row", "a"), props)
	data := NewDataset([]Record{record}, columns, NewRevision(0))
	props[0] = NewProperty("c", "name", "string", "changed")
	cell, _ := data.Cell(NewRowID("a"), NewColumnID("c"))
	if cell.Text() != "old" {
		t.Fatal("constructor alias")
	}
	change := NewChange(record.Properties(), []Property{NewProperty("c", "name", "string", "new")}, []Ref{record.Ref()}, NewRevision(0), NewRevision(1))
	next, err := data.Rewrite(change, true)
	if err != nil {
		t.Fatal(err)
	}
	cell, _ = data.Cell(NewRowID("a"), NewColumnID("c"))
	if cell.Text() != "old" {
		t.Fatal("snapshot mutated")
	}
	cell, _ = next.Cell(NewRowID("a"), NewColumnID("c"))
	if cell.Text() != "new" {
		t.Fatal("mutation missing")
	}
	page := NewDataPage(next, next.Rows(), nil, 1, 1)
	if page.Source() != next {
		t.Fatal("source not shared")
	}
	if page.Row(NewRowID("missing")).ItemCount() != 0 {
		t.Fatal("unknown row included")
	}
}
func TestPropertyNestedOwnership(t *testing.T) {
	m := map[string]any{"list": []any{map[string]any{"x": "old"}}}
	p := NewProperty("x", "x", "json", m)
	m["list"].([]any)[0].(map[string]any)["x"] = "new"
	v := p.Value().(map[string]any)
	if v["list"].([]any)[0].(map[string]any)["x"] != "old" {
		t.Fatal("input alias")
	}
	v["list"] = "replacement"
	if _, ok := p.Value().(map[string]any)["list"].([]any); !ok {
		t.Fatal("output alias")
	}
}
func TestRowChangeDetachesRecords(t *testing.T) {
	before := NewRecord(NewRef("row", "a"), []Property{NewProperty("value", "Value", "string", "old")})
	after := before.Rewrite([]Property{NewProperty("value", "Value", "string", "new")})
	change := NewRowChange(&before, &after, 0)
	before = NewRecord(NewRef("row", "replaced"), nil)
	after = before
	if change.Before().Ref().ID() != "a" || change.After().Ref().ID() != "a" {
		t.Fatal("caller record pointer retained")
	}
	returned := change.After()
	*returned = before
	p, _ := change.After().Property("value")
	if p.Value() != "new" {
		t.Fatal("returned record pointer retained")
	}
}
