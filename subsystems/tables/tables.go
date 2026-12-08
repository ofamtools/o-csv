package tables

import "ofam.dev/o-csv/subsystems/values"

type Tables struct{}

func New() *Tables { return &Tables{} }
func (t *Tables) Project(page values.DataPage) *Projection {
	return NewProjection(page)
}
func (t *Tables) Locate(projection *Projection, location values.Location) (*Selection, error) {
	return NewSelection(projection, location).Resolve()
}
func Project(page values.DataPage) *Projection {
	return NewProjection(page)
}
func Locate(projection *Projection, location values.Location) (*Selection, error) {
	return NewSelection(projection, location).Resolve()
}
