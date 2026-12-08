package values

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
)

// Definitions owns a complete, ordered publication of universal records.
type Definitions struct {
	records map[string]Definition
	order   []string
}

func NewDefinitions(records map[string]Definition) Definitions {
	d := Definitions{records: map[string]Definition{}}
	keys := make([]string, 0, len(records))
	for key := range records {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		_ = d.Register(records[key])
	}
	return d
}
func definitionKey(kind, id string) string { return kind + "\x00" + id }
func (d *Definitions) Register(record Definition) error {
	if err := record.Validate(); err != nil {
		return err
	}
	key := definitionKey(record.Kind(), record.ID())
	if previous, ok := d.records[key]; ok {
		record = previous.Change(record.Properties())
	} else {
		d.order = append(d.order, key)
	}
	d.records[key] = NewDefinition(record.Ref(), record.Properties())
	return nil
}
func (d *Definitions) Get(kind, id string) (Definition, bool) {
	record, ok := d.records[definitionKey(kind, id)]
	return record, ok
}
func (d *Definitions) Each(visit func(Definition) bool) {
	for _, key := range d.order {
		if !visit(d.records[key]) {
			return
		}
	}
}
func (d *Definitions) Records(kind string) []Definition {
	result := []Definition{}
	d.Each(func(record Definition) bool {
		if kind == "" || record.Kind() == kind {
			result = append(result, record)
		}
		return true
	})
	return result
}
func (d *Definitions) Clone() Definitions {
	result := NewDefinitions(nil)
	d.Each(func(record Definition) bool { _ = result.Register(record); return true })
	return result
}
func (d *Definitions) Merge(data []byte) error {
	var records []json.RawMessage
	if err := json.Unmarshal(data, &records); err != nil {
		return err
	}
	var errs []error
	for _, raw := range records {
		record, err := DecodeDefinition(raw)
		if err == nil {
			err = d.Register(record)
		}
		if err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}
func (d *Definitions) Encode() ([]byte, error) {
	records := []json.RawMessage{}
	var result error
	d.Each(func(record Definition) bool {
		data, err := record.Encode()
		if err != nil {
			result = errors.Join(result, err)
			return true
		}
		records = append(records, data)
		return true
	})
	if result != nil {
		return nil, result
	}
	return json.MarshalIndent(records, "", "  ")
}
func (d *Definitions) Apply(change Change) error {
	candidate := d.Clone()
	for _, ref := range change.Refs() {
		if err := candidate.applyRecord(ref, change.Forward()); err != nil {
			return err
		}
	}
	d.records = candidate.recordMap()
	d.order = candidate.recordOrder()
	return nil
}
func (d *Definitions) recordMap() map[string]Definition { return d.records }
func (d *Definitions) recordOrder() []string            { return d.order }
func (d *Definitions) applyRecord(ref Ref, properties []Property) error {
	previous, ok := d.Get(ref.Kind(), ref.ID())
	if !ok {
		return fmt.Errorf("definition %s:%s not found", ref.Kind(), ref.ID())
	}
	next := previous.Change(properties)
	if err := next.Validate(); err != nil {
		return err
	}
	oldKey, newKey := definitionKey(ref.Kind(), ref.ID()), definitionKey(next.Kind(), next.ID())
	if oldKey != newKey {
		if _, exists := d.records[newKey]; exists {
			return fmt.Errorf("definition %s:%s already exists", next.Kind(), next.ID())
		}
		delete(d.records, oldKey)
		for i, key := range d.order {
			if key == oldKey {
				d.order[i] = newKey
			}
		}
	}
	d.records[newKey] = next
	return nil
}

func (d *Definitions) Page(scope Scope) Page {
	for _, id := range scope.Frames() {
		if definition, ok := d.Get("page", id); ok {
			return NewPage(definition, definition.Properties())
		}
	}
	return Page{}
}
