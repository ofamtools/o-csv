package documents

import (
	"fmt"
	"ofam.dev/o-csv/subsystems/values"
)

type Buffer struct {
	data      values.Dataset
	history   *History
	savepoint *Savepoint
	source    values.Source
	serial    uint64
	nextID    int
}

func NewBuffer(data values.Dataset, source values.Source) *Buffer {
	return &Buffer{data: data, source: source, history: NewHistory(), savepoint: NewSavepoint(data.Revision()), serial: data.Revision().Number(), nextID: data.ItemCount()}
}
func (b *Buffer) Snapshot() values.RowSource                   { return b.data }
func (b *Buffer) Source() values.Source                        { return b.source }
func (b *Buffer) Record(id values.RowID) (values.Record, bool) { return b.data.Record(id) }
func (b *Buffer) Revision() values.Revision                    { return b.data.Revision() }
func (b *Buffer) NextRevision() values.Revision                { return values.NewRevision(b.serial + 1) }
func (b *Buffer) Dirty() bool                                  { return !b.savepoint.Matches(b.Revision()) }
func (b *Buffer) CanUndo() bool                                { return b.history.CanUndo() }
func (b *Buffer) CanRedo() bool                                { return b.history.CanRedo() }
func (b *Buffer) Saved(revision values.Revision) error         { return b.savepoint.Accept(revision) }
func (b *Buffer) Apply(change values.Change) (values.Revision, error) {
	if change.Empty() {
		return b.Revision(), nil
	}
	if !change.BeforeRevision().Equal(b.Revision()) {
		return b.Revision(), fmt.Errorf("change source revision is stale")
	}
	data, err := b.data.Rewrite(change, true)
	if err != nil {
		return b.Revision(), err
	}
	b.data = data
	b.serial = max(b.serial, data.Revision().Number())
	b.history.Commit(change)
	return b.Revision(), nil
}
func (b *Buffer) Undo() (values.Change, bool) {
	change, ok := b.history.Previous()
	if !ok {
		return change, false
	}
	data, err := b.data.Rewrite(change, false)
	if err != nil {
		return change, false
	}
	b.data = data
	return b.history.Undo()
}
func (b *Buffer) Redo() (values.Change, bool) {
	change, ok := b.history.Next()
	if !ok {
		return change, false
	}
	data, err := b.data.Rewrite(change, true)
	if err != nil {
		return change, false
	}
	b.data = data
	return b.history.Redo()
}
