package values

type Scope struct{ frames []string }

func NewScope(frames []string) Scope { return Scope{frames: append([]string(nil), frames...)} }
func (s Scope) Frames() []string     { return append([]string(nil), s.frames...) }
