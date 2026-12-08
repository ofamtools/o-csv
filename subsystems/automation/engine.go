package automation

import (
	runner "ofam.dev/o-csv/ext/exec"
	"ofam.dev/o-csv/subsystems/values"
)

type engine struct{ runner *runner.Runner }

func newEngine(factory values.HeadlessFactory, bindings, options []byte) *engine {
	return &engine{runner: runner.New(factory, bindings, options)}
}
func (e *engine) Capture(specPath, baseDir string) (values.Capture, error) {
	return e.runner.Capture(specPath, baseDir)
}
func (e *engine) Build(specPath, outDir string, video bool) (values.Capture, error) {
	return e.runner.Build(specPath, outDir, video)
}
