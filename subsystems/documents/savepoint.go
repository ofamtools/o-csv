package documents

import "ofam.dev/o-csv/subsystems/values"

type Savepoint struct{ saved values.Revision }

func NewSavepoint(revision values.Revision) *Savepoint     { return &Savepoint{saved: revision} }
func (s *Savepoint) Accept(revision values.Revision) error { s.saved = revision; return nil }
func (s *Savepoint) Matches(revision values.Revision) bool { return s.saved.Equal(revision) }
func (s *Savepoint) Revision() values.Revision             { return s.saved }
