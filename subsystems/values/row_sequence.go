package values

type RowSequence struct {
	ids        []RowID
	start, end int
}

func NewRowSequence(ids []RowID) RowSequence {
	return RowSequence{ids: cloneValues(ids), end: len(ids)}
}
func (s RowSequence) Each(visit func(RowID) bool) {
	for _, id := range s.ids[s.start:s.end] {
		if !visit(id) {
			return
		}
	}
}
func (s RowSequence) ItemCount() int { return s.end - s.start }
func (s RowSequence) At(index int) (RowID, bool) {
	if index < 0 || index >= s.ItemCount() {
		return RowID{}, false
	}
	return s.ids[s.start+index], true
}
func (s RowSequence) Window(offset, capacity int) RowSequence {
	start := s.start + min(max(offset, 0), s.ItemCount())
	end := s.end
	if capacity > 0 {
		end = min(end, start+capacity)
	}
	return RowSequence{ids: s.ids, start: start, end: end}
}
func (s RowSequence) Index(id RowID) int {
	for i := s.start; i < s.end; i++ {
		if s.ids[i] == id {
			return i - s.start
		}
	}
	return -1
}
