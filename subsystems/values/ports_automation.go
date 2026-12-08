package values

type HeadlessSession interface {
	SendKey(string) error
	RenderANSI() string
	Resize(int, int) error
	Apply(Intent) Result
	Source() Source
	Dirty() bool
}
type HeadlessFactory func(Launch) (HeadlessSession, error)
type Launch struct {
	path          string
	delimiter     rune
	header        bool
	width, height int
}

func NewLaunch(path string, delimiter rune, header bool, width, height int) Launch {
	return Launch{path: path, delimiter: delimiter, header: header, width: width, height: height}
}
func (l Launch) Path() string    { return l.path }
func (l Launch) Delimiter() rune { return l.delimiter }
func (l Launch) Header() bool    { return l.header }
func (l Launch) Width() int      { return l.width }
func (l Launch) Height() int     { return l.height }

type Capture struct {
	tool, title, html, tape, srt string
	sections, steps, captured    int
	paths                        map[string]string
}

func NewCapture(tool, title, html, tape, srt string, sections, steps, captured int, paths map[string]string) Capture {
	return Capture{tool: tool, title: title, html: html, tape: tape, srt: srt, sections: sections, steps: steps, captured: captured, paths: copyPaths(paths)}
}
func (c Capture) Tool() string            { return c.tool }
func (c Capture) Title() string           { return c.title }
func (c Capture) HTML() string            { return c.html }
func (c Capture) Tape() string            { return c.tape }
func (c Capture) SRT() string             { return c.srt }
func (c Capture) Sections() int           { return c.sections }
func (c Capture) Steps() int              { return c.steps }
func (c Capture) Captured() int           { return c.captured }
func (c Capture) Path(kind string) string { return c.paths[kind] }
func copyPaths(paths map[string]string) map[string]string {
	out := map[string]string{}
	for k, v := range paths {
		out[k] = v
	}
	return out
}
