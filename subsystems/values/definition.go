package values

import (
	"encoding/json"
	"fmt"
	"sort"
)

// Definition is one inspectable catalog record. All returned values are detached.
type Definition struct {
	ref        Ref
	properties []Property
}

func NewDefinition(ref Ref, properties []Property) Definition {
	return Definition{ref: ref, properties: cloneProperties(properties)}
}
func (d Definition) Kind() string { return d.Ref().Kind() }
func (d Definition) ID() string   { return d.Ref().ID() }
func (d Definition) Ref() Ref     { return NewRecord(d.ref, d.properties).Ref() }
func (d Definition) Property(name string) any {
	for _, p := range d.properties {
		if p.ID() == name {
			return p.Value()
		}
	}
	return nil
}
func (d Definition) Properties() []Property      { return cloneProperties(d.properties) }
func (d Definition) PropertyMap() map[string]any { return PropertiesToMap(d.properties) }
func (d Definition) Encode() ([]byte, error) {
	return json.Marshal(map[string]any{"kind": d.Kind(), "id": d.ID(), "properties": d.PropertyMap(), "metadata": d.Metadata()})
}
func (d Definition) Validate() error {
	if d.Kind() == "" || d.ID() == "" {
		return fmt.Errorf("definition requires kind and id")
	}
	return nil
}
func (d Definition) Change(properties []Property) Definition {
	record := NewRecord(d.Ref(), d.Properties()).Rewrite(properties)
	return NewDefinition(record.Ref(), record.Properties())
}
func DecodeDefinition(data []byte) (Definition, error) {
	var object map[string]json.RawMessage
	if err := json.Unmarshal(data, &object); err != nil {
		return Definition{}, err
	}
	var kind, id string
	var properties map[string]any
	if err := json.Unmarshal(object["kind"], &kind); err != nil {
		return Definition{}, err
	}
	if err := json.Unmarshal(object["id"], &id); err != nil {
		return Definition{}, err
	}
	if err := json.Unmarshal(object["properties"], &properties); err != nil {
		return Definition{}, err
	}
	props := PropertiesFromMap(properties)
	var metadata []map[string]any
	if raw, ok := object["metadata"]; ok {
		if err := json.Unmarshal(raw, &metadata); err != nil {
			return Definition{}, err
		}
	}
	ref := NewRef(kind, id)
	props = materializeDefinitionProperties(ref, props, metadata)
	d := NewDefinition(ref, props)
	return d, d.Validate()
}

// PropertiesFromMap normalizes native transport properties without interpreting their origin.
func PropertiesFromMap(in map[string]any) []Property {
	keys := make([]string, 0, len(in))
	for key := range in {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	result := make([]Property, 0, len(in))
	for _, key := range keys {
		result = append(result, NewProperty(key, key, "value", in[key]))
	}
	return result
}
func PropertiesToMap(in []Property) map[string]any {
	result := map[string]any{}
	for _, property := range in {
		result[property.ID()] = property.Value()
	}
	return result
}

func (d Definition) Metadata() []map[string]any {
	result := []map[string]any{}
	for _, p := range d.properties {
		if p.StorageRole() == "" {
			continue
		}
		result = append(result, map[string]any{"name": p.ID(), "label": p.Label(), "type": p.Kind(), "storageRole": p.StorageRole(), "storageKey": p.StorageKey()})
	}
	return result
}
func materializeDefinitionProperties(ref Ref, properties []Property, schemas []map[string]any) []Property {
	record := NewRecord(ref, properties)
	for _, schema := range schemas {
		name, _ := schema["name"].(string)
		label, _ := schema["label"].(string)
		kind, _ := schema["type"].(string)
		role, _ := schema["storageRole"].(string)
		key, _ := schema["storageKey"].(string)
		value := schema["default"]
		if property, ok := record.Property(name); ok {
			value = property.Value()
		}
		if role == "identity" {
			switch key {
			case "id":
				value = ref.ID()
			case "kind":
				value = ref.Kind()
			}
		}
		properties = installDefinitionProperty(properties, NewStoredProperty(name, label, kind, role, key, value))
	}
	return properties
}

func installDefinitionProperty(properties []Property, value Property) []Property {
	for i, p := range properties {
		if p.ID() == value.ID() {
			properties[i] = value
			return properties
		}
	}
	return append(properties, value)
}
