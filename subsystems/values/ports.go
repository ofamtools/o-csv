package values

type RowSource interface {
	Cell(RowID, ColumnID) (Cell, bool)
	Columns() Columns
	Rows() RowSequence
	ItemCount() int
	Revision() Revision
	Row(RowID) RowSource
}
type Codec interface {
	Detect([]byte) rune
	Decode([]byte, Format) (Dataset, error)
	Encode(RowSource, Format) ([]byte, error)
}
type Matcher interface {
	Compile(string) (Matcher, error)
	Match(string) bool
}
