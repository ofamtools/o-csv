package main

import (
	"fmt"
	"io"
	"ofam.dev/o-csv/subsystems/catalog"
	"ofam.dev/o-csv/subsystems/documents"
	"ofam.dev/o-csv/subsystems/formats"
	"ofam.dev/o-csv/subsystems/presentation"
	"ofam.dev/o-csv/subsystems/queries"
	"ofam.dev/o-csv/subsystems/values"
	"ofam.dev/o-csv/subsystems/workspace"
	"ofam.dev/ochazuke/ui"
)

func effectiveCatalog() *catalog.Definitions {
	c := catalog.New()
	defs, _ := c.Load(values.NewSource(workspace.ConfigDir(), values.Format{}))
	registerCodecs(defs)
	return defs
}
func registerCodecs(defs *catalog.Definitions) {
	adapters := map[string]values.Adapter{
		"codec.delimited":   values.NewAdapter(nil, formats.NewCodec(formats.DecodeDelimited, formats.EncodeDelimited, formats.DetectDelim), nil),
		"codec.json":        values.NewAdapter(nil, formats.NewCodec(nil, formats.EncodeJSON), nil),
		"codec.markdown":    values.NewAdapter(nil, formats.NewCodec(nil, formats.EncodeMarkdown), nil),
		"codec.table":       values.NewAdapter(nil, formats.NewCodec(nil, formats.EncodeTable), nil),
		"matcher.substring": values.NewAdapter(nil, nil, queries.Substring()),
		"matcher.fuzzy":     values.NewAdapter(nil, nil, queries.Fuzzy()),
		"matcher.regex":     values.NewAdapter(nil, nil, queries.Regex()),
	}
	for key, adapter := range adapters {
		definition, ok := defs.Get("adapter", key)
		if ok {
			_ = defs.Adapters().Register(definition, adapter)
		}
	}
}
func newHeadless(path string, format values.Format) (*workspace.Session, error) {
	session, _, err := newWorkspace(path, format)
	return session, err
}
func newWorkspace(path string, format values.Format) (*workspace.Session, *workspace.Workspace, error) {
	buffer, err := documents.New().Open(values.NewSource(path, format))
	if err != nil {
		return nil, nil, err
	}
	return composeSession(buffer, effectiveCatalog())
}
func newDatasetSession(data values.Dataset, source values.Source) (*workspace.Session, error) {
	s, _, err := composeSession(documents.NewBuffer(data, source), effectiveCatalog())
	return s, err
}
func composeSession(buffer *documents.Buffer, defs *catalog.Definitions) (*workspace.Session, *workspace.Workspace, error) {
	snapshot := defs.Snapshot()
	schema, _ := snapshot.Get("schema", "csv.row")
	data := workspace.NewProperties(schema, buffer.Snapshot(), buffer.Source().Path()).Dataset()
	unified := documents.NewBuffer(data, buffer.Source())
	session := workspace.NewSession(unified, snapshot, defs, defs.Adapters(), queries.Evaluate)
	opener := func(source values.Source) (values.Buffer, error) { return documents.New().Open(source) }
	saver := func(buffer values.Buffer, destination values.Source) (values.Revision, error) {
		typed, ok := buffer.(*documents.Buffer)
		if !ok {
			return values.Revision{}, fmt.Errorf("buffer transport mismatch")
		}
		return documents.New().Save(typed, destination)
	}
	factory := func(data values.Dataset, source values.Source) values.Buffer {
		return documents.NewBuffer(data, source)
	}
	if err := session.Connect(nil, opener, saver, factory); err != nil {
		return nil, nil, err
	}
	app := workspace.New(session, snapshot, func(frame values.Frame) ([]ui.ViewNode, error) { return presentation.Project(frame, snapshot) }, presentation.Compose)
	if err := app.Start(); err != nil {
		return nil, nil, err
	}
	return session, app, nil
}
func run(args []string, stdout, stderr io.Writer) int {
	defs := effectiveCatalog()
	return workspace.Execute(args, stdout, stderr, defs.Snapshot(), Version, dispatchHost)
}
