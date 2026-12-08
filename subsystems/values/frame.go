package values

type Frame struct {
	source     RowSource
	rows       RowSource
	location   Location
	properties []Property
	view       Definition
}

func NewFrame(source, rows RowSource, location Location, properties []Property) Frame {
	return Frame{source: source, rows: rows, location: location, properties: append([]Property(nil), properties...)}
}
func (f Frame) Location() Location     { return f.location }
func (f Frame) Properties() []Property { return append([]Property(nil), f.properties...) }
func (f Frame) Empty() bool            { return f.rows == nil || f.rows.ItemCount() == 0 }
func (f Frame) Source() RowSource      { return f.source }
func (f Frame) Rows() RowSource        { return f.rows }
func (f Frame) Columns() Columns       { return f.source.Columns() }

func NewViewFrame(source, rows RowSource, location Location, properties []Property, view Definition) Frame {
	return Frame{source: source, rows: rows, location: location, properties: append([]Property(nil), properties...), view: view}
}
func (f Frame) State(key string) any { return f.view.Property(key) }
