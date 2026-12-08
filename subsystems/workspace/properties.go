package workspace

import (
	"fmt"
	"ofam.dev/o-csv/subsystems/values"
)

// Properties materializes declarative schema and source cells into one dataset.
type Properties struct {
	schema values.Definition
	source values.RowSource
	path   string
}

func NewProperties(schema values.Definition, source values.RowSource, path string) *Properties {
	return &Properties{schema: schema, source: source, path: path}
}
func (p *Properties) Dataset() values.Dataset {
	columns := p.columns()
	records := []values.Record{}
	p.source.Rows().Each(func(id values.RowID) bool { records = append(records, p.record(id, columns)); return true })
	return values.NewDataset(records, columns, p.source.Revision())
}
func (p *Properties) columns() values.Columns {
	out := []values.Property{}
	fields, _ := p.schema.Property("fields").([]any)
	for _, raw := range fields {
		if field, ok := raw.(map[string]any); ok {
			out = append(out, values.NewStoredProperty(text(field["name"]), text(field["label"]), text(field["type"]), text(field["storageRole"]), text(field["storageKey"]), field["default"]))
		}
	}
	p.source.Columns().Each(func(property values.Property) bool { out = append(out, property); return true })
	return values.NewColumns(out)
}
func (p *Properties) record(id values.RowID, columns values.Columns) values.Record {
	properties := []values.Property{}
	columns.Each(func(property values.Property) bool {
		value := property.Value()
		if property.StorageRole() == "identity" && property.StorageKey() == "id" {
			value = id.String()
		}
		if property.StorageRole() == "source" && property.StorageKey() == "path" {
			value = p.path
		}
		if property.StorageRole() == "cell" {
			cell, _ := p.source.Cell(id, values.NewColumnID(property.ID()))
			value = cell.Text()
		}
		properties = append(properties, property.Bind(value))
		return true
	})
	return values.NewRecord(values.NewRef(p.schema.ID(), fmt.Sprint(id.String())), properties)
}
