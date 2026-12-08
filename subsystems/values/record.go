package values

import "fmt"

type Record struct {
	ref        Ref
	properties []Property
}

func NewRecord(ref Ref, properties []Property) Record {
	return Record{ref: ref, properties: cloneProperties(properties)}
}
func (r Record) Ref() Ref {
	kind, id := r.ref.Kind(), r.ref.ID()
	for _, p := range r.properties {
		if p.StorageRole() != "identity" {
			continue
		}
		switch p.StorageKey() {
		case "id":
			id = fmt.Sprint(p.Value())
		case "kind":
			kind = fmt.Sprint(p.Value())
		}
	}
	return NewRef(kind, id)
}
func (r Record) Properties() []Property { return cloneProperties(r.properties) }
func (r Record) Property(id string) (Property, bool) {
	for _, p := range r.properties {
		if p.ID() == id {
			return p, true
		}
	}
	return Property{}, false
}
func (r Record) Rewrite(properties []Property) Record {
	out := r.Properties()
	for _, p := range properties {
		out = replaceProperty(out, p)
	}
	return NewRecord(r.ref, out)
}
func replaceProperty(properties []Property, value Property) []Property {
	for i, p := range properties {
		if p.ID() == value.ID() {
			properties[i] = p.Bind(value.Value())
			return properties
		}
	}
	return append(properties, value)
}
