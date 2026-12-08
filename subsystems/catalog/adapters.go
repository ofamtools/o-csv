package catalog

import (
	"fmt"
	"ofam.dev/o-csv/subsystems/values"
	"sort"
	"sync"
)

// Adapters binds every origin's inspectable definition to the same callable registry.
type Adapters struct {
	mu          sync.RWMutex
	byKey       map[string]values.Adapter
	definitions *Definitions
}

func NewAdapters(definitions *Definitions) *Adapters {
	return &Adapters{byKey: map[string]values.Adapter{}, definitions: definitions}
}
func (a *Adapters) Register(definition values.Definition, adapter values.Adapter) error {
	key, _ := definition.Property("implementation").(string)
	if key == "" {
		return fmt.Errorf("adapter requires an implementation property")
	}
	if err := a.definitions.Register(definition); err != nil {
		return err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.byKey[key] = adapter
	return nil
}
func (a *Adapters) ByKey(key string) (values.Adapter, bool) {
	definition, ok := a.definitions.Get("adapter", key)
	if !ok {
		return values.Adapter{}, false
	}
	implementation, _ := definition.Property("implementation").(string)
	a.mu.RLock()
	defer a.mu.RUnlock()
	adapter, ok := a.byKey[implementation]
	return adapter, ok
}
func (a *Adapters) Remove(key string) bool {
	definition, ok := a.definitions.Get("adapter", key)
	if !ok {
		return false
	}
	implementation, _ := definition.Property("implementation").(string)
	a.mu.Lock()
	defer a.mu.Unlock()
	_, ok = a.byKey[implementation]
	delete(a.byKey, implementation)
	return ok
}
func (a *Adapters) Keys() []string {
	keys := []string{}
	for _, definition := range a.definitions.Records("adapter") {
		if _, ok := a.ByKey(definition.ID()); ok {
			keys = append(keys, definition.ID())
		}
	}
	sort.Strings(keys)
	return keys
}
