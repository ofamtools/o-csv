// Package terminal owns the interactive and headless native terminal transport.
package terminal

import (
	"encoding/json"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"ofam.dev/o-csv/subsystems/values"
	"ofam.dev/ochazuke/config"
	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/traits"
	"ofam.dev/ochazuke/ui"
)

type Driver struct {
	engine   *core.Engine
	state    core.State
	root     ui.ViewNode
	theme    ui.Theme
	renderer *ui.Renderer
	targets  *ui.NodeTargets
	registry *traits.TargetRegistry
	project  func() ([]ui.ViewNode, error)
	compose  func(values.Page) ([]ui.ViewNode, error)
	dispatch func(values.Intent) values.Result
	content  string
	program  *tea.Program
	quitting bool
	bindings []core.Binding
}

func New() *Driver {
	return &Driver{renderer: ui.NewRenderer(ui.DefaultCacheEntries), targets: ui.NewNodeTargets(), registry: traits.NewTargetRegistry(), theme: ui.DefaultDarkTheme()}
}
func (d *Driver) Configure(definitions values.Definitions, project func() ([]ui.ViewNode, error), compose func(values.Page) ([]ui.ViewNode, error), dispatch func(values.Intent) values.Result) error {
	d.project, d.compose, d.dispatch = project, compose, dispatch
	if err := d.configureEngine(definitions); err != nil {
		return err
	}
	if themeRecord, ok := definitions.Get("theme", "default"); ok {
		if data, err := json.Marshal(themeRecord.PropertyMap()); err == nil {
			_ = d.Theme(data)
		}
	}
	page, ok := definitions.Get("page", "sheet")
	if !ok {
		return fmt.Errorf("catalog page sheet is missing")
	}
	d.state = core.NewState(core.Frame{ID: page.ID(), FocusID: fmt.Sprint(page.Property("focus")), Mode: fmt.Sprint(page.Property("mode"))})
	d.state.Width, d.state.Height = 120, 32
	return d.Refresh()
}
func (d *Driver) configureEngine(definitions values.Definitions) error {
	var modes []core.Mode
	var bindings []core.Binding
	var specs []core.CommandSpec
	if err := decodeKind(definitions, "mode", &modes); err != nil {
		return err
	}
	if err := decodeKind(definitions, "binding", &bindings); err != nil {
		return err
	}
	if err := decodeKind(definitions, "verb", &specs); err != nil {
		return err
	}
	keymap, err := core.NewKeymap(modes, bindings, specs...)
	if err != nil {
		return err
	}
	d.bindings = append([]core.Binding(nil), bindings...)
	d.engine = core.NewEngine(keymap)
	d.engine.PrefixTimeout = 0
	for _, spec := range specs {
		if !nativeBuiltin(spec.ID) {
			d.engine.Handle(spec.ID, emit)
		}
	}
	return nil
}
func decodeKind(definitions values.Definitions, kind string, into any) error {
	records := []map[string]any{}
	for _, record := range definitions.Records(kind) {
		records = append(records, values.PropertiesToMap(record.Properties()))
	}
	data, err := json.Marshal(records)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, into)
}
func nativeBuiltin(id string) bool {
	for _, prefix := range []string{"focus.", "page.", "mode.", "modal.", "layer.", "count.", "register.", "operator."} {
		if strings.HasPrefix(id, prefix) {
			return true
		}
	}
	return id == core.CmdAppQuit
}
func emit(state core.State, command core.Command) core.StepResult {
	return core.Next(state, core.CustomEffect{Kind: "domain", Data: command})
}
func (d *Driver) Refresh() error {
	nodes, err := d.project()
	if err != nil {
		return err
	}
	for _, frame := range d.state.Modals {
		if page, ok := frame.Data.(values.Page); ok {
			children, e := d.compose(page)
			if e != nil {
				return e
			}
			nodes = append(nodes, children...)
		}
	}
	d.root = ui.ViewNode{Kind: ui.KindVStack, Children: nodes}
	placement := findTrailPlacement(d.root)
	if placement == "" {
		placement = ui.TrailHeader
	}
	d.renderer.Trail.Placement = placement
	focus := d.state.ActiveFrame().FocusID
	focus, _ = ui.KeepFocusInTrap(d.root, focus, "")
	frame := d.state.ActiveFrame()
	frame.FocusID = focus
	d.state = d.state.WithActiveFrame(frame)
	d.root = d.targets.Bind(d.root, focus, d.registry)
	rendered, solved := d.renderer.Render(d.root, d.theme, focus, d.state.Width, d.state.Height)
	d.state.Layout = solved
	d.targets.Observe(solved)
	d.content = rendered.ANSI
	return nil
}
func findTrailPlacement(node ui.ViewNode) string {
	if placement, ok := node.Props["trailPlacement"].(string); ok && placement != "" {
		return placement
	}
	for _, child := range node.Children {
		if placement := findTrailPlacement(child); placement != "" {
			return placement
		}
	}
	return ""
}
func (d *Driver) Apply(event core.Event) error {
	result := d.engine.Step(d.state, ui.ContextChain(d.root, d.state.ActiveFrame().FocusID, nil), event)
	d.state = result.State
	for _, effect := range result.Effects {
		d.effect(effect)
	}
	return d.Refresh()
}
func (d *Driver) effect(effect core.Effect) {
	switch e := effect.(type) {
	case core.CustomEffect:
		if command, ok := e.Data.(core.Command); ok {
			d.deliver(command)
		}
	case core.QuitEffect:
		d.quitting = true
	}
}
func (d *Driver) deliver(command core.Command) {
	path := ui.TargetPath(d.root, d.state.ActiveFrame().FocusID)
	id, handled := d.registry.Dispatch(path, command)
	if handled {
		d.follow(id)
		return
	}
	args := command.Args
	if args == nil {
		args = map[string]any{}
	}
	args["count"] = command.Times()
	d.dispatch(values.NewIntent(command.ID, values.PropertiesFromMap(args)))
}
func (d *Driver) follow(id string) {
	target := d.targets.Get(id)
	node := d.root.Find(id)
	if target == nil || node == nil {
		return
	}
	d.dispatch(values.NewIntent("selection.follow", values.PropertiesFromMap(map[string]any{"axis": node.Facts["axis"], "cursor": target.Facts()["cursor"]})))
}
func (d *Driver) Open(page values.Page) error {
	p := page.Definition()
	return d.Apply(core.CommandEvent{Command: core.Command{ID: core.CmdModalOpen, Args: map[string]any{"id": p.ID(), "mode": p.Property("mode"), "focus": p.Property("focus"), "data": page}}})
}
func (d *Driver) Close() error {
	return d.Apply(core.CommandEvent{Command: core.Command{ID: core.CmdModalClose}})
}
func (d *Driver) HasOverlay() bool { return len(d.state.Modals) > 0 }
func (d *Driver) Overlay() string {
	if !d.HasOverlay() {
		return ""
	}
	return d.state.ActiveFrame().ID
}
func (d *Driver) Reveal(values.Locations) error {
	if d.engine == nil {
		return nil
	}
	return d.Refresh()
}
func (d *Driver) Focus() string { return d.state.ActiveFrame().FocusID }
func (d *Driver) Mode() string  { return d.engine.Mode(d.state) }
func (d *Driver) FocusTo(id string) error {
	return d.Apply(core.CommandEvent{Command: core.Command{ID: core.CmdFocusTo, Args: map[string]any{"id": id}}})
}
func (d *Driver) ModeTo(mode string) error {
	return d.Apply(core.CommandEvent{Command: core.Command{ID: core.CmdModeSet, Args: map[string]any{"mode": mode}}})
}
func (d *Driver) Command(id string, args map[string]any) error {
	return d.Apply(core.CommandEvent{Command: core.Command{ID: id, Args: args}})
}
func (d *Driver) SendKey(key string) error {
	text := key
	if key == "space" {
		text = " "
	}
	return d.Apply(core.KeyEvent{Key: key, Text: text})
}
func (d *Driver) Resize(width, height int) error {
	return d.Apply(core.ResizeEvent{W: width, H: height})
}
func (d *Driver) RenderANSI() string       { return d.content }
func (d *Driver) Quitting() bool           { return d.quitting }
func (d *Driver) Bindings() []core.Binding { return append([]core.Binding(nil), d.bindings...) }
func (d *Driver) Run() error               { d.program = tea.NewProgram(d); _, err := d.program.Run(); return err }
func (d *Driver) Init() tea.Cmd            { return nil }
func (d *Driver) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	switch m := message.(type) {
	case tea.KeyPressMsg:
		_ = d.SendKey(m.String())
	case tea.WindowSizeMsg:
		_ = d.Resize(m.Width, m.Height)
	case tea.PasteMsg:
		_ = d.Apply(core.PasteEvent{Text: m.Content})
	}
	if d.quitting {
		return d, tea.Quit
	}
	return d, nil
}
func (d *Driver) View() tea.View { return tea.NewView(d.content) }
func (d *Driver) Theme(data []byte) error {
	theme, err := config.LoadTheme(data, d.theme)
	if err == nil {
		d.theme = theme
	}
	return err
}
