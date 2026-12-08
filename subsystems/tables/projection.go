package tables

import "ofam.dev/o-csv/subsystems/values"

type Projection struct{ page values.DataPage }

func NewProjection(page values.DataPage) *Projection       { return &Projection{page: page} }
func (p *Projection) Rows() values.DataPage                { return p.page }
func (p *Projection) RowIDs() values.RowSequence           { return p.page.Rows() }
func (p *Projection) ItemCount() int                       { return p.page.ItemCount() }
func (p *Projection) RowIndex(id values.RowID) int         { return p.page.Rows().Index(id) }
func (p *Projection) RowAt(index int) (values.RowID, bool) { return p.page.Rows().At(index) }
func (p *Projection) Cell(location values.Location) (values.Cell, bool) {
	return p.page.Cell(location.Row(), location.Column())
}
func (p *Projection) Empty() bool             { return p.page.ItemCount() == 0 }
func (p *Projection) Columns() values.Columns { return p.page.Columns() }
