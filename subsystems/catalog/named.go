package catalog

import (
	"ofam.dev/o-csv/subsystems/values"
	"sync"
)

var defaultMu sync.Mutex
var instances = values.NewNamed[*Catalog]()

func Register(name string, instance *Catalog) error { return instances.Register(name, instance) }
func Get(name string) (*Catalog, bool)              { return instances.Get(name) }
func Remove(name string) bool                       { return instances.Remove(name) }
func Keys() []string                                { return instances.Keys() }
func defaultInstance() *Catalog {
	defaultMu.Lock()
	defer defaultMu.Unlock()
	if instance, ok := Get("default"); ok {
		return instance
	}
	instance := New()
	_ = Register("default", instance)
	return instance
}
func Load(source values.Source) (*Definitions, error) { return defaultInstance().Load(source) }
func Resolve(intent values.Intent) values.Result      { return defaultInstance().Resolve(intent) }
func Reload() (*Definitions, error)                   { return defaultInstance().Reload() }
