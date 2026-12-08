package documents

import "ofam.dev/o-csv/subsystems/values"

type Documents struct{ engine *engine }

func New() *Documents                                           { return &Documents{engine: newEngine()} }
func (d *Documents) Open(source values.Source) (*Buffer, error) { return d.engine.Open(source) }
func (d *Documents) Save(buffer *Buffer, destination values.Source) (values.Revision, error) {
	return d.engine.Save(buffer, destination)
}
func (d *Documents) Close(buffer *Buffer) error { return d.engine.Close(buffer) }
