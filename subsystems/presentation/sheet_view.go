package presentation

import (
	"fmt"
	"ofam.dev/o-csv/subsystems/values"
	"ofam.dev/ochazuke/ui"
)

type SheetView struct {
	frame       values.Frame
	definitions values.Definitions
}

func NewSheetView(frame values.Frame, definitions values.Definitions) *SheetView {
	return &SheetView{frame: frame, definitions: definitions}
}
func (s *SheetView) Nodes() ([]ui.ViewNode, error) {
	page, ok := s.definitions.Get("page", "sheet")
	if !ok {
		return nil, fmt.Errorf("catalog page sheet is missing")
	}
	return NewOverlay(values.NewPage(page, nil), s.frame).Nodes()
}
func (s *SheetView) Trail() []ui.Crumb { return trail(s.frame) }
