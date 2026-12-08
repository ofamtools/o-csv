package presentation

import (
	"ofam.dev/o-csv/subsystems/values"
	"ofam.dev/ochazuke/ui"
)

type Detail struct {
	frame values.Frame
	page  values.Page
}

func NewDetail(frame values.Frame, page values.Page) *Detail {
	return &Detail{frame: frame, page: page}
}
func (d *Detail) Nodes() ([]ui.ViewNode, error) { return NewOverlay(d.page, d.frame).Nodes() }
func (d *Detail) Empty() bool                   { return d.frame.Empty() }
