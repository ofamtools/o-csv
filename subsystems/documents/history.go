package documents

import "ofam.dev/o-csv/subsystems/values"

type History struct {
	changes []values.Change
	cursor  int
}

func NewHistory() *History { return &History{} }
func (h *History) Commit(change values.Change) {
	h.changes = append(h.changes[:h.cursor:h.cursor], change)
	h.cursor++
}
func (h *History) CanUndo() bool { return h.cursor > 0 }
func (h *History) CanRedo() bool { return h.cursor < len(h.changes) }
func (h *History) Empty() bool   { return len(h.changes) == 0 }
func (h *History) Previous() (values.Change, bool) {
	if !h.CanUndo() {
		return values.Change{}, false
	}
	return h.changes[h.cursor-1], true
}
func (h *History) Next() (values.Change, bool) {
	if !h.CanRedo() {
		return values.Change{}, false
	}
	return h.changes[h.cursor], true
}
func (h *History) Undo() (values.Change, bool) {
	c, ok := h.Previous()
	if ok {
		h.cursor--
	}
	return c, ok
}
func (h *History) Redo() (values.Change, bool) {
	c, ok := h.Next()
	if ok {
		h.cursor++
	}
	return c, ok
}
