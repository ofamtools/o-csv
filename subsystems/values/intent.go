package values

// Intent carries an atomic adapter and ordinary argument properties.
type Intent struct {
	adapter    string
	properties []Property
}

func NewIntent(adapter string, properties []Property) Intent {
	return Intent{adapter: adapter, properties: cloneProperties(properties)}
}
func (i Intent) Adapter() string        { return i.adapter }
func (i Intent) Properties() []Property { return cloneProperties(i.properties) }
func (i Intent) Verb() string           { return i.adapter }
func (i Intent) Args() map[string]any   { return PropertiesToMap(i.properties) }
func (i Intent) Arg(name string) any {
	for _, p := range i.properties {
		if p.ID() == name {
			return p.Value()
		}
	}
	return nil
}
