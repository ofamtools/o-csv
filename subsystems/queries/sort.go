package queries

import (
	"ofam.dev/o-csv/subsystems/values"
	"slices"
	"strconv"
	"strings"
)

type SortPlan struct {
	source values.RowSource
	order  values.Order
}

func NewSortPlan(source values.RowSource, order values.Order) *SortPlan {
	return &SortPlan{source: source, order: order}
}
func (p *SortPlan) Apply(rows values.RowSequence) values.RowSequence {
	if p.order.Empty() {
		return rows
	}
	ids := []values.RowID{}
	rows.Each(func(id values.RowID) bool { ids = append(ids, id); return true })
	slices.SortStableFunc(ids, p.compare)
	return values.NewRowSequence(ids)
}
func (p *SortPlan) compare(a, b values.RowID) int {
	left, _ := p.source.Cell(a, p.order.Column())
	right, _ := p.source.Cell(b, p.order.Column())
	result := CompareCells(left.Text(), right.Text())
	if p.order.Direction() == "desc" || p.order.Direction() == "descending" {
		return -result
	}
	return result
}
func CompareCells(a, b string) int {
	a, b = strings.TrimSpace(a), strings.TrimSpace(b)
	if a == b {
		return 0
	}
	if a == "" {
		return 1
	}
	if b == "" {
		return -1
	}
	fa, ea := strconv.ParseFloat(a, 64)
	fb, eb := strconv.ParseFloat(b, 64)
	if ea == nil && eb == nil {
		return compareNumbers(fa, fb)
	}
	if c := strings.Compare(strings.ToLower(a), strings.ToLower(b)); c != 0 {
		return c
	}
	return strings.Compare(a, b)
}
func compareNumbers(a, b float64) int {
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}

func (p *SortPlan) Order(rows values.RowSequence) values.RowSequence { return p.Apply(rows) }
func (p *SortPlan) Compare(left, right values.RowID) int             { return p.compare(left, right) }
func (p *SortPlan) Empty() bool                                      { return p.order.Empty() }
