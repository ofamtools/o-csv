package values

type Format struct {
	key       string
	delimiter rune
	header    bool
	codec     Codec
}

func NewFormat(key string, delimiter rune, header bool, codec Codec) Format {
	return Format{key: key, delimiter: delimiter, header: header, codec: codec}
}
func (f Format) Key() string     { return f.key }
func (f Format) Delimiter() rune { return f.delimiter }
func (f Format) Header() bool    { return f.header }
func (f Format) Codec() Codec    { return f.codec }
