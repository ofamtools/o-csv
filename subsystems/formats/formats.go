package formats

import "ofam.dev/o-csv/subsystems/values"

type Formats struct{}

func New() *Formats { return &Formats{} }
func (f *Formats) Decode(data []byte, format values.Format) (values.Dataset, error) {
	return NewDelimited(format).Decode(data)
}
func (f *Formats) Encode(source values.RowSource, format values.Format) ([]byte, error) {
	return NewExport(source, format).Encode()
}
func Decode(data []byte, format values.Format) (values.Dataset, error) {
	return NewDelimited(format).Decode(data)
}
func Encode(source values.RowSource, format values.Format) ([]byte, error) {
	return NewExport(source, format).Encode()
}
