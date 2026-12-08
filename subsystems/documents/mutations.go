package documents

import (
	"fmt"
	"ofam.dev/o-csv/subsystems/values"
	"reflect"
)

func (b *Buffer) ReplaceCell(location values.Location, text string) (bool, error) {
	record, ok := b.data.Record(location.Row())
	if !ok {
		return false, fmt.Errorf("unknown row")
	}
	property, ok := record.Property(location.Column().String())
	if !ok {
		return false, fmt.Errorf("unknown property")
	}
	if reflect.DeepEqual(property.Value(), text) {
		return false, nil
	}
	next := property.Bind(text)
	_, err := b.Apply(values.NewChange([]values.Property{property}, []values.Property{next}, []values.Ref{record.Ref()}, b.Revision(), b.NextRevision()))
	return err == nil, err
}
func (b *Buffer) ReplaceRow(id values.RowID, cells []string) (bool, error) {
	record, ok := b.data.Record(id)
	if !ok {
		return false, fmt.Errorf("unknown row")
	}
	properties := []values.Property{}
	index := 0
	b.data.Columns().Each(func(p values.Property) bool {
		text := ""
		if index < len(cells) {
			text = cells[index]
		}
		properties = append(properties, p.Bind(text))
		index++
		return true
	})
	next := record.Rewrite(properties)
	if reflect.DeepEqual(record.Properties(), next.Properties()) {
		return false, nil
	}
	return b.replaceRecord(&record, &next, b.data.Rows().Index(id))
}
func (b *Buffer) InsertBlank(position int) (values.RowID, error) {
	id := b.allocateID()
	properties := []values.Property{}
	b.data.Columns().Each(func(p values.Property) bool {
		value := p.Value()
		if p.StorageRole() == "cell" {
			value = ""
		}
		if p.StorageRole() == "identity" && p.StorageKey() == "id" {
			value = id.String()
		}
		properties = append(properties, p.Bind(value))
		return true
	})
	record := values.NewRecord(values.NewRef("", id.String()), properties)
	_, err := b.replaceRecord(nil, &record, position)
	return id, err
}
func (b *Buffer) allocateID() values.RowID {
	for {
		id := values.NewRowID(fmt.Sprint(b.nextID))
		b.nextID++
		if _, ok := b.data.Record(id); !ok {
			return id
		}
	}
}
func (b *Buffer) Delete(id values.RowID) (bool, error) {
	record, ok := b.data.Record(id)
	if !ok {
		return false, nil
	}
	return b.replaceRecord(&record, nil, b.data.Rows().Index(id))
}
func (b *Buffer) replaceRecord(before, after *values.Record, position int) (bool, error) {
	change := values.NewRecordChange([]values.RowChange{values.NewRowChange(before, after, position)}, b.Revision(), b.NextRevision())
	_, err := b.Apply(change)
	return err == nil, err
}
