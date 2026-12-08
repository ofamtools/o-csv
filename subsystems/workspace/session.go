package workspace

import (
	"fmt"
	"ofam.dev/o-csv/subsystems/values"
	"path/filepath"
)

type Session struct {
	buffer       values.Buffer
	pair         *LocationPair
	runtime      runtimePort
	definitions  values.Definitions
	records      values.DefinitionStore
	adapters     values.AdapterRegistry
	evaluate     values.QueryExecutor
	query        map[string]any
	page         values.DataPage
	status       string
	column       int
	row          int
	transfer     *Transfer
	edit         *EditSession
	settings     map[string]any
	closePending bool
	save         values.BufferSaver
	open         values.BufferOpener
	factory      values.BufferFactory
}

func NewSession(buffer values.Buffer, definitions values.Definitions, records values.DefinitionStore, adapters values.AdapterRegistry, evaluate values.QueryExecutor) *Session {
	return &Session{buffer: buffer, definitions: definitions, records: records, adapters: adapters, evaluate: evaluate, pair: NewLocationPair(values.Location{}), query: map[string]any{}, transfer: NewTransfer(), settings: map[string]any{}}
}
func (s *Session) Connect(runtime runtimePort, open values.BufferOpener, save values.BufferSaver, factory values.BufferFactory) error {
	s.runtime = runtime
	s.open = open
	s.save = save
	s.factory = factory
	return s.refresh()
}
func (s *Session) Apply(value values.Intent) values.Result {
	if value.Verb() != "app.close" {
		s.closePending = false
	}
	operation, ok := s.Operations()[value.Verb()]
	if !ok {
		return failure(fmt.Errorf("unknown operation %q", value.Verb()))
	}
	result := operation(value)
	if err := result.Error(); err != nil {
		s.status = err.Error()
	}
	if err := s.refresh(); err != nil {
		s.status = err.Error()
		return failure(err)
	}
	return result
}
func (s *Session) refresh() error {
	plan, err := NewQueryPlan(s.buffer.Snapshot(), definition("query", "active", s.query), s.adapters, s.records.Snapshot()).Plan()
	if err != nil {
		return err
	}
	page, err := s.evaluate(s.buffer.Snapshot(), plan)
	if err != nil {
		s.page = values.NewDataPage(s.buffer.Snapshot(), values.NewRowSequence(nil), nil, 0, s.buffer.Snapshot().ItemCount())
		return err
	}
	s.page = page
	s.row = max(0, min(s.row, page.ItemCount()-1))
	s.column = max(0, min(s.column, page.Columns().ItemCount()-1))
	row, _ := page.Rows().At(s.row)
	column, _ := page.Columns().At(s.column)
	s.pair.Follow(values.NewLocation(row, values.NewColumnID(column.ID())))
	return nil
}
func (s *Session) Frame() values.Frame {
	location := s.pair.Locations().Row()
	properties := []values.Property{}
	if record, ok := s.buffer.Record(location.Row()); ok {
		properties = record.Properties()
	}
	if s.edit != nil {
		properties = s.edit.Properties()
	}
	return values.NewViewFrame(s.buffer.Snapshot(), s.page, location, properties, definition("view", "active", s.viewProperties()))
}
func (s *Session) viewProperties() map[string]any {
	return map[string]any{"name": s.buffer.Source().Path(), "rowIndex": s.row, "columnIndex": s.column, "status": map[string]any{"text": s.statusLine()}, "filter": map[string]any{"value": text(s.query["search"])}, "help": map[string]any{"text": s.Help()}, "palette": map[string]any{"query": text(s.query["palette"]), "items": s.Palette(), "filtering": true}, "settings": s.Settings()}
}
func (s *Session) statusLine() string {
	total := s.buffer.Snapshot().ItemCount()
	matched := s.page.ItemCount()
	cols := s.page.Columns().ItemCount()
	state := ""
	if s.buffer.Dirty() {
		state = " · dirty"
	}
	msg := ""
	if s.status != "" {
		msg = " · " + s.status
	}
	name := s.buffer.Source().Path()
	if base := filepath.Base(name); base != "" && base != "." {
		name = base
	}
	return fmt.Sprintf("o-csv · %s · %d/%d rows · row %d/%d · col %d/%d%s%s", name, matched, total, min(s.row+1, matched), matched, min(s.column+1, cols), cols, state, msg)
}
func (s *Session) Open(page values.Page) error    { return s.runtime.Open(page) }
func (s *Session) Close() error                   { return s.runtime.Close() }
func (s *Session) HasOverlay() bool               { return s.runtime.HasOverlay() }
func (s *Session) Overlay() string                { return s.runtime.Overlay() }
func (s *Session) RenderANSI() string             { return s.runtime.RenderANSI() }
func (s *Session) SendKey(key string) error       { return s.runtime.SendKey(key) }
func (s *Session) Resize(width, height int) error { return s.runtime.Resize(width, height) }
func (s *Session) Quitting() bool                 { return s.runtime.Quitting() }
func (s *Session) Source() values.Source          { return s.buffer.Source() }
func (s *Session) Dirty() bool                    { return s.buffer.Dirty() }
func (s *Session) Focus() string                  { return s.runtime.Focus() }
func (s *Session) Mode() string                   { return s.runtime.Mode() }
func (s *Session) Locations() values.Locations    { return s.pair.Locations() }
func (s *Session) Register() string               { return s.transfer.Register() }
func (s *Session) Buffer() values.Buffer          { return s.buffer }
func (s *Session) Query(properties map[string]any) (values.DataPage, error) {
	plan, err := NewQueryPlan(s.buffer.Snapshot(), definition("query", "active", properties), s.adapters, s.records.Snapshot()).Plan()
	if err != nil {
		return values.DataPage{}, err
	}
	return s.evaluate(s.buffer.Snapshot(), plan)
}
func (s *Session) Setting(key string) any {
	if value, ok := s.settings[key]; ok {
		return value
	}
	record, _ := s.definitions.Get("setting", key)
	return record.Property("value")
}
func (s *Session) Settings() map[string]any {
	out := map[string]any{}
	for _, record := range s.definitions.Records("setting") {
		out[record.ID()] = s.Setting(record.ID())
	}
	return out
}
func (s *Session) Attach(runtime runtimePort) { s.runtime = runtime }
