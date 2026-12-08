// Package catalog loads and resolves the universal definition catalog.
package catalog

import "ofam.dev/o-csv/subsystems/values"

type Catalog struct{ engine *engine }

func New() *Catalog                                                { return &Catalog{engine: newEngine()} }
func (c *Catalog) Load(source values.Source) (*Definitions, error) { return c.engine.Load(source) }
func (c *Catalog) Resolve(intent values.Intent) values.Result      { return c.engine.Resolve(intent) }
func (c *Catalog) Reload() (*Definitions, error)                   { return c.engine.Reload() }
