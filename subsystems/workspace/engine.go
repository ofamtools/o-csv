package workspace

import (
	"ofam.dev/o-csv/ext/terminal"
	"ofam.dev/o-csv/subsystems/values"
	"ofam.dev/ochazuke/ui"
)

type engine struct {
	session     *Session
	driver      *terminal.Driver
	definitions values.Definitions
	project     func(values.Frame) ([]ui.ViewNode, error)
	compose     func(values.Page, values.Frame) ([]ui.ViewNode, error)
}

func newEngine(session *Session, definitions values.Definitions, project func(values.Frame) ([]ui.ViewNode, error), compose func(values.Page, values.Frame) ([]ui.ViewNode, error)) *engine {
	return &engine{session: session, driver: terminal.New(), definitions: definitions, project: project, compose: compose}
}
func (e *engine) Start() error {
	e.session.Attach(e.driver)
	return e.driver.Configure(e.definitions, func() ([]ui.ViewNode, error) { return e.project(e.session.Frame()) }, func(page values.Page) ([]ui.ViewNode, error) { return e.compose(page, e.session.Frame()) }, e.session.Apply)
}
func (e *engine) Run() error        { return e.driver.Run() }
func (e *engine) Session() *Session { return e.session }
