package values

import (
	"fmt"
	"strconv"
	"strings"
)

type Columns struct{ properties []Property }

func NewColumns(properties []Property) Columns {
	return Columns{properties: cloneProperties(properties)}
}
func (c Columns) Each(visit func(Property) bool) {
	for _, p := range c.properties {
		if !visit(p) {
			return
		}
	}
}
func (c Columns) ItemCount() int { return len(c.properties) }
func (c Columns) At(index int) (Property, bool) {
	if index < 0 || index >= len(c.properties) {
		return Property{}, false
	}
	return c.properties[index], true
}
func (c Columns) Resolve(name string) (ColumnID, error) {
	for _, p := range c.properties {
		if p.ID() == name || p.Label() == name {
			return NewColumnID(p.ID()), nil
		}
	}
	for _, p := range c.properties {
		if strings.EqualFold(p.Label(), name) {
			return NewColumnID(p.ID()), nil
		}
	}
	return c.resolveOrdinal(name)
}
func (c Columns) resolveOrdinal(name string) (ColumnID, error) {
	for i, p := range c.properties {
		if strings.EqualFold(ColumnLetter(i), name) {
			return NewColumnID(p.ID()), nil
		}
	}
	if i, err := strconv.Atoi(name); err == nil {
		if p, ok := c.At(i - 1); ok {
			return NewColumnID(p.ID()), nil
		}
	}
	return ColumnID{}, fmt.Errorf("unknown column %q", name)
}
func (c Columns) ByID(id ColumnID) (Property, bool) {
	for _, p := range c.properties {
		if p.ID() == id.String() {
			return p, true
		}
	}
	return Property{}, false
}
func ColumnLetter(index int) string {
	out := ""
	for index >= 0 {
		out = string(rune('A'+index%26)) + out
		index = index/26 - 1
	}
	return out
}

// Bind projects input values through the existing schema descriptors.
func (c Columns) Bind(properties []Property) []Property {
	out := make([]Property, len(properties))
	for i, p := range properties {
		schema, ok := c.ByID(NewColumnID(p.ID()))
		if ok {
			p = schema.Bind(p.Value())
		}
		out[i] = p
	}
	return out
}
