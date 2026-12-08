package values

type Script struct{ steps []Intent }

func NewScript(steps []Intent) Script { return Script{steps: append([]Intent(nil), steps...)} }
func (s Script) Each(visit func(Intent) bool) {
	for _, step := range s.steps {
		if !visit(step) {
			return
		}
	}
}
func (s Script) Empty() bool { return len(s.steps) == 0 }
