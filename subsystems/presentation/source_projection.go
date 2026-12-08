package presentation

import (
	"fmt"
	"ofam.dev/o-csv/subsystems/values"
)

// SourceProjection adapts frozen row/property collections to primitive payloads.
type SourceProjection struct {
	source string
	frame  values.Frame
}

func NewSourceProjection(source string, frame values.Frame) *SourceProjection {
	return &SourceProjection{source: source, frame: frame}
}
func (s *SourceProjection) Properties() map[string]any {
	projections := map[string]func() map[string]any{"rows": s.Rows, "properties": s.PropertiesTable, "form": s.Form}
	if project := projections[s.source]; project != nil {
		return project()
	}
	if props, ok := s.frame.State(s.source).(map[string]any); ok {
		return props
	}
	return map[string]any{}
}
func (s *SourceProjection) Rows() map[string]any {
	columns := []map[string]any{}
	s.frame.Columns().Each(func(p values.Property) bool {
		columns = append(columns, map[string]any{"key": p.ID(), "title": p.Label()})
		return true
	})
	rows := []map[string]any{}
	ids := []string{}
	if s.frame.Rows() != nil {
		s.frame.Rows().Rows().Each(func(id values.RowID) bool {
			row := map[string]any{}
			s.frame.Columns().Each(func(p values.Property) bool {
				cell, _ := s.frame.Rows().Cell(id, values.NewColumnID(p.ID()))
				row[p.ID()] = cell.Text()
				return true
			})
			rows = append(rows, row)
			ids = append(ids, id.String())
			return true
		})
	}
	return map[string]any{"columns": columns, "rows": rows, "rowIDs": ids, "selected": s.frame.State("rowIndex"), "selectedCol": s.frame.State("columnIndex")}
}
func (s *SourceProjection) PropertiesTable() map[string]any {
	columns := []map[string]any{
		{"key": "property", "title": "Property"},
		{"key": "value", "title": "Value"},
	}
	rows := []map[string]any{}
	for _, p := range s.frame.Properties() {
		rows = append(rows, map[string]any{"property": p.Label(), "value": fmt.Sprint(p.Value())})
	}
	return map[string]any{"columns": columns, "rows": rows, "selected": s.frame.State("columnIndex")}
}
func (s *SourceProjection) Form() map[string]any {
	fields := []map[string]any{}
	vals := map[string]any{}
	for _, p := range s.frame.Properties() {
		fields = append(fields, map[string]any{"name": p.ID(), "label": p.Label(), "default": p.Value(), "type": p.Kind()})
		vals[p.ID()] = p.Value()
	}
	return map[string]any{"fields": fields, "values": vals, "active": s.frame.State("columnIndex"), "editing": true}
}
