package values

// Page carries sealed declarative nodes, interpreted only by presentation.
type Page struct {
	definition Definition
	nodes      []Property
}

func NewPage(definition Definition, nodes []Property) Page {
	return Page{definition: definition, nodes: cloneProperties(nodes)}
}
func (p Page) Definition() Definition { return p.definition }
func (p Page) Nodes() []Property      { return cloneProperties(p.nodes) }
func (p Page) Empty() bool            { return len(p.nodes) == 0 }
