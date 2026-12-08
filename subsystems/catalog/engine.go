package catalog

import (
	"errors"
	"fmt"
	"ofam.dev/o-csv/ext/config"
	"ofam.dev/o-csv/subsystems/values"
	"sync"
)

type engine struct {
	mu          sync.Mutex
	driver      *config.Driver
	source      values.Source
	definitions *Definitions
}

func newEngine() *engine {
	e := &engine{driver: config.New()}
	e.definitions = NewDefinitions(e.persist)
	return e
}
func (e *engine) Load(source values.Source) (*Definitions, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	data, err := e.driver.Read(source)
	if err != nil {
		return e.definitions, err
	}
	candidate := NewDefinitions()
	var errs []error
	for _, part := range data {
		if err := candidate.Merge(part); err != nil {
			errs = append(errs, err)
		}
	}
	e.definitions.Publish(candidate.Snapshot())
	e.definitions.Report(errors.Join(errs...))
	e.source = source
	return e.definitions, errors.Join(errs...)
}
func (e *engine) Resolve(intent values.Intent) values.Result {
	adapter, ok := e.definitions.Adapters().ByKey(intent.Verb())
	if !ok {
		return failed("catalog.adapter", fmt.Errorf("unknown adapter %q", intent.Verb()))
	}
	return adapter.Invoke(intent)
}
func (e *engine) Reload() (*Definitions, error) {
	e.mu.Lock()
	source := e.source
	e.mu.Unlock()
	return e.Load(source)
}
func (e *engine) persist(change values.Change) values.Result {
	e.mu.Lock()
	defer e.mu.Unlock()
	candidate := e.definitions.Snapshot()
	if err := candidate.Apply(change); err != nil {
		return failed("catalog.persist", err)
	}
	data, err := candidate.Encode()
	if err != nil {
		return failed("catalog.persist", err)
	}
	if err = e.driver.Write(e.source, data); err != nil {
		return failed("catalog.persist", err)
	}
	e.definitions.Publish(candidate)
	return values.NewResult([]values.Property{values.NewProperty("revision", "Revision", "number", e.definitions.Revision().Number())}, nil)
}

func failed(code string, err error) values.Result {
	return values.NewResult(nil, []values.Diagnostic{values.NewDiagnostic(code, err.Error())})
}
