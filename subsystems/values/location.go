package values

type Location struct {
	row    RowID
	column ColumnID
}

func NewLocation(row RowID, column ColumnID) Location { return Location{row: row, column: column} }
func (l Location) Row() RowID                         { return l.row }
func (l Location) Column() ColumnID                   { return l.column }
func (l Location) Empty() bool                        { return l.row.String() == "" }

type Locations struct {
	row    Location
	detail Location
}

func NewLocations(row, detail Location) Locations { return Locations{row: row, detail: detail} }
func (l Locations) Row() Location                 { return l.row }
func (l Locations) Detail() Location              { return l.detail }
