package catalog

import (
	"encoding/json"
	"ofam.dev/o-csv/subsystems/values"
	"sync"
)

type Definitions struct {
	mu          sync.RWMutex
	records     values.Definitions
	revision    uint64
	diagnostics []values.Diagnostic
	adapters    *Adapters
	persist     func(values.Change) values.Result
}

func NewDefinitions(persist ...func(values.Change) values.Result) *Definitions {
	d := &Definitions{records: values.NewDefinitions(nil)}
	if len(persist) > 0 {
		d.persist = persist[0]
	}
	d.adapters = NewAdapters(d)
	return d
}
func (d *Definitions) Merge(data []byte) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	err := d.records.Merge(data)
	if err != nil {
		d.diagnostics = append(d.diagnostics, values.NewDiagnostic("catalog.definition", err.Error()))
	}
	d.revision++
	return err
}
func (d *Definitions) Snapshot() values.Definitions {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.records.Clone()
}
func (d *Definitions) Revision() values.Revision {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return values.NewRevision(d.revision)
}
func (d *Definitions) Diagnostics() []values.Diagnostic {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return append([]values.Diagnostic(nil), d.diagnostics...)
}
func (d *Definitions) Register(record values.Definition) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := d.records.Register(record); err != nil {
		return err
	}
	d.revision++
	return nil
}
func (d *Definitions) Apply(change values.Change) error {
	if d.persist != nil {
		return d.persist(change).Error()
	}
	candidate := d.Snapshot()
	if err := candidate.Apply(change); err != nil {
		return err
	}
	d.Publish(candidate)
	return nil
}
func (d *Definitions) Publish(candidate values.Definitions) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.records = candidate.Clone()
	d.revision++
}
func (d *Definitions) Records(kind string) []values.Definition {
	snapshot := d.Snapshot()
	return snapshot.Records(kind)
}
func (d *Definitions) Get(kind, id string) (values.Definition, bool) {
	snapshot := d.Snapshot()
	return snapshot.Get(kind, id)
}
func (d *Definitions) Adapters() *Adapters { return d.adapters }

// JSON projects one record kind into the native library's data representation.
func (d *Definitions) JSON(kind string) ([]byte, error) {
	records := []map[string]any{}
	for _, record := range d.Records(kind) {
		records = append(records, record.PropertyMap())
	}
	return json.Marshal(records)
}
func (d *Definitions) Settings() map[string]any {
	result := map[string]any{}
	for _, record := range d.Records("setting") {
		result[record.ID()] = record.Property("value")
	}
	return result
}
func (d *Definitions) Theme() ([]byte, error) { return json.Marshal(d.ThemeProperties()) }
func (d *Definitions) ThemeProperties() map[string]any {
	result := map[string]any{}
	for _, record := range d.Records("theme") {
		for key, value := range record.PropertyMap() {
			result[key] = value
		}
	}
	return result
}

func (d *Definitions) Report(err error) {
	if err == nil {
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.diagnostics = append(d.diagnostics, values.NewDiagnostic("catalog.definition", err.Error()))
}
