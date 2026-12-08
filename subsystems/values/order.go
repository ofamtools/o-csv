package values

type Order struct {
	column    ColumnID
	direction string
}

func NewOrder(column ColumnID, direction string) Order {
	return Order{column: column, direction: direction}
}
func (o Order) Column() ColumnID  { return o.column }
func (o Order) Direction() string { return o.direction }
func (o Order) Empty() bool       { return o.column.String() == "" }
