package tables

import (
	"fmt"
	"ofam.dev/o-csv/subsystems/values"
)

type Selection struct {
	projection *Projection
	location   values.Location
}

func NewSelection(projection *Projection, location values.Location) *Selection {
	return &Selection{projection: projection, location: location}
}
func (s *Selection) Resolve() (*Selection, error) {
	if s.projection.Empty() {
		return s, nil
	}
	if _, ok := s.projection.Columns().ByID(s.location.Column()); !ok {
		return nil, fmt.Errorf("unknown selected column")
	}
	if s.index() < 0 {
		s.First()
	}
	return s, nil
}
func (s *Selection) index() int { return s.projection.RowIndex(s.location.Row()) }
func (s *Selection) move(index int) bool {
	id, ok := s.projection.RowAt(index)
	if !ok {
		return false
	}
	next := values.NewLocation(id, s.location.Column())
	changed := next != s.location
	s.location = next
	return changed
}
func (s *Selection) Next() bool  { return s.move(s.index() + 1) }
func (s *Selection) Prev() bool  { return s.move(s.index() - 1) }
func (s *Selection) First() bool { return s.move(0) }
func (s *Selection) Last() bool  { return s.move(s.projection.ItemCount() - 1) }
func (s *Selection) AtTop() bool { return s.Empty() || s.index() <= 0 }
func (s *Selection) AtBottom() bool {
	return s.Empty() || s.index() >= s.projection.ItemCount()-1
}
func (s *Selection) Location() values.Location { return s.location }
func (s *Selection) Empty() bool               { return s.projection.Empty() }
