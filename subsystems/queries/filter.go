package queries

import (
	"fmt"
	"ofam.dev/o-csv/subsystems/values"
)

type FilterPlan struct {
	source values.RowSource
	query  values.Query
}

func NewFilterPlan(source values.RowSource, query values.Query) *FilterPlan {
	return &FilterPlan{source: source, query: query}
}
func (p *FilterPlan) Execute() (values.DataPage, error) {
	if err := p.validate(); err != nil {
		return p.empty(), err
	}
	predicates, err := p.compile()
	if err != nil {
		return p.empty(), err
	}
	ids := p.collect(predicates)
	ordered := NewSortPlan(p.source, p.query.Order()).Apply(values.NewRowSequence(ids))
	return values.NewDataPage(p.source, ordered, p.query.Pagination(), len(ids), p.source.ItemCount()), nil
}
func (p *FilterPlan) empty() values.DataPage {
	return values.NewDataPage(p.source, values.NewRowSequence(nil), nil, 0, p.source.ItemCount())
}
func (p *FilterPlan) validate() error {
	if page := p.query.Pagination(); page != nil {
		if page.Offset() < 0 || page.Capacity() < 0 {
			return fmt.Errorf("negative pagination")
		}
	}
	order := p.query.Order()
	if order.Empty() {
		if order.Direction() == "desc" {
			return fmt.Errorf("descending requires a sort column")
		}
		return nil
	}
	if _, ok := p.source.Columns().ByID(order.Column()); !ok {
		return fmt.Errorf("unknown sort column %s", order.Column().String())
	}
	return nil
}
func (p *FilterPlan) compile() ([]condition, error) {
	out := []condition{}
	for _, predicate := range p.query.Predicates() {
		c, err := newCondition(p.source, predicate, p.query.Matcher())
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, nil
}
func (p *FilterPlan) collect(predicates []condition) []values.RowID {
	ids := []values.RowID{}
	p.source.Rows().Each(func(id values.RowID) bool {
		if matchesAll(predicates, id) {
			ids = append(ids, id)
		}
		return true
	})
	return ids
}
func matchesAll(predicates []condition, id values.RowID) bool {
	for _, c := range predicates {
		if !c.Match(id) {
			return false
		}
	}
	return true
}

type condition struct {
	source  values.RowSource
	column  values.ColumnID
	matcher values.Matcher
}

func newCondition(source values.RowSource, predicate values.Predicate, matcher values.Matcher) (condition, error) {
	if predicate.Column().String() != "" {
		if _, ok := source.Columns().ByID(predicate.Column()); !ok {
			return condition{}, fmt.Errorf("unknown filter column %s", predicate.Column().String())
		}
	}
	if matcher == nil {
		return condition{}, fmt.Errorf("query matcher is not configured")
	}
	compiled, err := matcher.Compile(predicate.Text())
	return condition{source: source, column: predicate.Column(), matcher: compiled}, err
}
func (c condition) Match(id values.RowID) bool {
	if c.column.String() != "" {
		cell, ok := c.source.Cell(id, c.column)
		return ok && c.matcher.Match(cell.Text())
	}
	matched := false
	c.source.Columns().Each(func(p values.Property) bool {
		cell, _ := c.source.Cell(id, values.NewColumnID(p.ID()))
		matched = c.matcher.Match(cell.Text())
		return !matched
	})
	return matched
}

func (p *FilterPlan) Evaluate() (values.DataPage, error) { return p.Execute() }
func (p *FilterPlan) Match(row values.RowID) (bool, error) {
	conditions, err := p.compile()
	if err != nil {
		return false, err
	}
	return matchesAll(conditions, row), nil
}
func (p *FilterPlan) Empty() bool { return p.source.ItemCount() == 0 }
