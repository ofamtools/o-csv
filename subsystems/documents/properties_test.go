package documents

import (
	"ofam.dev/o-csv/subsystems/formats"
	"ofam.dev/o-csv/subsystems/values"
	"testing"
)

func TestUniversalPropertyChangesAndCSVProjection(t *testing.T) {
	props := []values.Property{
		values.NewStoredProperty("identity-slot", "row", "string", "identity", "id", "a"),
		values.NewStoredProperty("type-slot", "kind", "string", "identity", "kind", "entry"),
		values.NewStoredProperty("source-slot", "file", "string", "source", "path", "original.csv"),
		values.NewStoredProperty("column:0", "row", "string", "cell", "", "cell row"),
		values.NewStoredProperty("column:1", "kind", "string", "cell", "", "cell kind"),
		values.NewStoredProperty("column:2", "file", "string", "cell", "", "cell file"),
	}
	format := values.NewFormat("csv", ',', true, formats.NewCodec(formats.DecodeDelimited, formats.EncodeDelimited))
	data := values.NewDataset([]values.Record{values.NewRecord(values.NewRef("", ""), props)}, values.NewColumns(props), values.NewRevision(0))
	b := NewBuffer(data, values.NewSource("original.csv", format))
	original := b.Snapshot()
	next := []string{"b", "updated", "moved.csv", "new row", "new kind", "new file"}
	current := values.NewRowID("a")
	for index, p := range props {
		record, ok := b.Record(current)
		if !ok {
			t.Fatal("missing current row")
		}
		if _, err := b.Apply(values.NewChange([]values.Property{p}, []values.Property{values.NewProperty(p.ID(), p.Label(), p.Kind(), next[index])}, []values.Ref{record.Ref()}, b.Revision(), b.NextRevision())); err != nil {
			t.Fatal(err)
		}
		if index == 0 {
			current = values.NewRowID("b")
		}
		record, _ = b.Record(current)
		changed, _ := record.Property(p.ID())
		if changed.Value() != next[index] {
			t.Fatal("property did not change", p.ID())
		}
		if _, ok = b.Undo(); !ok {
			t.Fatal("undo", p.ID())
		}
		if _, ok = b.Redo(); !ok {
			t.Fatal("redo", p.ID())
		}
	}
	record, _ := b.Record(current)
	if record.Ref().Kind() != "updated" {
		t.Fatal("kind did not project")
	}
	if original.Rows().Index(values.NewRowID("a")) != 0 {
		t.Fatal("old snapshot identity changed")
	}
	old, _ := original.Cell(values.NewRowID("a"), values.NewColumnID("source-slot"))
	if old.Text() != "original.csv" {
		t.Fatal("old snapshot metadata changed")
	}
	encoded, err := formats.Encode(b.Snapshot(), format)
	if err != nil {
		t.Fatal(err)
	}
	if string(encoded) != "row,kind,file\nnew row,new kind,new file\n" {
		t.Fatalf("cell projection %q", encoded)
	}
	round, err := formats.Decode(encoded, format)
	if err != nil || round.Columns().ItemCount() != 3 || round.ItemCount() != 1 {
		t.Fatal("roundtrip", err)
	}
	for range props {
		if _, ok := b.Undo(); !ok {
			t.Fatal("complete undo")
		}
	}
	record, ok := b.Record(values.NewRowID("a"))
	if !ok || record.Ref().Kind() != "entry" {
		t.Fatal("identity restoration")
	}
}
