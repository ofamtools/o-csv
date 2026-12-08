package values

type Source struct {
	path   string
	format Format
}

func NewSource(path string, format Format) Source { return Source{path: path, format: format} }
func (s Source) Path() string                     { return s.path }
func (s Source) Format() Format                   { return s.format }
