package automation

import "ofam.dev/o-csv/subsystems/values"

var instances = values.NewNamed[*Automation]()

func Register(name string, a *Automation) { instances.Register(name, a) }
func Get(name string) (*Automation, bool) { return instances.Get(name) }
func Remove(name string)                  { instances.Remove(name) }
func Keys() []string                      { return instances.Keys() }
