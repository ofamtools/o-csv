package formats

import (
	"fmt"
	"ofam.dev/o-csv/subsystems/values"
)

type codec struct {
	detect func([]byte) rune
	decode func([]byte, values.Format) (values.Dataset, error)
	encode func(values.RowSource, values.Format) ([]byte, error)
}

func newCodec(decode func([]byte, values.Format) (values.Dataset, error), encode func(values.RowSource, values.Format) ([]byte, error), detect func([]byte) rune) codec {
	return codec{decode: decode, encode: encode, detect: detect}
}

func NewCodec(decode func([]byte, values.Format) (values.Dataset, error), encode func(values.RowSource, values.Format) ([]byte, error), detectors ...func([]byte) rune) values.Codec {
	var detect func([]byte) rune
	if len(detectors) > 0 {
		detect = detectors[0]
	}
	return newCodec(decode, encode, detect)
}
func (c codec) Decode(data []byte, format values.Format) (values.Dataset, error) {
	if c.decode == nil {
		return values.Dataset{}, fmt.Errorf("codec has no decoder")
	}
	return c.decode(data, format)
}
func (c codec) Encode(source values.RowSource, format values.Format) ([]byte, error) {
	if c.encode == nil {
		return nil, fmt.Errorf("codec has no encoder")
	}
	return c.encode(source, format)
}

type Delimited struct{ format values.Format }

func NewDelimited(format values.Format) *Delimited { return &Delimited{format: format} }
func (d *Delimited) Decode(data []byte) (values.Dataset, error) {
	if d.format.Codec() == nil {
		return values.Dataset{}, fmt.Errorf("format codec is not configured")
	}
	return d.format.Codec().Decode(data, d.format)
}

type Export struct {
	source values.RowSource
	format values.Format
}

func NewExport(source values.RowSource, format values.Format) *Export {
	return &Export{source: source, format: format}
}
func (e *Export) Encode() ([]byte, error) {
	if e.format.Codec() == nil {
		return nil, fmt.Errorf("format codec is not configured")
	}
	return e.format.Codec().Encode(e.source, e.format)
}

func (d *Delimited) Delimiter() rune { return d.format.Delimiter() }
func (d *Delimited) Encode(source values.RowSource) ([]byte, error) {
	return NewExport(source, d.format).Bytes()
}
func (e *Export) Bytes() ([]byte, error) { return e.Encode() }
func (e *Export) Row(id values.RowID) ([]byte, error) {
	return NewExport(e.source.Row(id), e.format).Bytes()
}
func (e *Export) Columns() values.Columns { return e.source.Columns() }

func (c codec) Detect(data []byte) rune {
	if c.detect == nil {
		return 0
	}
	return c.detect(data)
}
