package workspace

import "ofam.dev/o-csv/subsystems/values"

var instances = values.NewNamed[*Workspace]()

func Register(name string, instance *Workspace) error { return instances.Register(name, instance) }
func Get(name string) (*Workspace, bool)              { return instances.Get(name) }
func Remove(name string) bool                         { return instances.Remove(name) }
func Keys() []string                                  { return instances.Keys() }
