package exec

import (
	"encoding/json"
	"fmt"
	"github.com/charmbracelet/x/ansi"
	"ofam.dev/o-csv/subsystems/values"
	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/tutorial"
	"os"
	"strings"
	"unicode/utf8"
)

type Runner struct {
	factory           values.HeadlessFactory
	bindings, options []byte
}

func New(factory values.HeadlessFactory, bindings, options []byte) *Runner {
	return &Runner{factory: factory, bindings: append([]byte(nil), bindings...), options: append([]byte(nil), options...)}
}

type driver struct{ session values.HeadlessSession }

func (d *driver) SendKey(key string) error {
	if key == "" {
		return nil
	}
	if isSpecialKey(key) || utf8.RuneCountInString(key) == 1 {
		if key == " " {
			key = "space"
		}
		return d.session.SendKey(key)
	}
	for _, r := range key {
		k := string(r)
		if k == " " {
			k = "space"
		}
		if err := d.session.SendKey(k); err != nil {
			return err
		}
	}
	return nil
}
func isSpecialKey(key string) bool {
	lower := strings.ToLower(key)
	switch lower {
	case "enter", "return", "esc", "escape", "tab", "backtab", "shift+tab",
		"backspace", "delete", "del", "space", "up", "down", "left", "right",
		"pgup", "pgdown", "pageup", "pagedown", "pgdn", "home", "end":
		return true
	}
	return strings.HasPrefix(lower, "ctrl+") || strings.HasPrefix(lower, "alt+") || strings.HasPrefix(lower, "shift+")
}
func (d *driver) RenderANSI() string  { return d.session.RenderANSI() }
func (d *driver) RenderPlain() string { return ansi.Strip(d.session.RenderANSI()) }
func (r *Runner) capture(specPath, baseDir string) (*captured, error) {
	spec, err := tutorial.LoadSpec(specPath)
	if err != nil {
		return nil, err
	}
	launch, err := parseLaunch(spec, baseDir)
	if err != nil {
		return nil, err
	}
	if r.factory == nil {
		return nil, fmt.Errorf("headless session factory is not configured")
	}
	session, err := r.factory(launch)
	if err != nil {
		return nil, err
	}
	if err = session.Resize(launch.Width(), launch.Height()); err != nil {
		return nil, err
	}
	var bindings []core.Binding
	if err = json.Unmarshal(r.bindings, &bindings); err != nil {
		return nil, err
	}
	var options tutorial.BundleOptions
	if err = json.Unmarshal(r.options, &options); err != nil {
		return nil, err
	}
	result, err := tutorial.Run(spec, &driver{session: session}, bindings)
	if err != nil {
		return nil, err
	}
	return newCaptured(result, bindings, options), nil
}
func (r *Runner) Capture(specPath, baseDir string) (values.Capture, error) {
	captured, err := r.capture(specPath, baseDir)
	if err != nil {
		return values.Capture{}, err
	}
	return captured.Snapshot(), nil
}
func (r *Runner) Build(specPath, outDir string, video bool) (values.Capture, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return values.Capture{}, err
	}
	captured, err := r.capture(specPath, cwd)
	if err != nil {
		return values.Capture{}, err
	}
	if err = captured.Write(outDir); err != nil {
		return values.Capture{}, err
	}
	if video {
		if err = captured.Video(cwd); err != nil {
			return values.Capture{}, err
		}
	}
	return captured.Snapshot(), nil
}
