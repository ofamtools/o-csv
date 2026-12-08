package values

type Revision struct{ value uint64 }

func NewRevision(value uint64) Revision      { return Revision{value: value} }
func (r Revision) Number() uint64            { return r.value }
func (r Revision) Equal(other Revision) bool { return r.value == other.Number() }
