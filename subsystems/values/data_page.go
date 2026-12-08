package values

type DataPage struct {
	source         RowSource
	order          RowSequence
	pagination     *Pagination
	matched, total int
}

func NewDataPage(source RowSource, order RowSequence, pagination *Pagination, matched, total int) DataPage {
	return DataPage{source: source, order: order, pagination: pagination, matched: matched, total: total}
}
func (p DataPage) Source() RowSource { return p.source }
func (p DataPage) Rows() RowSequence {
	if p.pagination == nil {
		return p.order
	}
	return p.order.Window(p.pagination.Offset(), p.pagination.Capacity())
}
func (p DataPage) Each(visit func(RowID) bool) { p.Rows().Each(visit) }
func (p DataPage) ItemCount() int              { return p.Rows().ItemCount() }
func (p DataPage) MatchedItems() int           { return p.matched }
func (p DataPage) TotalItems() int             { return p.total }
func (p DataPage) HasNext() bool {
	return p.pagination != nil && p.pagination.Offset()+p.ItemCount() < p.matched
}
func (p DataPage) HasPrev() bool { return p.pagination != nil && p.pagination.Offset() > 0 }
func (p DataPage) Cell(row RowID, column ColumnID) (Cell, bool) {
	if p.source == nil {
		return Cell{}, false
	}
	return p.source.Cell(row, column)
}
func (p DataPage) Columns() Columns {
	if p.source == nil {
		return Columns{}
	}
	return p.source.Columns()
}
func (p DataPage) Revision() Revision {
	if p.source == nil {
		return Revision{}
	}
	return p.source.Revision()
}
func (p DataPage) Row(id RowID) RowSource { return singleRow(p, id) }
