package values

type Dataset struct {
	backing  *rowBacking
	revision Revision
}

func NewDataset(records []Record, columns Columns, revision Revision) Dataset {
	return Dataset{backing: newRowBacking(records, columns), revision: revision}
}
func (d Dataset) Cell(row RowID, column ColumnID) (Cell, bool) {
	if d.backing == nil {
		return Cell{}, false
	}
	return d.backing.Cell(row, column)
}
func (d Dataset) Columns() Columns {
	if d.backing == nil {
		return Columns{}
	}
	return d.backing.Columns()
}
func (d Dataset) Rows() RowSequence {
	if d.backing == nil {
		return RowSequence{}
	}
	return d.backing.Rows()
}
func (d Dataset) ItemCount() int {
	if d.backing == nil {
		return 0
	}
	return d.backing.ItemCount()
}
func (d Dataset) Revision() Revision     { return d.revision }
func (d Dataset) Row(id RowID) RowSource { return singleRow(d, id) }
func (d Dataset) Record(id RowID) (Record, bool) {
	if d.backing == nil {
		return Record{}, false
	}
	return d.backing.Record(id)
}
func (d Dataset) Rewrite(change Change, forward bool) (Dataset, error) {
	b, err := d.backing.Rewrite(change, forward)
	if err != nil {
		return Dataset{}, err
	}
	rev := change.AfterRevision()
	if !forward {
		rev = change.BeforeRevision()
	}
	return Dataset{backing: b, revision: rev}, nil
}
func singleRow(source RowSource, id RowID) DataPage {
	ids := []RowID{}
	if source.Rows().Index(id) >= 0 {
		ids = append(ids, id)
	}
	return NewDataPage(source, NewRowSequence(ids), nil, len(ids), source.ItemCount())
}
