package catalog

import "ofam.dev/o-csv/subsystems/values"

// Bindings retains native keymap definitions; interpretation stays upstream.
type Bindings struct{ definitions values.Definitions }

func NewBindings(definitions values.Definitions) *Bindings {
	return &Bindings{definitions: definitions.Clone()}
}
func (b *Bindings) Definitions() values.Definitions          { return b.definitions.Clone() }
func (b *Bindings) Help(context values.Scope) values.Page    { return b.page("help", context) }
func (b *Bindings) Palette(context values.Scope) values.Page { return b.page("palette", context) }
func (b *Bindings) page(id string, context values.Scope) values.Page {
	definition, _ := b.definitions.Get("page", id)
	return values.NewPage(definition, definition.Properties())
}
