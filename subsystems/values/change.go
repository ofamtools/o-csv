package values

import "reflect"

type Change struct {
	before, after                 []Property
	refs                          []Ref
	beforeRevision, afterRevision Revision
	rows                          []RowChange
}

func NewChange(before, after []Property, refs []Ref, beforeRevision, afterRevision Revision) Change {
	return Change{before: cloneProperties(before), after: cloneProperties(after), refs: cloneValues(refs), beforeRevision: beforeRevision, afterRevision: afterRevision}
}
func (c Change) Empty() bool              { return reflect.DeepEqual(c.before, c.after) && len(c.rows) == 0 }
func (c Change) Forward() []Property      { return cloneProperties(c.after) }
func (c Change) Reverse() []Property      { return cloneProperties(c.before) }
func (c Change) Refs() []Ref              { return cloneValues(c.refs) }
func (c Change) BeforeRevision() Revision { return c.beforeRevision }
func (c Change) AfterRevision() Revision  { return c.afterRevision }
func (c Change) Rows() []RowChange        { return cloneValues(c.rows) }

// RowChange is an identity-preserving record replacement; absence expresses insertion or deletion.
type RowChange struct {
	before, after *Record
	position      int
}

func NewRowChange(before, after *Record, position int) RowChange {
	return RowChange{before: copyRecord(before), after: copyRecord(after), position: position}
}
func (r RowChange) Before() *Record { return copyRecord(r.before) }
func (r RowChange) After() *Record  { return copyRecord(r.after) }
func (r RowChange) Position() int   { return r.position }
func NewRecordChange(rows []RowChange, before, after Revision) Change {
	return Change{rows: cloneValues(rows), beforeRevision: before, afterRevision: after}
}

func copyRecord(record *Record) *Record {
	if record == nil {
		return nil
	}
	copy := NewRecord(record.Ref(), record.Properties())
	return &copy
}
