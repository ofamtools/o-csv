package tables

import "ofam.dev/o-csv/subsystems/values"

type Grouping struct {
	page     values.DataPage
	column   values.ColumnID
	expanded map[string]bool
}

func NewGrouping(page values.DataPage, column values.ColumnID) *Grouping {
	return &Grouping{page: page, column: column, expanded: map[string]bool{}}
}
func (g *Grouping) Groups() values.Groups {
	members := map[string][]values.RowID{}
	g.page.Each(func(id values.RowID) bool {
		cell, _ := g.page.Cell(id, g.column)
		key := cell.Text()
		members[key] = append(members[key], id)
		return true
	})
	groups := map[string]values.RowSequence{}
	for key, ids := range members {
		groups[key] = values.NewRowSequence(ids)
	}
	return values.NewGroups(groups)
}
func (g *Grouping) Expand(key string)        { g.expanded[key] = true }
func (g *Grouping) Collapse(key string)      { delete(g.expanded, key) }
func (g *Grouping) Expanded(key string) bool { return g.expanded[key] }
func (g *Grouping) Empty() bool              { return g.page.ItemCount() == 0 }
