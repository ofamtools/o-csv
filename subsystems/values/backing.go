package values

import (
	"fmt"
	"slices"
)

type rowBacking struct {
	records map[RowID]Record
	order   RowSequence
	columns Columns
}

func newRowBacking(records []Record, columns Columns) *rowBacking {
	b := &rowBacking{records: make(map[RowID]Record), columns: columns}
	ids := make([]RowID, 0, len(records))
	for _, r := range records {
		id := NewRowID(r.Ref().ID())
		b.records[id] = NewRecord(r.Ref(), r.Properties())
		ids = append(ids, id)
	}
	b.order = NewRowSequence(ids)
	return b
}
func (b *rowBacking) Cell(row RowID, column ColumnID) (Cell, bool) {
	r, ok := b.records[row]
	if !ok {
		return Cell{}, false
	}
	p, ok := r.Property(column.String())
	if !ok {
		return Cell{}, false
	}
	return NewCell(fmt.Sprint(p.Value())), true
}
func (b *rowBacking) Rows() RowSequence              { return b.order }
func (b *rowBacking) Columns() Columns               { return b.columns }
func (b *rowBacking) ItemCount() int                 { return b.order.ItemCount() }
func (b *rowBacking) Record(id RowID) (Record, bool) { r, ok := b.records[id]; return r, ok }
func (b *rowBacking) Rewrite(change Change, forward bool) (*rowBacking, error) {
	out := b.clone()
	if err := out.applyProperties(change, forward); err != nil {
		return nil, err
	}
	for _, r := range change.Rows() {
		if err := out.replaceRow(r, forward); err != nil {
			return nil, err
		}
	}
	return out, nil
}
func (b *rowBacking) clone() *rowBacking {
	records := make([]Record, 0, b.ItemCount())
	b.order.Each(func(id RowID) bool { records = append(records, b.records[id]); return true })
	return newRowBacking(records, b.columns)
}
func (b *rowBacking) applyProperties(change Change, forward bool) error {
	props := change.Forward()
	if !forward {
		props = change.Reverse()
	}
	replacements := make([]RowChange, 0, len(change.Refs()))
	for _, ref := range change.Refs() {
		lookup := ref
		if !forward {
			lookup = NewRecord(ref, b.columns.Bind(change.Forward())).Ref()
		}
		id := NewRowID(lookup.ID())
		record, ok := b.records[id]
		if !ok {
			return fmt.Errorf("unknown row %s", id.String())
		}
		next := record.Rewrite(props)
		replacements = append(replacements, NewRowChange(&record, &next, b.order.Index(id)))
	}
	for _, replacement := range replacements {
		if err := b.replaceRow(replacement, true); err != nil {
			return err
		}
	}
	return nil
}
func (b *rowBacking) replaceRow(change RowChange, forward bool) error {
	before, after := change.Before(), change.After()
	if !forward {
		before, after = after, before
	}
	ids := []RowID{}
	b.order.Each(func(id RowID) bool { ids = append(ids, id); return true })
	at := min(max(change.Position(), 0), len(ids))
	if before != nil {
		id := NewRowID(before.Ref().ID())
		at = slices.Index(ids, id)
		if at < 0 {
			return fmt.Errorf("unknown row %s", id.String())
		}
		delete(b.records, id)
		ids = slices.Delete(ids, at, at+1)
	}
	if after != nil {
		id := NewRowID(after.Ref().ID())
		if _, ok := b.records[id]; ok {
			return fmt.Errorf("duplicate row %s", id.String())
		}
		b.records[id] = NewRecord(after.Ref(), after.Properties())
		ids = slices.Insert(ids, at, id)
	}
	b.order = NewRowSequence(ids)
	return nil
}
