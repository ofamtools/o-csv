package exec

import (
	"ofam.dev/o-csv/subsystems/values"
	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/tutorial"
)

type captured struct {
	result   tutorial.Result
	bindings []core.Binding
	options  tutorial.BundleOptions
	paths    tutorial.BundlePaths
	video    string
}

func newCaptured(result tutorial.Result, bindings []core.Binding, options tutorial.BundleOptions) *captured {
	return &captured{result: result, bindings: bindings, options: options}
}
func (c *captured) Write(outDir string) error {
	paths, err := tutorial.WriteBundle(outDir, c.result, c.bindings, c.options)
	if err == nil {
		c.paths = paths
	}
	return err
}
func (c *captured) Snapshot() values.Capture {
	steps, frames := 0, 0
	for _, section := range c.result.Sections {
		steps += len(section.Steps)
		for _, step := range section.Steps {
			if step.Captured {
				frames++
			}
		}
	}
	paths := map[string]string{"dir": c.paths.Dir, "html": c.paths.HTML, "tape": c.paths.Tape, "srt": c.paths.SRT, "data": c.paths.DataJSON, "mp4": c.video}
	return values.NewCapture(c.result.Spec.Tool, c.result.Spec.Title, tutorial.RenderHTML(c.result, c.options.HTML), tutorial.RenderTape(c.result.Spec, c.bindings, c.options.Tape), tutorial.RenderSRT(c.result.Spec), len(c.result.Sections), steps, frames, paths)
}
