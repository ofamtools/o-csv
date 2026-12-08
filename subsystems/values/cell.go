package values

type Cell struct{ text string }

func NewCell(text string) Cell { return Cell{text: text} }
func (c Cell) Text() string    { return c.text }
