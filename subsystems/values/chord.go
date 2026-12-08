package values

type Chord struct{ keys []string }

func NewChord(keys []string) Chord { return Chord{keys: append([]string(nil), keys...)} }
func (c Chord) Keys() []string     { return append([]string(nil), c.keys...) }
