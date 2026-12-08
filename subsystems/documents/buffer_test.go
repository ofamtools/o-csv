package documents

import (
	"ofam.dev/o-csv/subsystems/formats"
	"ofam.dev/o-csv/subsystems/values"
	"os"
	"path/filepath"
	"testing"
)

func newTestBuffer(t *testing.T) *Buffer {
	t.Helper()
	format := values.NewFormat("csv", ',', true, formats.NewCodec(formats.DecodeDelimited, formats.EncodeDelimited))
	data, err := formats.Decode([]byte("name\nold\n"), format)
	if err != nil {
		t.Fatal(err)
	}
	return NewBuffer(data, values.NewSource("", format))
}
func TestHistoryBranchAndOldSave(t *testing.T) {
	b := newTestBuffer(t)
	old := b.Snapshot()
	loc := values.NewLocation(values.NewRowID("0"), values.NewColumnID("column:0"))
	if changed, err := b.ReplaceCell(loc, "old"); err != nil || changed || b.CanUndo() {
		t.Fatal("no-op history")
	}
	b.ReplaceCell(loc, "one")
	saved := b.Revision()
	b.ReplaceCell(loc, "two")
	b.Saved(saved)
	if !b.Dirty() {
		t.Fatal("old save cleared newer edit")
	}
	b.Undo()
	if b.Dirty() {
		t.Fatal("undo failed savepoint")
	}
	b.Undo()
	b.ReplaceCell(loc, "branch")
	if b.CanRedo() || !b.Dirty() {
		t.Fatal("branch history")
	}
	cell, _ := old.Cell(loc.Row(), loc.Column())
	if cell.Text() != "old" {
		t.Fatal("old snapshot changed")
	}
}
func TestInsertDeleteIdentityChangeUndo(t *testing.T) {
	b := newTestBuffer(t)
	id, err := b.InsertBlank(0)
	if err != nil {
		t.Fatal(err)
	}
	record, _ := b.Record(id)
	before := values.NewStoredProperty("custom-key", "Identity", "string", "identity", "id", id.String())
	after := before.Bind("new")
	if _, err = b.Apply(values.NewChange([]values.Property{before}, []values.Property{after}, []values.Ref{record.Ref()}, b.Revision(), b.NextRevision())); err != nil {
		t.Fatal(err)
	}
	if _, ok := b.Record(id); ok {
		t.Fatal("old identity survived")
	}
	b.Undo()
	if _, ok := b.Record(id); !ok {
		t.Fatal("rekey inverse")
	}
	b.Delete(id)
	b.Undo()
	if b.Snapshot().Rows().Index(id) != 0 {
		t.Fatal("delete inverse position")
	}
}
func TestAtomicSavePreservesLinkAndMode(t *testing.T) {
	b := newTestBuffer(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "data.csv")
	if err := os.WriteFile(path, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link.csv")
	if err := os.Symlink(path, link); err != nil {
		t.Fatal(err)
	}
	_, err := New().Save(b, values.NewSource(link, b.Source().Format()))
	if err != nil {
		t.Fatal(err)
	}
	info, _ := os.Lstat(link)
	if info.Mode()&os.ModeSymlink == 0 {
		t.Fatal("link replaced")
	}
	info, _ = os.Stat(path)
	if info.Mode().Perm() != 0600 {
		t.Fatal("mode changed")
	}
	if _, err = New().Save(b, values.NewSource(filepath.Join(dir, "absent", "x"), b.Source().Format())); err == nil {
		t.Fatal("expected failed save")
	}
}
