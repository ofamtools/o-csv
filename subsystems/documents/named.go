package documents

import "ofam.dev/o-csv/subsystems/values"

var instances = values.NewNamed[*Documents]()

func init()                                           { _ = Register("default", New()) }
func Register(name string, instance *Documents) error { return instances.Register(name, instance) }
func Get(name string) (*Documents, bool)              { return instances.Get(name) }
func Remove(name string) bool                         { return instances.Remove(name) }
func Keys() []string                                  { return instances.Keys() }
func Open(source values.Source) (*Buffer, error) {
	instance, _ := Get("default")
	return instance.Open(source)
}
func Save(buffer *Buffer, destination values.Source) (values.Revision, error) {
	instance, _ := Get("default")
	return instance.Save(buffer, destination)
}
func Close(buffer *Buffer) error { instance, _ := Get("default"); return instance.Close(buffer) }
