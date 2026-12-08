package values

type Query struct {
	predicates []Predicate
	mode       string
	order      Order
	pagination *Pagination
	matcher    Matcher
}

func NewQuery(predicates []Predicate, mode string, order Order, pagination *Pagination, matcher Matcher) Query {
	return Query{predicates: cloneValues(predicates), mode: mode, order: order, pagination: pagination, matcher: matcher}
}
func (q Query) Predicates() []Predicate { return cloneValues(q.predicates) }
func (q Query) Mode() string            { return q.mode }
func (q Query) Order() Order            { return q.order }
func (q Query) Pagination() *Pagination { return q.pagination }
func (q Query) Matcher() Matcher        { return q.matcher }

type Predicate struct {
	column         ColumnID
	text, operator string
}

func NewPredicate(column ColumnID, text, operator string) Predicate {
	return Predicate{column: column, text: text, operator: operator}
}
func (p Predicate) Column() ColumnID { return p.column }
func (p Predicate) Text() string     { return p.text }
func (p Predicate) Operator() string { return p.operator }
