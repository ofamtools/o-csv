package workspace

import "ofam.dev/o-csv/subsystems/values"

type EditSession struct {
	before     values.Record
	properties []values.Property
	active     int
}

func NewEditSession(record values.Record, index int) *EditSession {
	return &EditSession{before: record, properties: record.Properties(), active: index}
}
func (e *EditSession) Properties() []values.Property {
	return append([]values.Property(nil), e.properties...)
}
func (e *EditSession) Focus(index int) { e.active = max(0, min(index, len(e.properties)-1)) }
func (e *EditSession) Replace(text string) {
	if len(e.properties) > 0 {
		e.properties[e.active] = e.properties[e.active].Bind(text)
	}
}
func (e *EditSession) Text() string {
	if len(e.properties) == 0 {
		return ""
	}
	return text(e.properties[e.active].Value())
}
func (e *EditSession) Change(before, after values.Revision) values.Change {
	return values.NewChange(e.before.Properties(), e.properties, []values.Ref{e.before.Ref()}, before, after)
}
