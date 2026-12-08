package presentation

import (
	"ofam.dev/o-csv/subsystems/values"
	"ofam.dev/ochazuke/ui"
)

type Presentation struct{}

func New() *Presentation { return &Presentation{} }
func (p *Presentation) Project(frame values.Frame, definitions values.Definitions) ([]ui.ViewNode, error) {
	return NewSheetView(frame, definitions).Nodes()
}
func (p *Presentation) Compose(page values.Page, frame values.Frame) ([]ui.ViewNode, error) {
	return NewOverlay(page, frame).Nodes()
}
func Project(frame values.Frame, definitions values.Definitions) ([]ui.ViewNode, error) {
	return NewSheetView(frame, definitions).Nodes()
}
func Compose(page values.Page, frame values.Frame) ([]ui.ViewNode, error) {
	return NewOverlay(page, frame).Nodes()
}
