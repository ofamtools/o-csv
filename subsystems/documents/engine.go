package documents

import (
	"fmt"
	"ofam.dev/o-csv/ext/fs"
	"ofam.dev/o-csv/subsystems/values"
)

type engine struct{ driver *fs.Driver }

func newEngine() *engine { return &engine{driver: fs.New()} }
func (e *engine) Open(source values.Source) (*Buffer, error) {
	data, err := e.driver.Read(source)
	if err != nil {
		return nil, err
	}
	format := source.Format()
	if format.Codec() == nil {
		return nil, fmt.Errorf("format codec is not configured")
	}
	if format.Delimiter() == 0 {
		format = values.NewFormat(format.Key(), format.Codec().Detect(data), format.Header(), format.Codec())
		source = values.NewSource(source.Path(), format)
	}
	snapshot, err := format.Codec().Decode(data, format)
	if err != nil {
		return nil, err
	}
	return NewBuffer(snapshot, source), nil
}
func (e *engine) Save(buffer *Buffer, destination values.Source) (values.Revision, error) {
	snapshot := buffer.Snapshot()
	format := destination.Format()
	if format.Codec() == nil {
		return values.Revision{}, fmt.Errorf("format codec is not configured")
	}
	data, err := format.Codec().Encode(snapshot, format)
	if err != nil {
		return values.Revision{}, err
	}
	if err = e.driver.WriteAtomic(destination, data); err != nil {
		return values.Revision{}, err
	}
	return snapshot.Revision(), buffer.Saved(snapshot.Revision())
}
func (e *engine) Close(buffer *Buffer) error { return e.driver.Close() }
