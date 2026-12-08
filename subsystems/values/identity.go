package values

type Ref struct{ kind, id string }

func NewRef(kind, id string) Ref { return Ref{kind: kind, id: id} }
func (r Ref) Kind() string       { return r.kind }
func (r Ref) ID() string         { return r.id }

type RowID struct{ value string }

func NewRowID(value string) RowID { return RowID{value: value} }
func (r RowID) String() string    { return r.value }

type ColumnID struct{ value string }

func NewColumnID(value string) ColumnID { return ColumnID{value: value} }
func (c ColumnID) String() string       { return c.value }
