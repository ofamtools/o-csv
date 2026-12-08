package workspace

import (
	"ofam.dev/o-csv/subsystems/values"
	"ofam.dev/ochazuke/ui"
)

type Workspace struct{ engine *engine }

func New(session *Session, definitions values.Definitions, project func(values.Frame) ([]ui.ViewNode, error), compose func(values.Page, values.Frame) ([]ui.ViewNode, error)) *Workspace {
	return &Workspace{engine: newEngine(session, definitions, project, compose)}
}
func (w *Workspace) Start() error      { return w.engine.Start() }
func (w *Workspace) Run() error        { return w.engine.Run() }
func (w *Workspace) Session() *Session { return w.engine.Session() }
