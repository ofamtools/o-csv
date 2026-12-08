package automation

import "ofam.dev/o-csv/subsystems/values"

type Automation struct{ engine *engine }

func New(factory values.HeadlessFactory, bindings, options []byte) *Automation {
	return &Automation{engine: newEngine(factory, bindings, options)}
}
func (a *Automation) Capture(specPath, baseDir string) (values.Capture, error) {
	return a.engine.Capture(specPath, baseDir)
}
func (a *Automation) Build(specPath, outDir string, video bool) (values.Capture, error) {
	return a.engine.Build(specPath, outDir, video)
}
