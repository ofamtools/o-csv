package values

type Property struct {
	id, label, kind         string
	storageRole, storageKey string
	value                   any
}

func NewProperty(id, label, kind string, value any) Property {
	return Property{id: id, label: label, kind: kind, value: cloneJSON(value)}
}
func (p Property) ID() string    { return p.id }
func (p Property) Label() string { return p.label }
func (p Property) Kind() string  { return p.kind }
func (p Property) Value() any    { return cloneJSON(p.value) }

// NewStoredProperty binds a schema property to a declarative storage role.
func NewStoredProperty(id, label, kind, role, key string, value any) Property {
	return Property{id: id, label: label, kind: kind, storageRole: role, storageKey: key, value: cloneJSON(value)}
}
func (p Property) StorageRole() string     { return p.storageRole }
func (p Property) StorageKey() string      { return p.storageKey }
func (p Property) Bind(value any) Property { p.value = cloneJSON(value); return p }
